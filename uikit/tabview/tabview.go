package tabview

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

const (
	defaultTabBarHeight  = 40
	defaultMinTabWidth   = 120
	indicatorHeight      = 3
	closeButtonWidth     = 28
	overflowButtonWidth  = 28
	overflowControlCount = 3
)

var automationSegmentUnsafe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// Style controls the native tab strip without requiring application-local
// drawing patches. Zero values retain the platform-neutral defaults.
type Style struct {
	BarBackground     uint
	ContentBackground uint
	NormalText        uint
	ActiveText        uint
	Indicator         uint
	FontSize          int
	MinTabWidth       int
}

// TabContextMenuState identifies the tab that received a native right-click.
// ID remains stable across reordering while Index reflects the current strip
// position at request time. The owner decides which menu and actions apply.
type TabContextMenuState struct {
	ID       string
	Title    string
	Index    int
	Selected bool
	Pinned   bool
}

// TabMoveRequest identifies a native drag reorder without mutating owner state.
// ID remains stable while From and To describe the strip order at dispatch time.
type TabMoveRequest struct {
	ID   string
	From int
	To   int
}

// TabListItem is an immutable snapshot used by an owner-provided overflow
// picker. ID remains authoritative if tabs move before an action executes.
type TabListItem struct {
	ID       string
	Title    string
	Index    int
	Selected bool
	Pinned   bool
	Visible  bool
}

// UITabView is a native segmented tab container with explicit dynamic-tab
// lifecycle, stable identity and semantic automation support.
type UITabView struct {
	v            view.UIView
	raw          *fltk_bridge.Group
	tabBar       *fltk_bridge.Group
	contentArea  *fltk_bridge.Group
	highlight    *fltk_bridge.Box
	overflowPrev *button.UIButton
	overflowNext *button.UIButton
	overflowList *button.UIButton

	tabs         []*tabItem
	activeIndex  int
	automationID string
	style        Style

	onTabChanged        func(index int)
	onTabCloseRequested func(index int)
	onTabContextMenu    func(state TabContextMenuState)
	onTabMoveRequested  func(request TabMoveRequest)
	onTabListRequested  func(items []TabListItem)
	tabsClosable        bool
	dragging            *tabItem
	dragMoved           bool
	visibleStart        int
	visibleEnd          int
	visiblePinnedCount  int
}

type tabItem struct {
	id       string
	title    string
	btn      *button.UIButton
	closeBtn *button.UIButton
	content  view.Viewable
	closable bool
	pinned   bool
}

func defaultStyle() Style {
	return Style{
		BarBackground:     theme.Or(theme.Surface, uint(fltk_bridge.ColorFromRgb(245, 245, 245))),
		ContentBackground: theme.Or(theme.Background, uint(fltk_bridge.ColorFromRgb(255, 255, 255))),
		NormalText:        theme.Or(theme.TextSecondary, uint(fltk_bridge.ColorFromRgb(51, 51, 51))),
		ActiveText:        theme.Or(theme.Text, uint(fltk_bridge.ColorFromRgb(0, 122, 255))),
		Indicator:         theme.Or(theme.Accent, uint(fltk_bridge.ColorFromRgb(0, 122, 255))),
		FontSize:          13,
		MinTabWidth:       defaultMinTabWidth,
	}
}

