package terminalview

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// Size is the size of the terminal in character cells.
type Size struct {
	Columns int
	Rows    int
}

// KeyEvent is a key press passed to EncodeKey.
type KeyEvent struct {
	Key   int
	Text  string
	State int
}

// ContextMenuState describes the terminal at the time of a right click, for example
// to disable Copy.
type ContextMenuState struct {
	HasSelection bool
	InputEnabled bool
}

// TextMatch is a match in the terminal text. Line, Column and Length count Unicode
// code points.
type TextMatch struct {
	Line   int
	Column int
	Length int
}

// TextSearchOptions controls searching. The zero value ignores case.
type TextSearchOptions struct {
	CaseSensitive     bool
	WholeWord         bool
	RegularExpression bool
}

// SearchText returns all non-overlapping matches in order, ignoring case. A blank
// query matches nothing.
func SearchText(text, query string) []TextMatch {
	return SearchTextWithOptions(text, query, TextSearchOptions{})
}

// SearchTextWithOptions is SearchText with options.
func SearchTextWithOptions(text, query string, options TextSearchOptions) []TextMatch {
	if strings.TrimSpace(query) == "" {
		return nil
	}
	if options.RegularExpression {
		return searchTextRegularExpression(text, query, options)
	}
	needle := []rune(query)
	if len(needle) == 0 {
		return nil
	}
	var matches []TextMatch
	for lineIndex, line := range strings.Split(text, "\n") {
		haystack := []rune(strings.TrimSuffix(line, "\r"))
		for column := 0; column+len(needle) <= len(haystack); {
			candidate := haystack[column : column+len(needle)]
			matched := equalFoldRunes(candidate, needle)
			if options.CaseSensitive {
				matched = equalRunes(candidate, needle)
			}
			if matched && (!options.WholeWord || hasWordBoundaries(haystack, column, len(needle))) {
				matches = append(matches, TextMatch{Line: lineIndex, Column: column, Length: len(needle)})
				column += len(needle)
				continue
			}
			column++
		}
	}
	return matches
}

// ValidateTextSearchQuery returns an error if a query cannot be searched. Only
// regular expressions can be invalid.
func ValidateTextSearchQuery(query string, options TextSearchOptions) error {
	if !options.RegularExpression || strings.TrimSpace(query) == "" {
		return nil
	}
	_, err := compileTextSearchRegexp(query, options.CaseSensitive)
	return err
}

func searchTextRegularExpression(text, query string, options TextSearchOptions) []TextMatch {
	expression, err := compileTextSearchRegexp(query, options.CaseSensitive)
	if err != nil {
		return nil
	}
	var matches []TextMatch
	for lineIndex, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		runes := []rune(line)
		for _, location := range expression.FindAllStringIndex(line, -1) {
			column := utf8.RuneCountInString(line[:location[0]])
			length := utf8.RuneCountInString(line[location[0]:location[1]])
			if options.WholeWord && !hasWordBoundaries(runes, column, length) {
				continue
			}
			matches = append(matches, TextMatch{Line: lineIndex, Column: column, Length: length})
		}
	}
	return matches
}

func compileTextSearchRegexp(query string, caseSensitive bool) (*regexp.Regexp, error) {
	if !caseSensitive {
		query = "(?i:" + query + ")"
	}
	return regexp.Compile(query)
}

func hasWordBoundaries(text []rune, start, length int) bool {
	return (start == 0 || !isWordRune(text[start-1])) &&
		(start+length == len(text) || !isWordRune(text[start+length]))
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r)
}

func equalRunes(left, right []rune) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func equalFoldRunes(left, right []rune) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if !equalFoldRune(left[i], right[i]) {
			return false
		}
	}
	return true
}

func equalFoldRune(left, right rune) bool {
	if left == right {
		return true
	}
	for candidate := unicode.SimpleFold(left); candidate != left; candidate = unicode.SimpleFold(candidate) {
		if candidate == right {
			return true
		}
	}
	return false
}

type terminalClipboardAction uint8

const (
	terminalClipboardNone terminalClipboardAction = iota
	terminalClipboardCopy
	terminalClipboardPaste
)

type terminalScrollAction uint8

