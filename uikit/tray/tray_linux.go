//go:build linux

package tray

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	statusNotifierInterface = "org.kde.StatusNotifierItem"
	dbusMenuInterface       = "com.canonical.dbusmenu"
	statusNotifierPath      = dbus.ObjectPath("/StatusNotifierItem")
	dbusMenuPath            = dbus.ObjectPath("/MenuBar")
	linuxTrayCallTimeout    = 2 * time.Second
)

type linuxTray struct {
	id         int
	connection *dbus.Conn
	properties *prop.Properties
	menu       *linuxMenu
}

type linuxNotifier struct {
	trayID int
}

func (n *linuxNotifier) Activate(_, _ int32) *dbus.Error {
	if !postTrayClick(n.trayID) {
		return dbus.NewError("org.kde.StatusNotifierItem.Error.Failed", []interface{}{"tray click was not delivered"})
	}
	return nil
}

func (n *linuxNotifier) SecondaryActivate(x, y int32) *dbus.Error {
	return n.Activate(x, y)
}

func (*linuxNotifier) ContextMenu(_, _ int32) *dbus.Error { return nil }
func (*linuxNotifier) Scroll(_ int32, _ string) *dbus.Error {
	return nil
}

type linuxMenuLayout struct {
	ID         int32
	Properties map[string]dbus.Variant
	Children   []dbus.Variant
}

type linuxMenuPropertyGroup struct {
	ID         int32
	Properties map[string]dbus.Variant
}

type linuxMenu struct {
	mu         sync.RWMutex
	trayID     int
	revision   uint32
	items      []nativeMenuItem
	connection *dbus.Conn
}

func (m *linuxMenu) GetLayout(parentID int32, _ int32, _ []string) (uint32, linuxMenuLayout, *dbus.Error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	layout, ok := m.layout(parentID)
	if !ok {
		return m.revision, linuxMenuLayout{}, dbus.NewError("com.canonical.dbusmenu.Error.Failed", []interface{}{"unknown menu id"})
	}
	return m.revision, layout, nil
}

func (m *linuxMenu) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	layout, ok := m.layout(id)
	if !ok {
		return dbus.Variant{}, dbus.NewError("com.canonical.dbusmenu.Error.Failed", []interface{}{"unknown menu id"})
	}
	value, ok := layout.Properties[name]
	if !ok {
		return dbus.Variant{}, dbus.NewError("com.canonical.dbusmenu.Error.Failed", []interface{}{"unknown property"})
	}
	return value, nil
}

func (m *linuxMenu) GetGroupProperties(ids []int32, names []string) ([]linuxMenuPropertyGroup, *dbus.Error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]linuxMenuPropertyGroup, 0, len(ids))
	for _, id := range ids {
		layout, ok := m.layout(id)
		if !ok {
			continue
		}
		if len(names) > 0 {
			filtered := make(map[string]dbus.Variant, len(names))
			for _, name := range names {
				if value, exists := layout.Properties[name]; exists {
					filtered[name] = value
				}
			}
			layout.Properties = filtered
		}
		result = append(result, linuxMenuPropertyGroup{ID: layout.ID, Properties: layout.Properties})
	}
	return result, nil
}

func (m *linuxMenu) Event(id int32, eventID string, _ dbus.Variant, _ uint32) *dbus.Error {
	if eventID == "clicked" && !postTrayAction(m.trayID, int(id)) {
		return dbus.NewError("com.canonical.dbusmenu.Error.Failed", []interface{}{"menu event was not delivered"})
	}
	return nil
}

func (m *linuxMenu) EventGroup(events []struct {
	ID        int32
	EventID   string
	Data      dbus.Variant
	Timestamp uint32
}) ([]int32, *dbus.Error) {
	var failed []int32
	for _, event := range events {
		if err := m.Event(event.ID, event.EventID, event.Data, event.Timestamp); err != nil {
			failed = append(failed, event.ID)
		}
	}
	return failed, nil
}

func (*linuxMenu) AboutToShow(_ int32) (bool, *dbus.Error) { return false, nil }

func (*linuxMenu) AboutToShowGroup(_ []int32) ([]int32, []int32, *dbus.Error) {
	return nil, nil, nil
}

func (m *linuxMenu) layout(id int32) (linuxMenuLayout, bool) {
	if id == 0 {
		children := make([]dbus.Variant, 0, len(m.items))
		for _, item := range m.items {
			children = append(children, dbus.MakeVariant(linuxLayoutOf(item)))
		}
		return linuxMenuLayout{
			ID: 0,
			Properties: map[string]dbus.Variant{
				"children-display": dbus.MakeVariant("submenu"),
			},
			Children: children,
		}, true
	}
	item, ok := findNativeItem(m.items, int(id))
	if !ok {
		return linuxMenuLayout{}, false
	}
	return linuxLayoutOf(item), true
}