// NewUITabView creates a native tab container.
func NewUITabView(r *foundation.Rect) *UITabView {
	if r == nil {
		r = &foundation.Rect{X: 0, Y: 0, Width: 400, Height: 300}
	}
	style := defaultStyle()
	raw := fltk_bridge.NewGroup(r.X, r.Y, r.Width, r.Height, "")
	tabBar := fltk_bridge.NewGroup(r.X, r.Y, r.Width, defaultTabBarHeight, "")
	tabBar.SetBox(fltk_bridge.FLAT_BOX)
	tabBar.SetColor(fltk_bridge.Color(style.BarBackground))
	highlight := fltk_bridge.NewBox(fltk_bridge.FLAT_BOX, r.X, r.Y+defaultTabBarHeight-indicatorHeight, 0, indicatorHeight, "")
	highlight.SetColor(fltk_bridge.Color(style.Indicator))
	tabBar.Add(highlight)
	tabBar.End()

	contentHeight := r.Height - defaultTabBarHeight
	if contentHeight < 0 {
		contentHeight = 0
	}
	contentArea := fltk_bridge.NewGroup(r.X, r.Y+defaultTabBarHeight, r.Width, contentHeight, "")
	contentArea.SetBox(fltk_bridge.FLAT_BOX)
	contentArea.SetColor(fltk_bridge.Color(style.ContentBackground))
	contentArea.End()
	raw.End()

	tv := &UITabView{
		raw: raw, tabBar: tabBar, contentArea: contentArea, highlight: highlight,
		tabs: make([]*tabItem, 0), activeIndex: -1, style: style,
	}
	tv.v.BindRaw(raw)
	tv.v.SetAutomationRole("tablist").SetAutomationValueHandler(func() (string, bool) {
		if tv.activeIndex < 0 || tv.activeIndex >= len(tv.tabs) {
			return "", true
		}
		return tv.tabs[tv.activeIndex].id, true
	})
	tv.overflowPrev = button.NewUIButton(&foundation.Rect{Width: overflowButtonWidth, Height: defaultTabBarHeight - indicatorHeight}, "<")
	tv.overflowNext = button.NewUIButton(&foundation.Rect{Width: overflowButtonWidth, Height: defaultTabBarHeight - indicatorHeight}, ">")
	tv.overflowList = button.NewUIButton(&foundation.Rect{Width: overflowButtonWidth, Height: defaultTabBarHeight - indicatorHeight}, "v")
	tv.overflowPrev.View().SetTooltip("Show previous tabs")
	tv.overflowNext.View().SetTooltip("Show next tabs")
	tv.overflowList.View().SetTooltip("Show all tabs")
	for _, control := range []*button.UIButton{tv.overflowPrev, tv.overflowNext, tv.overflowList} {
		control.Raw().SetBox(fltk_bridge.FLAT_BOX)
		control.SetBackgroundColor(style.BarBackground)
		control.SetTitleColor(style.NormalText)
		control.Raw().Hide()
		tv.tabBar.Add(control.Raw())
		tv.v.AddAutomationChild(control)
	}
	tv.overflowPrev.OnTouchUpInside(func() { tv.scrollVisibleTabs(-1) })
	tv.overflowNext.OnTouchUpInside(func() { tv.scrollVisibleTabs(1) })
	tv.overflowList.OnTouchUpInside(func() { tv.RequestTabList() })
	return tv
}

func (tv *UITabView) View() *view.UIView {
	if tv == nil {
		return nil
	}
	return &tv.v
}

func (tv *UITabView) Raw() *fltk_bridge.Group {
	if tv == nil {
		return nil
	}
	return tv.raw
}

// SetStyle applies semantic native colors and typography to the strip.
func (tv *UITabView) SetStyle(style Style) {
	if tv == nil {
		return
	}
	defaults := defaultStyle()
	if style.BarBackground == 0 {
		style.BarBackground = defaults.BarBackground
	}
	if style.ContentBackground == 0 {
		style.ContentBackground = defaults.ContentBackground
	}
	if style.NormalText == 0 {
		style.NormalText = defaults.NormalText
	}
	if style.ActiveText == 0 {
		style.ActiveText = defaults.ActiveText
	}
	if style.Indicator == 0 {
		style.Indicator = defaults.Indicator
	}
	if style.FontSize <= 0 {
		style.FontSize = defaults.FontSize
	}
	if style.MinTabWidth <= 0 {
		style.MinTabWidth = defaults.MinTabWidth
	}
	tv.style = style
	tv.tabBar.SetColor(fltk_bridge.Color(style.BarBackground))
	tv.contentArea.SetColor(fltk_bridge.Color(style.ContentBackground))
	tv.highlight.SetColor(fltk_bridge.Color(style.Indicator))
	for _, item := range tv.tabs {
		item.btn.SetBackgroundColor(style.BarBackground)
		item.btn.Raw().SetLabelSize(style.FontSize)
		item.closeBtn.SetBackgroundColor(style.BarBackground)
		item.closeBtn.Raw().SetLabelSize(style.FontSize + 2)
	}
	for _, control := range []*button.UIButton{tv.overflowPrev, tv.overflowNext, tv.overflowList} {
		control.SetBackgroundColor(style.BarBackground)
		control.SetTitleColor(style.NormalText)
		control.Raw().SetLabelSize(style.FontSize + 1)
	}
	tv.relayoutTabs()
	tv.updateSelectionStyles()
	tv.raw.Redraw()
}

// SetAutomationID assigns the tab list and stable child ids in the form
// <id>.tab.<tab-id>.
func (tv *UITabView) SetAutomationID(id string) *UITabView {
	if tv == nil {
		return nil
	}
	tv.automationID = strings.TrimSpace(id)
	tv.v.SetAutomationID(tv.automationID)
	previousID, nextID, listID := "", "", ""
	if tv.automationID != "" {
		previousID = tv.automationID + ".overflow.previous"
		nextID = tv.automationID + ".overflow.next"
		listID = tv.automationID + ".overflow.list"
	}
	tv.overflowPrev.View().SetAutomationID(previousID).SetAutomationRole("button").SetAutomationName("Previous tabs")
	tv.overflowNext.View().SetAutomationID(nextID).SetAutomationRole("button").SetAutomationName("Next tabs")
	tv.overflowList.View().SetAutomationID(listID).SetAutomationRole("button").SetAutomationName("All tabs")
	tv.updateAutomation()
	return tv
}

