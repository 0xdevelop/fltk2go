package main

import (
	"errors"
	"log"
	"os/exec"
	"strings"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/group"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

const (
	winW     = 1200
	winH     = 760
	sidebarW = 220
	headerH  = 184
	buttonW  = 132
	buttonH  = 34
)

// launcher is the window that lists all examples and previews one of them.
type launcher struct {
	win     *window.UIWindow
	list    *fltk_bridge.HoldBrowser
	title   *label.UILabel
	summary *label.UILabel
	points  *label.UILabel
	preview *previewPane
	mode    *button.UIButton
}

func newLauncher() *launcher {
	l := &launcher{win: window.NewUIWindow(winW, winH, "FLTK2Go Examples")}
	l.win.Raw().SetColor(fltk_bridge.Color(theme.Color(theme.Background)))
	l.win.Raw().Begin()
	l.buildSidebar()
	l.buildHeader()
	l.preview = newPreviewPane(sidebarW+1, headerH+1, winW-sidebarW-1, winH-headerH-1)
	l.preview.scroll.SetBox(fltk_bridge.FLAT_BOX)
	l.preview.scroll.SetColor(fltk_bridge.Color(theme.Color(theme.Background)))
	l.preview.view.SetAutomationID("examples.preview").
		SetAutomationName("Examples preview area").
		SetAutomationRole("region")
	l.win.Raw().End()
	l.win.Raw().Resizable(l.preview.scroll)
	return l
}

func (l *launcher) buildSidebar() {
	root := l.win.RootView()
	sidebar := group.NewUIGroup(&foundation.Rect{Width: sidebarW, Height: winH})
	sidebar.SetBackgroundColor(theme.Color(theme.Surface))
	root.AddSubview(sidebar)

	sidebar.AddSubview(label.NewUILabelWithOptions(
		&foundation.Rect{X: theme.SpaceL, Y: theme.SpaceM, Width: sidebarW - 2*theme.SpaceL, Height: 28},
		"Examples", label.StyleFor(label.Heading)))

	l.list = fltk_bridge.NewHoldBrowser(theme.SpaceS, 48, sidebarW-2*theme.SpaceS, winH-48-theme.SpaceS)
	l.list.End()
	l.list.SetBox(fltk_bridge.FLAT_BOX)
	l.list.SetColor(fltk_bridge.Color(theme.Color(theme.Surface)))
	for _, e := range examples {
		l.list.Add(e.title)
	}
	l.list.SetCallback(func() { l.selectIndex(l.list.Value() - 1) })
	sidebar.Raw().Add(l.list)
	sidebar.Raw().Resizable(l.list)

	listView := &view.UIView{}
	listView.BindRaw(l.list)
	listView.SetAutomationID("examples.launcher.list").
		SetAutomationName("Examples list").
		SetAutomationRole("listbox").
		SetAutomationTextHandlers(l.selectTitle, l.selectedTitle).
		SetAutomationValueHandler(l.selectedTitle)

	line := group.NewUIGroup(&foundation.Rect{X: sidebarW, Width: 1, Height: winH})
	line.SetBackgroundColor(theme.Color(theme.Border))
	root.AddSubview(line)
}

func (l *launcher) buildHeader() {
	const x, w = sidebarW + 1, winW - sidebarW - 1
	header := group.NewUIGroup(&foundation.Rect{X: x, Width: w, Height: headerH})
	header.SetBackgroundColor(theme.Color(theme.Surface))
	l.win.RootView().AddSubview(header)

	left := x + theme.SpaceXL
	buttons := 2*buttonW + theme.SpaceS
	text := func(y, width, height int, role label.TextRole) *label.UILabel {
		style := label.StyleFor(role)
		style.Align |= fltk_bridge.ALIGN_TOP
		added := label.NewUILabelWithOptions(&foundation.Rect{X: left, Y: y, Width: width, Height: height}, "", style)
		header.AddSubview(added)
		return added
	}
	l.title = text(theme.SpaceL, w-buttons-3*theme.SpaceXL, 30, label.Title)
	l.summary = text(52, w-2*theme.SpaceXL, 22, label.Body)
	l.points = text(78, w-2*theme.SpaceXL, headerH-78-theme.SpaceS, label.Caption)

	right := x + w - theme.SpaceXL - buttonW
	run := button.NewUIButton(&foundation.Rect{X: right, Y: theme.SpaceM, Width: buttonW, Height: buttonH}, "Run separately").
		SetVariant(button.Primary)
	run.View().SetTooltip("Start this example in its own process").
		SetAutomationID("examples.launcher.run_selected").
		SetAutomationName("Run selected example in new process")
	run.OnTouchUpInside(l.runSelected)
	header.AddSubview(run)

	l.mode = button.NewUIButton(&foundation.Rect{X: right - theme.SpaceS - buttonW, Y: theme.SpaceM, Width: buttonW, Height: buttonH}, "Dark theme").
		SetVariant(button.Secondary)
	l.mode.View().SetAutomationID("examples.launcher.theme")
	l.mode.OnTouchUpInside(l.toggleTheme)
	// The Theme example can switch as well, so the title follows the theme.
	theme.OnChange(func(now theme.Theme) {
		if now.Dark {
			l.mode.SetTitle("Light theme")
		} else {
			l.mode.SetTitle("Dark theme")
		}
	})
	header.AddSubview(l.mode)

	line := group.NewUIGroup(&foundation.Rect{X: x, Y: headerH, Width: w, Height: 1})
	line.SetBackgroundColor(theme.Color(theme.Border))
	l.win.RootView().AddSubview(line)
}

func (l *launcher) toggleTheme() {
	next := theme.Dark()
	if now, ok := theme.Current(); ok && now.Dark {
		next = theme.Light()
	}
	theme.Apply(next)
}

func (l *launcher) selectIndex(index int) {
	if index < 0 || index >= len(examples) {
		return
	}
	e := examples[index]
	l.list.SetValue(index + 1)
	l.title.SetText(e.title)
	summary := e.summary
	if e.note != "" {
		summary += " " + e.note
	}
	l.summary.SetText(summary)
	l.points.SetText("•  " + strings.Join(e.points, "\n•  "))
	l.preview.show(e.buildFunc)
}

func (l *launcher) selectTitle(title string) error {
	for index, e := range examples {
		if e.title == title {
			l.selectIndex(index)
			return nil
		}
	}
	return errors.New("example not found")
}

func (l *launcher) selectedTitle() (string, bool) {
	index := l.list.Value() - 1
	if index < 0 || index >= len(examples) {
		return "", true
	}
	return examples[index].title, true
}

func (l *launcher) runSelected() {
	index := l.list.Value() - 1
	if index < 0 || index >= len(examples) {
		return
	}
	cmd := exec.Command("go", "run", examples[index].dir+"/main.go")
	if err := cmd.Start(); err != nil {
		log.Printf("run %s: %v", examples[index].dir, err)
		return
	}
	go func() { _ = cmd.Wait() }()
}
