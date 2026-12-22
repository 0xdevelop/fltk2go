// Package tray 提供系统托盘。平台差异收在本包内，调用方不写平台分支。
//
// 托盘不是窗口内控件。菜单项复用 menubar.MenuItem 的标题、子菜单和回调。
// 回调在 GUI 线程执行。窗口显隐、退出和服务生命周期由调用方决定。
package tray

import (
	"bytes"
	"errors"
	"image/png"
	"sync"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/uikit/menubar"
)

var (
	// ErrInvalidIcon 表示传入的字节不是可解码的 PNG。
	ErrInvalidIcon = errors.New("tray: icon is not a valid PNG")
	// ErrUnavailable 表示当前平台没有可用的托盘宿主，或注册失败。
	ErrUnavailable = errors.New("tray: system tray is unavailable")
	// ErrClosed 表示托盘已经关闭。
	ErrClosed = errors.New("tray: tray is closed")
)

// UISystemTray 是一个系统托盘图标。
type UISystemTray struct {
	mu      sync.Mutex
	id      int
	closed  bool
	actions map[int]func()
	onClick func()
	native  trayNative
}

type trayNative interface {
	setTooltip(text string) error
	setIcon(png []byte) error
	setMenu(items []nativeMenuItem) error
	close()
}

type nativeMenuItem struct {
	id        int
	title     string
	separator bool
	enabled   bool
	children  []nativeMenuItem
}

var (
	trayMu      sync.Mutex
	traySeq     int
	menuItemSeq int
	trayByID    = map[int]*UISystemTray{}
)

// NewUISystemTray 用 PNG 图标创建托盘。必须在 GUI 线程、事件循环开始前或循环内调用。
// 图标无效、平台不支持或注册失败时返回错误，并且不留下半成品。
func NewUISystemTray(iconPNG []byte) (*UISystemTray, error) {
	if err := validateIcon(iconPNG); err != nil {
		return nil, err
	}
	trayMu.Lock()
	traySeq++
	id := traySeq
	trayMu.Unlock()

	tray := &UISystemTray{
		id:      id,
		actions: map[int]func(){},
	}
	native, err := openNativeTray(id, iconPNG)
	if err != nil {
		return nil, err
	}
	tray.native = native
	trayMu.Lock()
	trayByID[id] = tray
	trayMu.Unlock()
	return tray, nil
}

// SetTooltip 设置悬停提示。更新失败时返回错误，并保留原来的提示。
func (t *UISystemTray) SetTooltip(text string) error {
	if t == nil {
		return ErrClosed
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return ErrClosed
	}
	return t.native.setTooltip(text)
}

// SetIcon 更换图标。新图标无效或平台更新失败时，继续使用原来的图标。
func (t *UISystemTray) SetIcon(iconPNG []byte) error {
	if t == nil {
		return ErrClosed
	}
	if err := validateIcon(iconPNG); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return ErrClosed
	}
	return t.native.setIcon(iconPNG)
}

// SetMenu 替换托盘菜单。传 nil 或空切片表示没有菜单。
// 菜单项的 Callback 在用户选中该项时于 GUI 线程调用。
// 带 MENU_INACTIVE 的项不可选；父项不可选时，子项也不可选。
// 更新失败时保留原来的菜单和回调。
func (t *UISystemTray) SetMenu(items []menubar.MenuItem) error {
	if t == nil {
		return ErrClosed
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return ErrClosed
	}
	actions := map[int]func(){}
	nativeItems := buildNativeMenu(items, actions, true)
	if err := t.native.setMenu(nativeItems); err != nil {
		return err
	}
	t.actions = actions
	return nil
}

// OnClick 注册托盘图标的主点击。传 nil 取消。
// 有菜单时，主点击仍调用该回调；菜单由平台的菜单手势打开。
// SetMenu 不改变这个回调。
func (t *UISystemTray) OnClick(handler func()) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	t.onClick = handler
}

// Close 移除托盘图标并释放它自己的资源。重复调用是安全的。
func (t *UISystemTray) Close() {
	if t == nil {
		return
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	t.closed = true
	t.actions = nil
	t.onClick = nil
	native := t.native
	t.native = nil
	id := t.id
	t.mu.Unlock()

	trayMu.Lock()
	delete(trayByID, id)
	trayMu.Unlock()
	if native != nil {
		native.close()
	}
}

func validateIcon(iconPNG []byte) error {
	if len(iconPNG) == 0 {
		return ErrInvalidIcon
	}
	if _, err := png.Decode(bytes.NewReader(iconPNG)); err != nil {
		return ErrInvalidIcon
	}
	return nil
}

func buildNativeMenu(items []menubar.MenuItem, actions map[int]func(), parentEnabled bool) []nativeMenuItem {
	out := make([]nativeMenuItem, 0, len(items))
	for _, item := range items {
		node := nativeMenuItem{
			id:        nextMenuItemID(),
			title:     item.Title,
			separator: item.Title == "" || item.Title == "-",
			enabled:   parentEnabled && item.Flags&fltk_bridge.MENU_INACTIVE == 0,
		}
		if node.separator {
			out = append(out, node)
			continue
		}
		if len(item.Children) > 0 {
			node.children = buildNativeMenu(item.Children, actions, node.enabled)
		} else if node.enabled && item.Callback != nil {
			actions[node.id] = item.Callback
		}
		out = append(out, node)
	}
	return out
}

func nextMenuItemID() int {
	trayMu.Lock()
	defer trayMu.Unlock()
	menuItemSeq++
	return menuItemSeq
}

func dispatchTrayClick(id int) {
	tray := lookupTray(id)
	if tray == nil {
		return
	}
	tray.mu.Lock()
	if tray.closed {
		tray.mu.Unlock()
		return
	}
	handler := tray.onClick
	tray.mu.Unlock()
	if handler != nil {
		handler()
	}
}

func dispatchTrayAction(id int, itemID int) {
	tray := lookupTray(id)
	if tray == nil {
		return
	}
	tray.mu.Lock()
	if tray.closed {
		tray.mu.Unlock()
		return
	}
	handler := tray.actions[itemID]
	tray.mu.Unlock()
	if handler != nil {
		handler()
	}
}

func lookupTray(id int) *UISystemTray {
	trayMu.Lock()
	defer trayMu.Unlock()
	return trayByID[id]
}

func postTrayClick(id int) bool {
	return postTray(func() { dispatchTrayClick(id) })
}

func postTrayAction(id int, itemID int) bool {
	return postTray(func() { dispatchTrayAction(id, itemID) })
}

// postTray 把回调交给 GUI 线程。投递失败时返回 false。
func postTray(fn func()) bool {
	return fltk_bridge.Awake(fn)
}