// AddTab preserves the original convenience API and assigns a stable generated id.
//
// The content is resized to the area below the tab bar, and its children
// scale with it. Create a container with its final frame before adding
// children to it.
func (tv *UITabView) AddTab(title string, content view.Viewable) {
	if tv == nil {
		return
	}
	tv.AddTabWithID(fmt.Sprintf("tab-%d", len(tv.tabs)+1), title, content)
}

// AddTabWithID adds a tab with application-stable identity and returns its index.
// Duplicate ids select and update the existing tab rather than creating ambiguity.
func (tv *UITabView) AddTabWithID(id, title string, content view.Viewable) int {
	if tv == nil {
		return -1
	}
	id = normalizeTabID(id, len(tv.tabs)+1)
	if existing := tv.IndexOfID(id); existing >= 0 {
		tv.SetTabTitle(existing, title)
		tv.SelectTab(existing)
		return existing
	}
	item := &tabItem{id: id, title: title, content: content, closable: true}
	btn := button.NewUIButton(&foundation.Rect{Width: 100, Height: defaultTabBarHeight}, title)
	item.btn = btn
	btn.Raw().SetBox(fltk_bridge.FLAT_BOX)
	btn.Raw().SetLabelSize(tv.style.FontSize)
	btn.SetBackgroundColor(tv.style.BarBackground)
	btn.View().SetTooltip(title)
	btn.View().SetAutomationRole("tab").SetAutomationProperty("tabID", id)
	btn.OnTouchUpInside(func() {
		if index := tv.indexOfItem(item); index >= 0 {
			tv.SelectTab(index)
		}
	})
	btn.View().On(fltk_bridge.PUSH, func(fltk_bridge.Event) bool {
		switch fltk_bridge.EventButton() {
		case fltk_bridge.LeftMouse:
			tv.dragging = item
			tv.dragMoved = false
			return false
		case fltk_bridge.MiddleMouse:
			tv.requestTabCloseItem(item)
			return true
		case fltk_bridge.RightMouse:
			return tv.requestTabContextMenuItem(item)
		default:
			return false
		}
	})
	btn.View().On(fltk_bridge.DRAG, func(fltk_bridge.Event) bool {
		if tv.dragging != item {
			return false
		}
		from := tv.indexOfItem(item)
		to := tv.tabIndexAtX(fltk_bridge.EventX())
		if from >= 0 && to >= 0 && from != to {
			tv.dragMoved = true
			tv.RequestTabMove(from, to)
		}
		return true
	})
	btn.View().On(fltk_bridge.RELEASE, func(fltk_bridge.Event) bool {
		if tv.dragging != item {
			return false
		}
		moved := tv.dragMoved
		tv.dragging = nil
		tv.dragMoved = false
		return moved
	})
	tv.tabBar.Add(btn.Raw())
	tv.v.AddAutomationChild(btn)
	closeBtn := button.NewUIButton(&foundation.Rect{Width: closeButtonWidth, Height: defaultTabBarHeight}, "×")
	item.closeBtn = closeBtn
	closeBtn.Raw().SetBox(fltk_bridge.FLAT_BOX)
	closeBtn.Raw().SetLabelSize(tv.style.FontSize + 2)
	closeBtn.SetBackgroundColor(tv.style.BarBackground)
	closeBtn.View().SetTooltip("Close " + title)
	closeBtn.Raw().Hide()
	closeBtn.OnTouchUpInside(func() {
		tv.requestTabCloseItem(item)
	})
	tv.tabBar.Add(closeBtn.Raw())
	tv.v.AddAutomationChild(closeBtn)

	if content != nil && content.View() != nil && content.View().Raw() != nil {
		if rw, ok := content.View().Raw().(interface {
			Resize(x, y, w, h int)
			Hide()
		}); ok {
			rw.Resize(tv.contentArea.X(), tv.contentArea.Y(), tv.contentArea.W(), tv.contentArea.H())
			rw.Hide()
		}
		tv.contentArea.Add(content.View().Raw())
		content.View().BindHost(tv.contentArea)
		tv.v.AddAutomationChild(content)
	}
	tv.tabs = append(tv.tabs, item)
	tv.relayoutTabs()
	tv.updateAutomation()
	if tv.activeIndex == -1 {
		tv.selectTab(0, true)
	}
	return len(tv.tabs) - 1
}

func normalizeTabID(id string, fallback int) string {
	id = automationSegmentUnsafe.ReplaceAllString(strings.TrimSpace(id), "-")
	id = strings.Trim(id, "-")
	if id == "" {
		return fmt.Sprintf("tab-%d", fallback)
	}
	return id
}

func (tv *UITabView) indexOfItem(target *tabItem) int {
	for i, item := range tv.tabs {
		if item == target {
			return i
		}
	}
	return -1
}

