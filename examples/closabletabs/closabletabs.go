package closabletabs

import (
	"fmt"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// BuildView 演示由应用控制关闭、排序和固定的标签页。
func BuildView(parent *view.UIView) view.Viewable {
	title := uikit.NewUILabel(&foundation.Rect{X: 32, Y: 24, Width: 696, Height: 32}, "Owner-controlled closable tabs")
	title.SetFontSize(22)
	parent.AddSubview(title)

	status := uikit.NewUILabel(&foundation.Rect{X: 32, Y: 66, Width: 240, Height: 28}, "Drag tabs; middle-click closes.")
	status.SetFrame(fltk_bridge.FLAT_BOX)
	status.SetBackgroundColor(uint(fltk_bridge.BACKGROUND_COLOR))
	status.View().SetAutomationID("closable-tabs.status")
	parent.AddSubview(status)

	tabs := uikit.NewUITabView(&foundation.Rect{X: 32, Y: 110, Width: 696, Height: 300})
	tabs.SetAutomationID("closable-tabs")
	for index, name := range []string{"Local Shell", "Production", "Logs", "Staging", "Metrics", "Backups"} {
		panel := uikit.NewUIGroup(&foundation.Rect{})
		message := uikit.NewUILabel(&foundation.Rect{X: 52, Y: 190, Width: 656, Height: 36}, fmt.Sprintf("%s content", name))
		message.SetFontSize(18)
		panel.AddSubview(message)
		tabs.AddTabWithID(fmt.Sprintf("session-%d", index+1), name, panel)
	}
	tabs.SetTabsClosable(true)
	tabs.OnTabCloseRequested(func(index int) {
		id := tabs.TabID(index)
		if tabs.RemoveTab(index) {
			status.SetText(fmt.Sprintf("Closed %s · %d tab(s) remain", id, tabs.Count()))
		}
	})
	tabs.OnTabMoveRequested(func(request uikit.TabMoveRequest) {
		if tabs.MoveTab(request.From, request.To) {
			status.SetText(fmt.Sprintf("Moved %s to position %d", request.ID, request.To+1))
		}
	})
	tabListMenu := uikit.NewUIContextMenu(&foundation.Rect{})
	parent.AddSubview(tabListMenu)
	tabs.OnTabListRequested(func(tabItems []uikit.TabListItem) {
		menuItems := make([]uikit.MenuItem, 0, len(tabItems))
		for _, tabItem := range tabItems {
			tabItem := tabItem
			flags := fltk_bridge.MENU_RADIO
			if tabItem.Selected {
				flags |= fltk_bridge.MENU_VALUE
			}
			menuItems = append(menuItems, uikit.MenuItem{Title: tabItem.Title, Flags: flags, Callback: func() {
				if index := tabs.IndexOfID(tabItem.ID); index >= 0 {
					tabs.SelectTab(index)
					status.SetText(fmt.Sprintf("Selected %s from all tabs", tabItem.ID))
				}
			}})
		}
		tabListMenu.SetMenu(menuItems)
		tabListMenu.Popup()
	})
	parent.AddSubview(tabs)

	pin := uikit.NewUIButton(&foundation.Rect{X: 288, Y: 64, Width: 136, Height: 32}, "Pin tab")
	pin.View().SetAutomationID("closable-tabs.pin")
	pin.OnTouchUpInside(func() {
		index := tabs.ActiveIndex()
		if index < 0 {
			return
		}
		id := tabs.TabID(index)
		pinned := !tabs.TabPinned(index)
		if _, ok := tabs.SetTabPinned(index, pinned); ok {
			verb := "Pinned"
			if !pinned {
				verb = "Unpinned"
			}
			status.SetText(fmt.Sprintf("%s %s", verb, id))
		}
	})
	parent.AddSubview(pin)

	moveLeft := uikit.NewUIButton(&foundation.Rect{X: 440, Y: 64, Width: 136, Height: 32}, "Move left")
	moveLeft.View().SetAutomationID("closable-tabs.move-left")
	moveLeft.OnTouchUpInside(func() {
		from := tabs.ActiveIndex()
		if tabs.MoveTab(from, from-1) {
			status.SetText(fmt.Sprintf("Moved %s left", tabs.TabID(tabs.ActiveIndex())))
		}
	})
	parent.AddSubview(moveLeft)

	moveRight := uikit.NewUIButton(&foundation.Rect{X: 592, Y: 64, Width: 136, Height: 32}, "Move right")
	moveRight.View().SetAutomationID("closable-tabs.move-right")
	moveRight.OnTouchUpInside(func() {
		from := tabs.ActiveIndex()
		if tabs.MoveTab(from, from+1) {
			status.SetText(fmt.Sprintf("Moved %s right", tabs.TabID(tabs.ActiveIndex())))
		}
	})
	parent.AddSubview(moveRight)

	return tabs
}