const (
	terminalScrollNone terminalScrollAction = iota
	terminalScrollPageUp
	terminalScrollPageDown
	terminalScrollTop
	terminalScrollBottom
)

func clipboardActionForKey(event KeyEvent) terminalClipboardAction {
	ctrl := event.State&fltk_bridge.CTRL != 0
	shift := event.State&fltk_bridge.SHIFT != 0
	if ctrl && shift && (event.Key == int('c') || event.Key == int('C')) {
		return terminalClipboardCopy
	}
	if (ctrl && shift && (event.Key == int('v') || event.Key == int('V'))) || (shift && !ctrl && event.Key == fltk_bridge.INSERT) {
		return terminalClipboardPaste
	}
	return terminalClipboardNone
}

func scrollActionForKey(event KeyEvent) terminalScrollAction {
	if event.State&fltk_bridge.SHIFT == 0 || event.State&fltk_bridge.CTRL != 0 || event.State&fltk_bridge.ALT != 0 {
		return terminalScrollNone
	}
	switch event.Key {
	case fltk_bridge.PAGE_UP:
		return terminalScrollPageUp
	case fltk_bridge.PAGE_DOWN:
		return terminalScrollPageDown
	case fltk_bridge.HOME:
		return terminalScrollTop
	case fltk_bridge.END:
		return terminalScrollBottom
	default:
		return terminalScrollNone
	}
}

// UITerminalView is a terminal with scrollback, selection and key input. The
// application owns the process or network connection.
type UITerminalView struct {
	v                  view.UIView
	raw                *fltk_bridge.Terminal
	onInput            func([]byte)
	onResize           func(Size)
	lastSize           Size
	inputBound         bool
	inputEnabled       bool
	shortcuts          []terminalShortcut
	onContextMenu      func(ContextMenuState)
	textObservers      map[uint64]func()
	titleObservers     map[uint64]func(string)
	directoryObservers map[uint64]func(WorkingDirectory)
	bellObservers      map[uint64]func()
	nextObserver       uint64
	stream             terminalStreamFilter
}

type terminalShortcut struct {
	shortcut int
	handler  func()
}

func NewUITerminalView(r *foundation.Rect) *UITerminalView {
	if r == nil {
		r = &foundation.Rect{X: 0, Y: 0, Width: 640, Height: 400}
	}
	raw := fltk_bridge.NewTerminal(r.X, r.Y, r.Width, r.Height)
	// Otherwise new widgets would become children of the terminal.
	raw.End()
	raw.SetHorizontalScrollbar(fltk_bridge.TerminalScrollbarOff)
	t := &UITerminalView{raw: raw, inputEnabled: true}
	t.v.BindRaw(raw)
	t.v.SetAutomationRole("terminal").SetAutomationName("Terminal")
	t.v.SetAutomationProperty("inputEnabled", "true")
	t.v.SetAutomationValueHandler(func() (string, bool) { return t.Text(), true })
	t.v.On(fltk_bridge.PUSH, func(fltk_bridge.Event) bool {
		raw.TakeFocus()
		if t.dispatchContextMenu(fltk_bridge.EventButton()) {
			return true
		}
		return false
	})
	raw.SetResizeHandler(func() {
		raw.FitDisplayColumns()
		t.publishSize()
	})
	return t
}

func (t *UITerminalView) View() *view.UIView {
	if t == nil {
		return nil
	}
	return &t.v
}

func (t *UITerminalView) Raw() *fltk_bridge.Terminal {
	if t == nil {
		return nil
	}
	return t.raw
}

func (t *UITerminalView) Feed(data []byte) {
	if t != nil && t.raw != nil {
		filtered := t.stream.Filter(data)
		for _, title := range t.stream.takeTitles() {
			t.notifyTitleChanged(title)
		}
		for _, directory := range t.stream.takeDirectories() {
			t.notifyWorkingDirectoryChanged(directory)
		}
		for range t.stream.takeBells() {
			t.notifyBell()
		}
		if len(filtered) == 0 {
			return
		}
		t.raw.AppendBytes(filtered)
		t.notifyTextChanged()
	}
}