func (tv *UITabView) tabIndexAtX(x int) int {
	if tv == nil || len(tv.tabs) == 0 {
		return -1
	}
	for index, item := range tv.tabs {
		left := item.btn.Raw().X()
		right := item.btn.Raw().X() + item.btn.Raw().W()
		if item.closeBtn != nil && item.closeBtn.Raw().Visible() {
			right = item.closeBtn.Raw().X() + item.closeBtn.Raw().W()
		}
		if x < left+(right-left)/2 {
			return index
		}
	}
	return len(tv.tabs) - 1
}

func (tv *UITabView) Count() int {
	if tv == nil {
		return 0
	}
	return len(tv.tabs)
}

func (tv *UITabView) ActiveIndex() int {
	if tv == nil {
		return -1
	}
	return tv.activeIndex
}

func (tv *UITabView) TabID(index int) string {
	if tv == nil || index < 0 || index >= len(tv.tabs) {
		return ""
	}
	return tv.tabs[index].id
}

func (tv *UITabView) IndexOfID(id string) int {
	if tv == nil {
		return -1
	}
	id = strings.TrimSpace(id)
	for i, item := range tv.tabs {
		if item.id == id {
			return i
		}
	}
	return -1
}

// MoveTab reorders a tab while preserving the active tab's stable identity,
// content ownership, close behavior, and automation IDs. Reordering does not
// emit OnTabChanged because the selected tab itself does not change.
func (tv *UITabView) MoveTab(from, to int) bool {
	if tv == nil || from < 0 || from >= len(tv.tabs) || to < 0 || to >= len(tv.tabs) || from == to {
		return false
	}
	if tv.tabs[from].pinned != tv.tabs[to].pinned {
		return false
	}
	tv.moveTabUnchecked(from, to)
	return true
}

// OnTabMoveRequested installs the owner callback for native tab dragging.
// The owner remains responsible for moving its domain model and then applying
// the same move through MoveTab so product and toolkit order stay atomic.
func (tv *UITabView) OnTabMoveRequested(cb func(request TabMoveRequest)) {
	if tv != nil {
		tv.onTabMoveRequested = cb
	}
}

// RequestTabMove dispatches the native drag contract without changing order.
// Invalid, no-op, and pinned-partition-crossing moves fail closed.
func (tv *UITabView) RequestTabMove(from, to int) bool {
	if tv == nil || tv.onTabMoveRequested == nil || from < 0 || from >= len(tv.tabs) || to < 0 || to >= len(tv.tabs) || from == to {
		return false
	}
	if tv.tabs[from].pinned != tv.tabs[to].pinned {
		return false
	}
	tv.onTabMoveRequested(TabMoveRequest{ID: tv.tabs[from].id, From: from, To: to})
	return true
}

func (tv *UITabView) moveTabUnchecked(from, to int) {
	active := (*tabItem)(nil)
	if tv.activeIndex >= 0 && tv.activeIndex < len(tv.tabs) {
		active = tv.tabs[tv.activeIndex]
	}
	item := tv.tabs[from]
	if from < to {
		copy(tv.tabs[from:to], tv.tabs[from+1:to+1])
	} else {
		copy(tv.tabs[to+1:from+1], tv.tabs[to:from])
	}
	tv.tabs[to] = item
	if active != nil {
		tv.activeIndex = tv.indexOfItem(active)
	}
	tv.relayoutTabs()
	tv.updateAutomation()
	tv.raw.Redraw()
}

func (tv *UITabView) SetTabTitle(index int, title string) bool {
	if tv == nil || index < 0 || index >= len(tv.tabs) {
		return false
	}
	item := tv.tabs[index]
	item.title = title
	item.btn.SetTitle(title)
	item.btn.View().SetTooltip(title)
	if item.closeBtn != nil {
		item.closeBtn.View().SetAutomationName("Close " + title)
		item.closeBtn.View().SetTooltip("Close " + title)
	}
	tv.updateAutomation()
	return true
}