func linuxLayoutOf(item nativeMenuItem) linuxMenuLayout {
	properties := map[string]dbus.Variant{
		"enabled": dbus.MakeVariant(item.enabled),
		"visible": dbus.MakeVariant(true),
	}
	if item.separator {
		properties["type"] = dbus.MakeVariant("separator")
	} else {
		properties["label"] = dbus.MakeVariant(item.title)
	}
	children := make([]dbus.Variant, 0, len(item.children))
	for _, child := range item.children {
		children = append(children, dbus.MakeVariant(linuxLayoutOf(child)))
	}
	if len(children) > 0 {
		properties["children-display"] = dbus.MakeVariant("submenu")
	}
	return linuxMenuLayout{ID: int32(item.id), Properties: properties, Children: children}
}

func findNativeItem(items []nativeMenuItem, id int) (nativeMenuItem, bool) {
	for _, item := range items {
		if item.id == id {
			return item, true
		}
		if found, ok := findNativeItem(item.children, id); ok {
			return found, true
		}
	}
	return nativeMenuItem{}, false
}

func openNativeTray(id int, iconPNG []byte) (trayNative, error) {
	connection, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	watcher := connection.Object("org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher")
	host, err := linuxWatcherHostRegistered(watcher)
	if err != nil || !host {
		_ = connection.Close()
		return nil, fmt.Errorf("%w: no StatusNotifier host", ErrUnavailable)
	}

	serviceName := fmt.Sprintf("org.kde.StatusNotifierItem.fltk2go_%d_%d", os.Getpid(), id)
	reply, err := linuxRequestName(connection, serviceName)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		_ = connection.Close()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		return nil, ErrUnavailable
	}

	notifier := &linuxNotifier{trayID: id}
	menu := &linuxMenu{trayID: id, revision: 1, connection: connection}
	if err = connection.Export(notifier, statusNotifierPath, statusNotifierInterface); err != nil {
		_ = connection.Close()
		return nil, err
	}
	if err = connection.Export(menu, dbusMenuPath, dbusMenuInterface); err != nil {
		_ = connection.Close()
		return nil, err
	}

	pixmap := linuxIconPixmap(iconPNG)
	if pixmap == nil {
		_ = connection.Close()
		return nil, ErrInvalidIcon
	}
	exported, err := prop.Export(connection, statusNotifierPath, linuxStatusProperties(pixmap))
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	if err = exportLinuxIntrospection(connection, notifier, menu, exported); err != nil {
		_ = connection.Close()
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), linuxTrayCallTimeout)
	call := watcher.CallWithContext(ctx, "org.kde.StatusNotifierWatcher.RegisterStatusNotifierItem", 0, serviceName)
	cancel()
	if call.Err != nil {
		_ = connection.Close()
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, call.Err)
	}
	return &linuxTray{id: id, connection: connection, properties: exported, menu: menu}, nil
}

func linuxWatcherHostRegistered(watcher dbus.BusObject) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), linuxTrayCallTimeout)
	defer cancel()
	var value dbus.Variant
	err := watcher.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.kde.StatusNotifierWatcher", "IsStatusNotifierHostRegistered").Store(&value)
	if err != nil {
		return false, err
	}
	registered, ok := value.Value().(bool)
	return ok && registered, nil
}

func linuxRequestName(connection *dbus.Conn, serviceName string) (dbus.RequestNameReply, error) {
	ctx, cancel := context.WithTimeout(context.Background(), linuxTrayCallTimeout)
	defer cancel()
	var reply uint32
	err := connection.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.RequestName", 0, serviceName, uint32(dbus.NameFlagDoNotQueue)).Store(&reply)
	return dbus.RequestNameReply(reply), err
}

func linuxStatusProperties(pixmap []linuxIconFrame) prop.Map {
	return prop.Map{statusNotifierInterface: {
		"Category":   {Value: "ApplicationStatus", Emit: prop.EmitConst},
		"Id":         {Value: "fltk2go", Emit: prop.EmitConst},
		"Title":      {Value: "", Emit: prop.EmitTrue},
		"Status":     {Value: "Active", Emit: prop.EmitTrue},
		"WindowId":   {Value: uint32(0), Emit: prop.EmitConst},
		"ItemIsMenu": {Value: false, Emit: prop.EmitConst},
		"Menu":       {Value: dbusMenuPath, Emit: prop.EmitConst},
		"IconPixmap": {Value: pixmap, Emit: prop.EmitFalse},
		"ToolTip":    {Value: linuxToolTip(""), Emit: prop.EmitFalse},
	}}
}