// ObserveTitleChanged calls handler when the running program sets the title. The
// returned function removes the observer.
func (t *UITerminalView) ObserveTitleChanged(handler func(string)) func() {
	if t == nil || handler == nil {
		return func() {}
	}
	if t.titleObservers == nil {
		t.titleObservers = make(map[uint64]func(string))
	}
	t.nextObserver++
	id := t.nextObserver
	t.titleObservers[id] = handler
	return func() { delete(t.titleObservers, id) }
}

func (t *UITerminalView) notifyTitleChanged(title string) {
	if t == nil || len(t.titleObservers) == 0 {
		return
	}
	observers := make([]func(string), 0, len(t.titleObservers))
	for _, observer := range t.titleObservers {
		observers = append(observers, observer)
	}
	for _, observer := range observers {
		observer(title)
	}
}

// ObserveWorkingDirectoryChanged calls handler with the absolute path reported by
// the shell. Check Host before using the path. The returned function removes the
// observer.
func (t *UITerminalView) ObserveWorkingDirectoryChanged(handler func(WorkingDirectory)) func() {
	if t == nil || handler == nil {
		return func() {}
	}
	if t.directoryObservers == nil {
		t.directoryObservers = make(map[uint64]func(WorkingDirectory))
	}
	t.nextObserver++
	id := t.nextObserver
	t.directoryObservers[id] = handler
	return func() { delete(t.directoryObservers, id) }
}

func (t *UITerminalView) notifyWorkingDirectoryChanged(directory WorkingDirectory) {
	if t == nil || len(t.directoryObservers) == 0 {
		return
	}
	observers := make([]func(WorkingDirectory), 0, len(t.directoryObservers))
	for _, observer := range t.directoryObservers {
		observers = append(observers, observer)
	}
	for _, observer := range observers {
		observer(directory)
	}
}

// ObserveBell calls handler when the terminal bell rings. The returned function
// removes the observer.
func (t *UITerminalView) ObserveBell(handler func()) func() {
	if t == nil || handler == nil {
		return func() {}
	}
	if t.bellObservers == nil {
		t.bellObservers = make(map[uint64]func())
	}
	t.nextObserver++
	id := t.nextObserver
	t.bellObservers[id] = handler
	return func() { delete(t.bellObservers, id) }
}

func (t *UITerminalView) notifyBell() {
	if t == nil || len(t.bellObservers) == 0 {
		return
	}
	observers := make([]func(), 0, len(t.bellObservers))
	for _, observer := range t.bellObservers {
		observers = append(observers, observer)
	}
	for _, observer := range observers {
		observer()
	}
}

func (t *UITerminalView) Append(text string) { t.Feed([]byte(text)) }

func (t *UITerminalView) Text() string {
	if t == nil || t.raw == nil {
		return ""
	}
	return t.raw.Text()
}

// SearchText searches the terminal text including scrollback, ignoring case.
func (t *UITerminalView) SearchText(query string) []TextMatch {
	return t.SearchTextWithOptions(query, TextSearchOptions{})
}

// SearchTextWithOptions is SearchText with options.
func (t *UITerminalView) SearchTextWithOptions(query string, options TextSearchOptions) []TextMatch {
	if t == nil {
		return nil
	}
	return SearchTextWithOptions(t.Text(), query, options)
}

// ObserveTextChanged calls handler when the terminal text changes. The returned
// function removes the observer.
func (t *UITerminalView) ObserveTextChanged(handler func()) func() {
	if t == nil || handler == nil {
		return func() {}
	}
	if t.textObservers == nil {
		t.textObservers = make(map[uint64]func())
	}
	t.nextObserver++
	id := t.nextObserver
	t.textObservers[id] = handler
	return func() { delete(t.textObservers, id) }
}

func (t *UITerminalView) notifyTextChanged() {
	if t == nil || len(t.textObservers) == 0 {
		return
	}
	observers := make([]func(), 0, len(t.textObservers))
	for _, observer := range t.textObservers {
		observers = append(observers, observer)
	}
	for _, observer := range observers {
		observer()
	}
}

func (t *UITerminalView) Clear() {
	if t != nil && t.raw != nil {
		t.raw.Clear()
		t.notifyTextChanged()
	}
}