// RemoveTab removes native and semantic ownership, then selects the nearest
// remaining tab. Removing a tab before the active one preserves active identity.
func (tv *UITabView) RemoveTab(index int) bool {
	if tv == nil || index < 0 || index >= len(tv.tabs) {
		return false
	}
	item := tv.tabs[index]
	wasActive := index == tv.activeIndex
	if item.btn != nil {
		tv.tabBar.Remove(item.btn.Raw())
		tv.v.RemoveAutomationChild(item.btn)
		item.btn.View().SetAutomationID("")
		item.btn.View().BindHost(nil)
	}
	if item.closeBtn != nil {
		tv.tabBar.Remove(item.closeBtn.Raw())
		tv.v.RemoveAutomationChild(item.closeBtn)
		item.closeBtn.View().SetAutomationID("")
		item.closeBtn.View().BindHost(nil)
	}
	if item.content != nil && item.content.View() != nil && item.content.View().Raw() != nil {
		tv.contentArea.Remove(item.content.View().Raw())
		item.content.View().BindHost(nil)
		tv.v.RemoveAutomationChild(item.content)
	}
	tv.tabs = append(tv.tabs[:index], tv.tabs[index+1:]...)
	if len(tv.tabs) == 0 {
		tv.activeIndex = -1
		tv.highlight.Resize(tv.tabBar.X(), tv.tabBar.Y()+tv.tabBar.H()-indicatorHeight, 0, indicatorHeight)
	} else if wasActive {
		if index >= len(tv.tabs) {
			index = len(tv.tabs) - 1
		}
		tv.activeIndex = -1
		tv.selectTab(index, true)
	} else if index < tv.activeIndex {
		tv.activeIndex--
	}
	tv.relayoutTabs()
	tv.updateAutomation()
	tv.updateSelectionStyles()
	tv.raw.Redraw()
	return true
}

func (tv *UITabView) relayoutTabs() {
	tv.layoutTabs(true)
}

func (tv *UITabView) layoutTabs(revealActive bool) {
	count := len(tv.tabs)
	if count == 0 {
		tv.visibleStart = 0
		tv.visibleEnd = 0
		tv.visiblePinnedCount = 0
		tv.setOverflowNavigationEnabled(false, false)
		tv.overflowPrev.Raw().Hide()
		tv.overflowNext.Raw().Hide()
		tv.overflowList.Raw().Hide()
		return
	}
	minWidth := tv.style.MinTabWidth
	if minWidth <= 0 {
		minWidth = defaultMinTabWidth
	}
	overflow := count*minWidth > tv.tabBar.W()
	capacity := count
	availableWidth := tv.tabBar.W()
	if overflow {
		availableWidth -= overflowButtonWidth * overflowControlCount
		capacity = availableWidth / minWidth
		if capacity < 1 {
			capacity = 1
		}
		if capacity > count {
			capacity = count
		}
		pinnedCount := tv.PinnedCount()
		stickyPinned := pinnedCount > 0 && pinnedCount < capacity
		tv.visiblePinnedCount = 0
		if stickyPinned {
			tv.visiblePinnedCount = pinnedCount
			ordinaryCapacity := capacity - pinnedCount
			minStart := pinnedCount
			maxStart := count - ordinaryCapacity
			if tv.visibleStart < minStart {
				tv.visibleStart = minStart
			}
			if tv.visibleStart > maxStart {
				tv.visibleStart = maxStart
			}
			if revealActive && tv.activeIndex >= pinnedCount {
				if tv.activeIndex < tv.visibleStart {
					tv.visibleStart = tv.activeIndex
				} else if tv.activeIndex >= tv.visibleStart+ordinaryCapacity {
					tv.visibleStart = tv.activeIndex - ordinaryCapacity + 1
				}
			}
			tv.visibleEnd = tv.visibleStart + ordinaryCapacity
		} else {
			maxStart := count - capacity
			if tv.visibleStart > maxStart {
				tv.visibleStart = maxStart
			}
			if tv.visibleStart < 0 {
				tv.visibleStart = 0
			}
			if revealActive && tv.activeIndex >= 0 {
				if tv.activeIndex < tv.visibleStart {
					tv.visibleStart = tv.activeIndex
				} else if tv.activeIndex >= tv.visibleStart+capacity {
					tv.visibleStart = tv.activeIndex - capacity + 1
				}
			}
			tv.visibleEnd = tv.visibleStart + capacity
		}
	} else {
		tv.visibleStart = 0
		tv.visibleEnd = count
		tv.visiblePinnedCount = 0
	}
	baseWidth := availableWidth / capacity
	x := tv.tabBar.X()
	lastVisible := tv.visibleEnd - 1
	for i, item := range tv.tabs {
		if !tv.isTabVisible(i) {
			item.btn.Raw().Hide()
			item.closeBtn.Raw().Hide()
			continue
		}
		width := baseWidth
		if i == lastVisible {
			width = tv.tabBar.X() + availableWidth - x
		}
		labelWidth := width
		if tv.tabClosableItem(item) {
			closeWidth := closeButtonWidth
			if closeWidth > width/2 {
				closeWidth = width / 2
			}
			labelWidth -= closeWidth
			item.closeBtn.Raw().Resize(x+labelWidth, tv.tabBar.Y(), closeWidth, tv.tabBar.H()-indicatorHeight)
			item.closeBtn.Raw().Show()
		} else {
			item.closeBtn.Raw().Hide()
		}
		item.btn.Raw().Resize(x, tv.tabBar.Y(), labelWidth, tv.tabBar.H()-indicatorHeight)
		item.btn.Raw().Show()
		x += width
	}
	if overflow {
		controlsX := tv.tabBar.X() + availableWidth
		tv.overflowPrev.Raw().Resize(controlsX, tv.tabBar.Y(), overflowButtonWidth, tv.tabBar.H()-indicatorHeight)
		tv.overflowNext.Raw().Resize(controlsX+overflowButtonWidth, tv.tabBar.Y(), overflowButtonWidth, tv.tabBar.H()-indicatorHeight)
		tv.overflowList.Raw().Resize(controlsX+overflowButtonWidth*2, tv.tabBar.Y(), overflowButtonWidth, tv.tabBar.H()-indicatorHeight)
		minStart := 0
		if tv.visiblePinnedCount > 0 {
			minStart = tv.visiblePinnedCount
		}
		maxStart := len(tv.tabs) - (tv.visibleEnd - tv.visibleStart)
		tv.setOverflowNavigationEnabled(tv.visibleStart > minStart, tv.visibleStart < maxStart)
		tv.overflowPrev.Raw().Show()
		tv.overflowNext.Raw().Show()
		tv.overflowList.Raw().Show()
	} else {
		tv.setOverflowNavigationEnabled(false, false)
		tv.overflowPrev.Raw().Hide()
		tv.overflowNext.Raw().Hide()
		tv.overflowList.Raw().Hide()
	}
	tv.tabBar.Remove(tv.highlight)
	tv.tabBar.Add(tv.highlight)
	if tv.isTabVisible(tv.activeIndex) {
		active := tv.tabs[tv.activeIndex].btn.Raw()
		tv.highlight.Resize(active.X(), tv.tabBar.Y()+tv.tabBar.H()-indicatorHeight, active.W(), indicatorHeight)
	} else {
		tv.highlight.Resize(tv.tabBar.X(), tv.tabBar.Y()+tv.tabBar.H()-indicatorHeight, 0, indicatorHeight)
	}
}