func (t *linuxTray) setTooltip(text string) error {
	return t.setStatusProperty("ToolTip", linuxToolTip(text), "NewToolTip")
}

type linuxStatusToolTip struct {
	IconName    string
	IconPixmaps []linuxIconFrame
	Title       string
	Description string
}

type linuxIconFrame struct {
	Width  int32
	Height int32
	Bytes  []byte
}

func linuxToolTip(text string) linuxStatusToolTip {
	return linuxStatusToolTip{Title: text}
}

func (t *linuxTray) setIcon(iconPNG []byte) error {
	pixmap := linuxIconPixmap(iconPNG)
	if pixmap == nil {
		return ErrInvalidIcon
	}
	return t.setStatusProperty("IconPixmap", pixmap, "NewIcon")
}

// setStatusProperty 更新只读属性并发送 StatusNotifier 信号。
// 属性用 EmitFalse，避免 godbus 在写值时自己发 PropertiesChanged 并在失败时 panic。
// 信号发送失败时恢复旧值并返回错误。
func (t *linuxTray) setStatusProperty(name string, value any, signal string) error {
	if t.properties == nil || t.connection == nil {
		return ErrClosed
	}
	previous := linuxCloneStatusValue(t.properties.GetMust(statusNotifierInterface, name))
	t.properties.SetMust(statusNotifierInterface, name, value)
	if err := t.connection.Emit(statusNotifierPath, statusNotifierInterface+"."+signal); err != nil {
		t.properties.SetMust(statusNotifierInterface, name, previous)
		return err
	}
	return nil
}

// linuxCloneStatusValue 复制属性旧值。godbus 对等长切片原地写入，
// GetMust 返回的 []linuxIconFrame 与属性共享底层数组。
func linuxCloneStatusValue(value any) any {
	frames, ok := value.([]linuxIconFrame)
	if !ok {
		return value
	}
	copied := make([]linuxIconFrame, len(frames))
	for index, frame := range frames {
		copied[index] = frame
		if frame.Bytes != nil {
			copied[index].Bytes = append([]byte(nil), frame.Bytes...)
		}
	}
	return copied
}

func (t *linuxTray) setMenu(items []nativeMenuItem) error {
	if t.menu == nil || t.connection == nil {
		return ErrClosed
	}
	t.menu.mu.Lock()
	previous := t.menu.items
	previousRevision := t.menu.revision
	t.menu.items = items
	t.menu.revision++
	revision := t.menu.revision
	t.menu.mu.Unlock()
	if err := t.connection.Emit(dbusMenuPath, dbusMenuInterface+".LayoutUpdated", revision, int32(0)); err != nil {
		t.menu.mu.Lock()
		t.menu.items = previous
		t.menu.revision = previousRevision
		t.menu.mu.Unlock()
		return err
	}
	return nil
}

func (t *linuxTray) close() {
	if t.connection != nil {
		_ = t.connection.Close()
		t.connection = nil
	}
	t.properties = nil
	t.menu = nil
}

func linuxIconPixmap(iconPNG []byte) []linuxIconFrame {
	image := decodeIcon(iconPNG, 22)
	if image == nil {
		return nil
	}
	packed := make([]byte, len(image.Pix))
	for index := 0; index < len(image.Pix); index += 4 {
		packed[index] = image.Pix[index+3]
		packed[index+1] = image.Pix[index]
		packed[index+2] = image.Pix[index+1]
		packed[index+3] = image.Pix[index+2]
	}
	return []linuxIconFrame{{Width: 22, Height: 22, Bytes: packed}}
}

func exportLinuxIntrospection(connection *dbus.Conn, notifier *linuxNotifier, menu *linuxMenu, properties *prop.Properties) error {
	statusNode := &introspect.Node{Name: string(statusNotifierPath), Interfaces: []introspect.Interface{
		prop.IntrospectData,
		{Name: statusNotifierInterface, Methods: introspect.Methods(notifier), Properties: properties.Introspection(statusNotifierInterface)},
	}}
	if err := connection.Export(introspect.NewIntrospectable(statusNode), statusNotifierPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return err
	}
	menuNode := &introspect.Node{Name: string(dbusMenuPath), Interfaces: []introspect.Interface{
		{Name: dbusMenuInterface, Methods: introspect.Methods(menu), Signals: []introspect.Signal{
			{Name: "LayoutUpdated", Args: []introspect.Arg{{Name: "revision", Type: "u"}, {Name: "parent", Type: "i"}}},
		}},
	}}
	return connection.Export(introspect.NewIntrospectable(menuNode), dbusMenuPath, "org.freedesktop.DBus.Introspectable")
}