func (t *UITerminalView) ClearHistory() {
	if t != nil && t.raw != nil {
		t.raw.ClearHistory()
		t.notifyTextChanged()
	}
}

// SelectedText returns the selected text.
func (t *UITerminalView) SelectedText() string {
	if t == nil || t.raw == nil {
		return ""
	}
	return t.raw.SelectedText()
}

// HasSelection reports whether text is selected.
func (t *UITerminalView) HasSelection() bool {
	return t.SelectedText() != ""
}

// CopySelection copies the selected text. It returns false if there is none.
func (t *UITerminalView) CopySelection() bool {
	selected := t.SelectedText()
	if selected == "" {
		return false
	}
	fltk_bridge.CopyToClipboard(selected)
	return true
}

// CopyAllText copies the terminal text including scrollback. It returns false if
// there is none.
func (t *UITerminalView) CopyAllText() bool {
	if t == nil || t.raw == nil {
		return false
	}
	text := t.raw.Text()
	if strings.TrimSpace(text) == "" {
		return false
	}
	fltk_bridge.CopyToClipboard(text)
	return true
}

// PasteClipboard sends the clipboard text to OnInput. It is bracketed if the shell
// has enabled bracketed paste.
func (t *UITerminalView) PasteClipboard() {
	if t != nil && t.raw != nil && t.inputEnabled {
		t.raw.PasteClipboard()
	}
}

// SetInputEnabled sets whether keys and pasted text reach OnInput. Selecting,
// copying, scrolling and shortcuts keep working.
func (t *UITerminalView) SetInputEnabled(enabled bool) {
	if t == nil {
		return
	}
	t.inputEnabled = enabled
	t.v.SetAutomationProperty("inputEnabled", strconv.FormatBool(enabled))
}

func (t *UITerminalView) InputEnabled() bool {
	return t != nil && t.inputEnabled
}

func (t *UITerminalView) deliverInput(data []byte) bool {
	if t == nil || len(data) == 0 {
		return false
	}
	if !t.inputEnabled {
		return true
	}
	if t.onInput == nil {
		return false
	}
	t.onInput(append([]byte(nil), data...))
	return true
}

func (t *UITerminalView) preparePaste(data []byte) []byte {
	if t == nil || len(data) == 0 || !t.stream.bracketedPaste {
		return data
	}
	wrapped := make([]byte, 0, len(data)+12)
	wrapped = append(wrapped, "\x1b[200~"...)
	wrapped = append(wrapped, data...)
	wrapped = append(wrapped, "\x1b[201~"...)
	return wrapped
}

func (t *UITerminalView) Reset() {
	if t != nil && t.raw != nil {
		t.stream.Reset()
		t.raw.Reset()
		t.notifyTextChanged()
	}
}

func (t *UITerminalView) SetFont(font fltk_bridge.Font) {
	if t != nil && t.raw != nil {
		t.raw.SetTextFont(font)
		t.publishSize()
	}
}

func (t *UITerminalView) SetFontSize(size int) {
	if t != nil && t.raw != nil {
		t.raw.SetTextSize(size)
		t.publishSize()
	}
}

func (t *UITerminalView) SetTextColor(color uint) {
	if t != nil && t.raw != nil {
		t.raw.SetTextColor(fltk_bridge.Color(color))
	}
}

func (t *UITerminalView) SetBackgroundColor(color uint) {
	if t != nil && t.raw != nil {
		t.raw.SetBackgroundColor(fltk_bridge.Color(color))
	}
}

func (t *UITerminalView) SetSelectionColors(foreground, background uint) {
	if t != nil && t.raw != nil {
		t.raw.SetSelectionColors(fltk_bridge.Color(foreground), fltk_bridge.Color(background))
	}
}

func (t *UITerminalView) SetHistoryRows(rows int) {
	if t != nil && t.raw != nil && rows >= 0 {
		t.raw.SetHistoryRows(rows)
		t.notifyTextChanged()
	}
}

// ScrollOffset returns the number of rows above the live bottom.
func (t *UITerminalView) ScrollOffset() int {
	if t == nil || t.raw == nil {
		return 0
	}
	return t.raw.ScrollOffset()
}