func (tv *UITabView) setOverflowNavigationEnabled(previous, next bool) {
	if previous {
		tv.overflowPrev.Raw().Activate()
	} else {
		tv.overflowPrev.Raw().Deactivate()
	}
	if next {
		tv.overflowNext.Raw().Activate()
	} else {
		tv.overflowNext.Raw().Deactivate()
	}
}

func (tv *UITabView) isTabVisible(index int) bool {
	return tv != nil && index >= 0 && index < len(tv.tabs) &&
		(index < tv.visiblePinnedCount || (index >= tv.visibleStart && index < tv.visibleEnd))
}

// VisibleRange reports the half-open range of scrollable native tab labels
// displayed and whether overflow navigation is active.
func (tv *UITabView) VisibleRange() (start, end int, overflow bool) {
	if tv == nil || len(tv.tabs) == 0 {
		return 0, 0, false
	}
	minWidth := tv.style.MinTabWidth
	if minWidth <= 0 {
		minWidth = defaultMinTabWidth
	}
	overflow = len(tv.tabs)*minWidth > tv.tabBar.W()
	if !overflow {
		return 0, len(tv.tabs), false
	}
	return tv.visibleStart, tv.visibleEnd, true
}

func (tv *UITabView) scrollVisibleTabs(delta int) {
	start, end, overflow := tv.VisibleRange()
	if !overflow || delta == 0 {
		return
	}
	minStart := 0
	if tv.visiblePinnedCount > 0 {
		minStart = tv.visiblePinnedCount
	}
	maxStart := len(tv.tabs) - (end - start)
	tv.visibleStart += delta
	if tv.visibleStart < minStart {
		tv.visibleStart = minStart
	}
	if tv.visibleStart > maxStart {
		tv.visibleStart = maxStart
	}
	tv.layoutTabs(false)
	tv.raw.Redraw()
}

// Resize updates the native container and every owned tab/content viewport.
// Callers should prefer this over resizing Raw directly so overflow geometry is
// recomputed deterministically.
func (tv *UITabView) Resize(x, y, width, height int) {
	if tv == nil || tv.raw == nil {
		return
	}
	tv.raw.Resize(x, y, width, height)
	tv.tabBar.Resize(x, y, width, defaultTabBarHeight)
	contentHeight := height - defaultTabBarHeight
	if contentHeight < 0 {
		contentHeight = 0
	}
	tv.contentArea.Resize(x, y+defaultTabBarHeight, width, contentHeight)
	for _, item := range tv.tabs {
		if item.content == nil || item.content.View() == nil || item.content.View().Raw() == nil {
			continue
		}
		if raw, ok := item.content.View().Raw().(interface{ Resize(int, int, int, int) }); ok {
			raw.Resize(x, y+defaultTabBarHeight, width, contentHeight)
		}
	}
	tv.relayoutTabs()
	tv.raw.Redraw()
}

func (tv *UITabView) SelectTab(index int) {
	if tv == nil || index < 0 || index >= len(tv.tabs) || index == tv.activeIndex {
		return
	}
	tv.selectTab(index, true)
}

// SelectNext activates the next tab, wrapping from the final tab to the first.
// It reports whether the active tab changed so callers can preserve ordinary key
// behavior when fewer than two tabs exist.
func (tv *UITabView) SelectNext() bool {
	return tv.selectAdjacent(1)
}

// SelectPrevious activates the previous tab, wrapping from the first tab to the
// final tab.
func (tv *UITabView) SelectPrevious() bool {
	return tv.selectAdjacent(-1)
}

func (tv *UITabView) selectAdjacent(delta int) bool {
	if tv == nil || len(tv.tabs) < 2 || tv.activeIndex < 0 || tv.activeIndex >= len(tv.tabs) {
		return false
	}
	next := (tv.activeIndex + delta + len(tv.tabs)) % len(tv.tabs)
	tv.selectTab(next, true)
	return true
}

func (tv *UITabView) selectTab(index int, notify bool) {
	if index < 0 || index >= len(tv.tabs) {
		return
	}
	if tv.activeIndex >= 0 && tv.activeIndex < len(tv.tabs) {
		tv.setContentVisible(tv.tabs[tv.activeIndex], false)
	}
	tv.activeIndex = index
	tv.setContentVisible(tv.tabs[index], true)
	tv.updateSelectionStyles()
	tv.relayoutTabs()
	tv.updateAutomation()
	tv.raw.Redraw()
	if notify && tv.onTabChanged != nil {
		tv.onTabChanged(index)
	}
}

func (tv *UITabView) setContentVisible(item *tabItem, visible bool) {
	if item == nil || item.content == nil || item.content.View() == nil || item.content.View().Raw() == nil {
		return
	}
	if visible {
		if rw, ok := item.content.View().Raw().(interface{ Show() }); ok {
			rw.Show()
		}
		return
	}
	if rw, ok := item.content.View().Raw().(interface{ Hide() }); ok {
		rw.Hide()
	}
}

func (tv *UITabView) updateSelectionStyles() {
	if tv == nil {
		return
	}
	for i, item := range tv.tabs {
		selected := i == tv.activeIndex
		color := tv.style.NormalText
		if selected {
			color = tv.style.ActiveText
		}
		item.btn.SetTitleColor(color)
		item.btn.View().SetAutomationProperty("selected", fmt.Sprintf("%t", selected))
	}
}

func (tv *UITabView) updateAutomation() {
	if tv == nil {
		return
	}
	for i, item := range tv.tabs {
		id := ""
		if tv.automationID != "" {
			id = tv.automationID + ".tab." + item.id
		}
		item.btn.View().SetAutomationID(id).SetAutomationName(item.title).SetAutomationProperty("index", fmt.Sprintf("%d", i)).SetAutomationProperty("closable", fmt.Sprintf("%t", tv.tabClosableItem(item))).SetAutomationProperty("pinned", fmt.Sprintf("%t", item.pinned))
		closeID := ""
		if id != "" {
			closeID = id + ".close"
		}
		item.closeBtn.View().SetAutomationID(closeID).SetAutomationName("Close "+item.title).SetAutomationProperty("tabID", item.id)
	}
	tv.updateSelectionStyles()
}

func (tv *UITabView) OnTabChanged(cb func(index int)) {
	if tv != nil {
		tv.onTabChanged = cb
	}
}

// OnTabListRequested installs an owner callback for the overflow list button.
// The component supplies ordered stable identities while the product owns menu
// wording, policy, and lifecycle.
func (tv *UITabView) OnTabListRequested(cb func(items []TabListItem)) {
	if tv != nil {
		tv.onTabListRequested = cb
	}
}

// RequestTabList dispatches a complete current snapshot only while the strip
// is overflowing. This is also the semantic automation path for the list
// button; callbacks should resolve ID again when an item is eventually chosen.
func (tv *UITabView) RequestTabList() bool {
	if tv == nil || tv.onTabListRequested == nil {
		return false
	}
	_, _, overflow := tv.VisibleRange()
	if !overflow {
		return false
	}
	items := make([]TabListItem, len(tv.tabs))
	for index, item := range tv.tabs {
		items[index] = TabListItem{
			ID:       item.id,
			Title:    item.title,
			Index:    index,
			Selected: index == tv.activeIndex,
			Pinned:   item.pinned,
			Visible:  tv.isTabVisible(index),
		}
	}
	tv.onTabListRequested(items)
	return true
}

// SetTabsClosable shows or hides a native close affordance on every tab. A
// close click only requests closure; the owner remains responsible for applying
// running-session, unsaved-draft, or other domain-specific veto policies.
func (tv *UITabView) SetTabsClosable(closable bool) {
	if tv == nil || tv.tabsClosable == closable {
		return
	}
	tv.tabsClosable = closable
	tv.relayoutTabs()
	tv.raw.Redraw()
}