func (t *UITerminalView) ScrollToOffset(rowsFromBottom int) {
	if t != nil && t.raw != nil {
		t.raw.ScrollTo(rowsFromBottom)
	}
}

func (t *UITerminalView) ScrollByRows(rows int) {
	if t != nil && t.raw != nil {
		t.raw.ScrollTo(t.raw.ScrollOffset() + rows)
	}
}

func (t *UITerminalView) ScrollToTop() {
	if t != nil && t.raw != nil {
		t.raw.ScrollTo(t.raw.ScrollMaximum())
	}
}

func (t *UITerminalView) ScrollToBottom() { t.ScrollToOffset(0) }

// RevealTextMatch scrolls a match near the center and keeps the selection.
func (t *UITerminalView) RevealTextMatch(match TextMatch) {
	if t == nil || t.raw == nil || match.Line < 0 {
		return
	}
	totalLines := len(strings.Split(t.Text(), "\n"))
	if match.Line >= totalLines {
		return
	}
	rowsBelow := totalLines - 1 - match.Line
	target := rowsBelow - t.Size().Rows/2
	if target < 0 {
		target = 0
	}
	t.ScrollToOffset(target)
}

func (t *UITerminalView) SetMargins(left, top, right, bottom int) {
	if t != nil && t.raw != nil {
		t.raw.SetMargins(left, top, right, bottom)
		t.publishSize()
	}
}

func (t *UITerminalView) SetRedrawRate(seconds float32) {
	if t != nil && t.raw != nil && seconds > 0 {
		t.raw.SetRedrawRate(seconds)
	}
}

func (t *UITerminalView) Size() Size {
	if t == nil || t.raw == nil {
		return Size{}
	}
	return Size{Columns: t.raw.DisplayColumns(), Rows: t.raw.DisplayRows()}
}

// OnShortcut runs handler instead of sending the shortcut to OnInput while the
// terminal has focus.
func (t *UITerminalView) OnShortcut(shortcut int, handler func()) {
	if t == nil || shortcut == 0 || handler == nil {
		return
	}
	for i := range t.shortcuts {
		if t.shortcuts[i].shortcut == shortcut {
			t.shortcuts[i].handler = handler
			return
		}
	}
	t.shortcuts = append(t.shortcuts, terminalShortcut{shortcut: shortcut, handler: handler})
}

// OnContextMenu calls handler on a right click. The application shows the menu.
func (t *UITerminalView) OnContextMenu(handler func(ContextMenuState)) {
	if t != nil {
		t.onContextMenu = handler
	}
}

func (t *UITerminalView) dispatchContextMenu(button fltk_bridge.MouseButton) bool {
	if t == nil || t.onContextMenu == nil || button != fltk_bridge.RightMouse {
		return false
	}
	t.onContextMenu(ContextMenuState{HasSelection: t.HasSelection(), InputEnabled: t.InputEnabled()})
	return true
}

func (t *UITerminalView) dispatchShortcut(matches func(int) bool) bool {
	if t == nil || matches == nil {
		return false
	}
	for _, shortcut := range t.shortcuts {
		if matches(shortcut.shortcut) {
			shortcut.handler()
			return true
		}
	}
	return false
}

// OnInput calls handler with the bytes to send to the PTY or SSH connection.
func (t *UITerminalView) OnInput(handler func([]byte)) {
	if t == nil {
		return
	}
	t.onInput = handler
	if t.inputBound {
		return
	}
	t.inputBound = true
	t.v.On(fltk_bridge.KEYDOWN, func(fltk_bridge.Event) bool {
		event := KeyEvent{Key: fltk_bridge.EventKey(), Text: fltk_bridge.EventText(), State: fltk_bridge.EventState()}
		if t.dispatchShortcut(fltk_bridge.TestShortcut) {
			return true
		}
		switch clipboardActionForKey(event) {
		case terminalClipboardCopy:
			t.CopySelection()
			return true
		case terminalClipboardPaste:
			t.PasteClipboard()
			return true
		}
		switch scrollActionForKey(event) {
		case terminalScrollPageUp:
			t.ScrollByRows(max(1, t.Size().Rows-1))
			return true
		case terminalScrollPageDown:
			t.ScrollByRows(-max(1, t.Size().Rows-1))
			return true
		case terminalScrollTop:
			t.ScrollToTop()
			return true
		case terminalScrollBottom:
			t.ScrollToBottom()
			return true
		}
		data, handled := EncodeKey(event)
		if !handled || len(data) == 0 {
			return false
		}
		return t.deliverInput(data)
	})
	t.v.On(fltk_bridge.PASTE, func(fltk_bridge.Event) bool {
		if fltk_bridge.EventText() == "" {
			return false
		}
		return t.deliverInput(t.preparePaste([]byte(fltk_bridge.EventText())))
	})
}