// SetTabClosable applies an owner policy to one tab without changing the
// tab-list-wide close mode. The policy is owned by the stable tab item, so it
// follows that item across reordering. This is useful for pinned, protected, or
// otherwise non-dismissible tabs while their peers remain closable.
func (tv *UITabView) SetTabClosable(index int, closable bool) bool {
	if tv == nil || index < 0 || index >= len(tv.tabs) {
		return false
	}
	item := tv.tabs[index]
	if item.closable == closable {
		return true
	}
	item.closable = closable
	tv.relayoutTabs()
	tv.updateAutomation()
	tv.raw.Redraw()
	return true
}

// TabClosable reports the per-tab owner policy. Global SetTabsClosable(false)
// can still hide every close affordance without discarding these policies.
func (tv *UITabView) TabClosable(index int) bool {
	return tv != nil && index >= 0 && index < len(tv.tabs) && tv.tabs[index].closable
}

func (tv *UITabView) tabClosableItem(item *tabItem) bool {
	return tv != nil && tv.tabsClosable && item != nil && item.closable && !item.pinned
}

// SetTabPinned moves a tab into or out of the contiguous leading pinned
// partition. The returned index is the tab's new position. Stable identity,
// selection, content, callbacks, and per-tab close policy move with the item.
// Pinned tabs never expose the native close affordance, while unpinning restores
// the owner's existing per-tab close policy.
func (tv *UITabView) SetTabPinned(index int, pinned bool) (int, bool) {
	if tv == nil || index < 0 || index >= len(tv.tabs) {
		return -1, false
	}
	item := tv.tabs[index]
	if item.pinned == pinned {
		return index, true
	}
	item.pinned = pinned
	target := 0
	for _, candidate := range tv.tabs {
		if candidate.pinned {
			target++
		}
	}
	if pinned {
		target--
	}
	if target != index {
		tv.moveTabUnchecked(index, target)
	} else {
		tv.relayoutTabs()
		tv.updateAutomation()
		tv.raw.Redraw()
	}
	return tv.indexOfItem(item), true
}

// TabPinned reports whether the stable tab item at index belongs to the pinned
// partition.
func (tv *UITabView) TabPinned(index int) bool {
	return tv != nil && index >= 0 && index < len(tv.tabs) && tv.tabs[index].pinned
}

// PinnedCount returns the size of the contiguous leading pinned partition.
func (tv *UITabView) PinnedCount() int {
	if tv == nil {
		return 0
	}
	count := 0
	for _, item := range tv.tabs {
		if !item.pinned {
			break
		}
		count++
	}
	return count
}

// OnTabCloseRequested receives the tab's current index when its close
// affordance is activated. The index is resolved at click time after removals,
// so callbacks never retain stale positional identity.
func (tv *UITabView) OnTabCloseRequested(cb func(index int)) {
	if tv != nil {
		tv.onTabCloseRequested = cb
	}
}

// RequestTabClose dispatches the same owner-controlled request used by the
// native close affordance and middle-click gesture. Global, per-tab, and pinned
// close policies are checked before the owner callback runs.
func (tv *UITabView) RequestTabClose(index int) bool {
	if tv == nil || tv.onTabCloseRequested == nil || index < 0 || index >= len(tv.tabs) || !tv.tabClosableItem(tv.tabs[index]) {
		return false
	}
	tv.onTabCloseRequested(index)
	return true
}

func (tv *UITabView) requestTabCloseItem(item *tabItem) bool {
	if tv == nil || item == nil {
		return false
	}
	return tv.RequestTabClose(tv.indexOfItem(item))
}

// OnTabContextMenuRequested installs an owner callback for native right-clicks
// on tab labels. The component reports identity and selection state but does not
// select the tab or construct an application-specific menu.
func (tv *UITabView) OnTabContextMenuRequested(cb func(state TabContextMenuState)) {
	if tv != nil {
		tv.onTabContextMenu = cb
	}
}

// RequestTabContextMenu dispatches the same owner request used by native
// right-click handling. It is also suitable for semantic GUI automation.
func (tv *UITabView) RequestTabContextMenu(index int) bool {
	if tv == nil || tv.onTabContextMenu == nil || index < 0 || index >= len(tv.tabs) {
		return false
	}
	item := tv.tabs[index]
	tv.onTabContextMenu(TabContextMenuState{
		ID:       item.id,
		Title:    item.title,
		Index:    index,
		Selected: index == tv.activeIndex,
		Pinned:   item.pinned,
	})
	return true
}

func (tv *UITabView) requestTabContextMenuItem(item *tabItem) bool {
	if tv == nil || item == nil {
		return false
	}
	return tv.RequestTabContextMenu(tv.indexOfItem(item))
}