func (t *UITerminalView) OnResize(handler func(Size)) {
	if t == nil {
		return
	}
	t.onResize = handler
	t.publishSize()
}

func (t *UITerminalView) publishSize() {
	if t == nil {
		return
	}
	size := t.Size()
	if size.Columns <= 0 || size.Rows <= 0 || size == t.lastSize {
		return
	}
	t.lastSize = size
	if t.onResize != nil {
		t.onResize(size)
	}
}

func (t *UITerminalView) SetAutomationID(id string) *UITerminalView {
	if t != nil {
		t.v.SetAutomationID(id)
	}
	return t
}

func (t *UITerminalView) SetAutomationName(name string) *UITerminalView {
	if t != nil {
		t.v.SetAutomationName(name)
	}
	return t
}

// EncodeKey returns the xterm input bytes for a key press. It returns false for
// clipboard and scrolling shortcuts and for keys without input bytes.
func EncodeKey(event KeyEvent) ([]byte, bool) {
	if clipboardActionForKey(event) != terminalClipboardNone || scrollActionForKey(event) != terminalScrollNone {
		return nil, false
	}
	ctrl := event.State&fltk_bridge.CTRL != 0
	shift := event.State&fltk_bridge.SHIFT != 0
	alt := event.State&fltk_bridge.ALT != 0

	var data []byte
	switch event.Key {
	case fltk_bridge.ENTER_KEY:
		data = []byte{'\r'}
	case fltk_bridge.TAB:
		if shift {
			data = []byte("\x1b[Z")
		} else {
			data = []byte{'\t'}
		}
	case fltk_bridge.BACKSPACE:
		data = []byte{0x7f}
	case fltk_bridge.ESCAPE:
		data = []byte{0x1b}
	case fltk_bridge.UP:
		data = []byte("\x1b[A")
	case fltk_bridge.DOWN:
		data = []byte("\x1b[B")
	case fltk_bridge.RIGHT:
		data = []byte("\x1b[C")
	case fltk_bridge.LEFT:
		data = []byte("\x1b[D")
	case fltk_bridge.HOME:
		data = []byte("\x1b[H")
	case fltk_bridge.END:
		data = []byte("\x1b[F")
	case fltk_bridge.INSERT:
		data = []byte("\x1b[2~")
	case fltk_bridge.DELETE:
		data = []byte("\x1b[3~")
	case fltk_bridge.PAGE_UP:
		data = []byte("\x1b[5~")
	case fltk_bridge.PAGE_DOWN:
		data = []byte("\x1b[6~")
	default:
		if event.Key >= fltk_bridge.F1 && event.Key <= fltk_bridge.F4 {
			data = []byte{0x1b, 'O', byte('P' + event.Key - fltk_bridge.F1)}
		} else if event.Key >= fltk_bridge.F5 && event.Key <= fltk_bridge.F12 {
			codes := [...]string{"15", "17", "18", "19", "20", "21", "23", "24"}
			data = []byte("\x1b[" + codes[event.Key-fltk_bridge.F5] + "~")
		} else if ctrl {
			key := event.Key
			if key >= 'a' && key <= 'z' {
				key -= 'a' - 'A'
			}
			if key >= '@' && key <= '_' {
				data = []byte{byte(key & 0x1f)}
			}
		} else if event.Text != "" && !strings.ContainsRune(event.Text, '\x00') {
			data = []byte(event.Text)
		}
	}
	if len(data) == 0 {
		return nil, false
	}
	if alt && data[0] != 0x1b {
		data = append([]byte{0x1b}, data...)
	}
	return data, true
}
