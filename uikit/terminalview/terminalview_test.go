package terminalview

import (
	"bytes"
	"strings"
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestTerminalStreamFilterStripsShellMetadataAndPreservesDisplayCSI(t *testing.T) {
	filter := terminalStreamFilter{}
	chunks := [][]byte{
		[]byte("before\x1b]0;ubuntu@host: ~"),
		[]byte("\x07\x1b[?2004h\x1b[32m简体·繁體·Русский"),
		[]byte("\x1b[0m\x1b[?2004l after"),
	}
	var got []byte
	for _, chunk := range chunks {
		got = append(got, filter.Filter(chunk)...)
	}
	want := []byte("before\x1b[32m简体·繁體·Русский\x1b[0m after")
	if !bytes.Equal(got, want) {
		t.Fatalf("filtered stream = %q, want %q", got, want)
	}
}

func TestTerminalStreamFilterHandlesSplitEscapeTerminators(t *testing.T) {
	filter := terminalStreamFilter{}
	var got []byte
	for _, chunk := range [][]byte{[]byte("a\x1b"), []byte("]2;title\x1b"), []byte("\\b\x1b["), []byte("31mred")} {
		got = append(got, filter.Filter(chunk)...)
	}
	if want := []byte("ab\x1b[31mred"); !bytes.Equal(got, want) {
		t.Fatalf("filtered split stream = %q, want %q", got, want)
	}
}

func TestTerminalTitleObserversReceiveBoundedOSCZeroAndTwoAcrossChunks(t *testing.T) {
	guitest.Run(t, testTerminalTitleObserversReceiveBoundedOSCZeroAndTwoAcrossChunks)
}

func testTerminalTitleObserversReceiveBoundedOSCZeroAndTwoAcrossChunks(t *testing.T) {
	terminal := NewUITerminalView(nil)
	var titles []string
	stop := terminal.ObserveTitleChanged(func(title string) { titles = append(titles, title) })

	terminal.Feed([]byte("before\x1b]0;~/pro"))
	terminal.Feed([]byte("ject\x07after\x1b]1;ignored\x07"))
	terminal.Feed([]byte("\x1b]2;deploy\x1b"))
	terminal.Feed([]byte("\\"))
	stop()
	stop()
	terminal.Feed([]byte("\x1b]2;not observed\x07"))

	if got := strings.TrimSuffix(terminal.Text(), "\n"); got != "beforeafter" {
		t.Fatalf("OSC metadata leaked into rendered text: %q", got)
	}
	if want := []string{"~/project", "deploy"}; len(titles) != len(want) || titles[0] != want[0] || titles[1] != want[1] {
		t.Fatalf("title notifications = %#v, want %#v", titles, want)
	}
}

func TestTerminalTitleObserverRejectsControlsInvalidUTF8AndBoundsLongTitles(t *testing.T) {
	guitest.Run(t, testTerminalTitleObserverRejectsControlsInvalidUTF8AndBoundsLongTitles)
}

func testTerminalTitleObserverRejectsControlsInvalidUTF8AndBoundsLongTitles(t *testing.T) {
	terminal := NewUITerminalView(nil)
	var titles []string
	terminal.ObserveTitleChanged(func(title string) { titles = append(titles, title) })
	terminal.Feed([]byte("\x1b]2;safe\x00spoof\x07"))
	terminal.Feed([]byte{'\x1b', ']', '2', ';', 0xff, '\x07'})
	terminal.Feed([]byte("\x1b]2;" + string(bytes.Repeat([]byte("界"), 180)) + "\x07"))

	if len(titles) != 1 {
		t.Fatalf("accepted title count = %d, want only bounded valid title: %#v", len(titles), titles)
	}
	if got := []rune(titles[0]); len(got) != 128 {
		t.Fatalf("bounded title length = %d runes, want 128", len(got))
	}
}

func TestTerminalWorkingDirectoryObserversReceiveDecodedOSCSevenAcrossChunks(t *testing.T) {
	guitest.Run(t, testTerminalWorkingDirectoryObserversReceiveDecodedOSCSevenAcrossChunks)
}

func testTerminalWorkingDirectoryObserversReceiveDecodedOSCSevenAcrossChunks(t *testing.T) {
	terminal := NewUITerminalView(nil)
	var directories []WorkingDirectory
	stop := terminal.ObserveWorkingDirectoryChanged(func(directory WorkingDirectory) {
		directories = append(directories, directory)
	})

	terminal.Feed([]byte("before\x1b]7;file://workstation/home/user/My%20Pro"))
	terminal.Feed([]byte("ject\x07after"))
	terminal.Feed([]byte("\x1b]7;file:///tmp/%E7%BB%88%E7%AB%AF\x1b"))
	terminal.Feed([]byte("\\"))
	stop()
	stop()
	terminal.Feed([]byte("\x1b]7;file:///not-observed\x07"))

	if got := strings.TrimSuffix(terminal.Text(), "\n"); got != "beforeafter" {
		t.Fatalf("OSC 7 metadata leaked into rendered text: %q", got)
	}
	want := []WorkingDirectory{
		{Host: "workstation", Path: "/home/user/My Project"},
		{Path: "/tmp/终端"},
	}
	if len(directories) != len(want) || directories[0] != want[0] || directories[1] != want[1] {
		t.Fatalf("working-directory notifications = %#v, want %#v", directories, want)
	}
}

func TestTerminalWorkingDirectoryObserverRejectsUnsafeOSCSevenValues(t *testing.T) {
	guitest.Run(t, testTerminalWorkingDirectoryObserverRejectsUnsafeOSCSevenValues)
}

func testTerminalWorkingDirectoryObserverRejectsUnsafeOSCSevenValues(t *testing.T) {
	terminal := NewUITerminalView(nil)
	var directories []WorkingDirectory
	terminal.ObserveWorkingDirectoryChanged(func(directory WorkingDirectory) {
		directories = append(directories, directory)
	})

	for _, sequence := range []string{
		"\x1b]7;https://example.com/tmp\x07",
		"\x1b]7;file://host/relative/../tmp\x07",
		"\x1b]7;file:///tmp/%00spoof\x07",
		"\x1b]7;file:///tmp/%ZZ\x07",
		"\x1b]7;file:///" + strings.Repeat("a", 4096) + "\x07",
	} {
		terminal.Feed([]byte(sequence))
	}
	if len(directories) != 0 {
		t.Fatalf("unsafe OSC 7 values were accepted: %#v", directories)
	}
}

func TestTerminalBellObserversReceiveOnlyDisplayBells(t *testing.T) {
	guitest.Run(t, testTerminalBellObserversReceiveOnlyDisplayBells)
}

func testTerminalBellObserversReceiveOnlyDisplayBells(t *testing.T) {
	terminal := NewUITerminalView(nil)
	bells := 0
	stop := terminal.ObserveBell(func() { bells++ })

	terminal.Feed([]byte("before\x07after\x1b]2;title\x07"))
	terminal.Feed([]byte("\x1b]2;split\x1b"))
	terminal.Feed([]byte("\\\x07"))
	stop()
	stop()
	terminal.Feed([]byte("\x07"))

	if bells != 2 {
		t.Fatalf("bell notifications = %d, want 2 display bells", bells)
	}
}

func TestTerminalStreamFilterTracksBracketedPasteModeAcrossChunks(t *testing.T) {
	filter := terminalStreamFilter{}
	var got []byte
	for _, chunk := range [][]byte{[]byte("ready\x1b[?20"), []byte("04h"), []byte(" prompt")} {
		got = append(got, filter.Filter(chunk)...)
	}
	if string(got) != "ready prompt" {
		t.Fatalf("filtered bracketed-paste stream = %q, want visible text only", got)
	}
	if !filter.bracketedPaste {
		t.Fatal("split CSI ?2004h did not enable bracketed paste")
	}

	filter.Filter([]byte("\x1b[?1;2004l"))
	if filter.bracketedPaste {
		t.Fatal("private-mode list containing 2004 did not disable bracketed paste")
	}
}

func TestTerminalPreparePasteWrapsOnlyWhileBracketedPasteIsEnabled(t *testing.T) {
	guitest.Run(t, testTerminalPreparePasteWrapsOnlyWhileBracketedPasteIsEnabled)
}

func testTerminalPreparePasteWrapsOnlyWhileBracketedPasteIsEnabled(t *testing.T) {
	terminal := NewUITerminalView(nil)
	payload := []byte("printf 'first'\nprintf 'second'")
	if got := terminal.preparePaste(payload); !bytes.Equal(got, payload) {
		t.Fatalf("ordinary paste = %q, want %q", got, payload)
	}

	terminal.Feed([]byte("\x1b[?2004h"))
	want := append([]byte("\x1b[200~"), payload...)
	want = append(want, []byte("\x1b[201~")...)
	if got := terminal.preparePaste(payload); !bytes.Equal(got, want) {
		t.Fatalf("bracketed paste = %q, want %q", got, want)
	}

	terminal.Reset()
	if got := terminal.preparePaste(payload); !bytes.Equal(got, payload) {
		t.Fatalf("paste after reset = %q, want unwrapped payload", got)
	}
}

func TestEncodeKeyPreservesTerminalControlSemantics(t *testing.T) {
	tests := []struct {
		name    string
		event   KeyEvent
		want    []byte
		handled bool
	}{
		{name: "enter", event: KeyEvent{Key: fltk_bridge.ENTER_KEY}, want: []byte{'\r'}, handled: true},
		{name: "tab", event: KeyEvent{Key: fltk_bridge.TAB}, want: []byte{'\t'}, handled: true},
		{name: "shift tab", event: KeyEvent{Key: fltk_bridge.TAB, State: fltk_bridge.SHIFT}, want: []byte("\x1b[Z"), handled: true},
		{name: "ctrl c", event: KeyEvent{Key: 'c', State: fltk_bridge.CTRL}, want: []byte{0x03}, handled: true},
		{name: "ctrl d", event: KeyEvent{Key: 'd', State: fltk_bridge.CTRL}, want: []byte{0x04}, handled: true},
		{name: "ctrl z", event: KeyEvent{Key: 'z', State: fltk_bridge.CTRL}, want: []byte{0x1a}, handled: true},
		{name: "native copy", event: KeyEvent{Key: 'c', State: fltk_bridge.CTRL | fltk_bridge.SHIFT}, handled: false},
		{name: "native paste", event: KeyEvent{Key: 'v', State: fltk_bridge.CTRL | fltk_bridge.SHIFT}, handled: false},
		{name: "shift insert paste", event: KeyEvent{Key: fltk_bridge.INSERT, State: fltk_bridge.SHIFT}, handled: false},
		{name: "unicode commit", event: KeyEvent{Key: '中', Text: "中"}, want: []byte("中"), handled: true},
		{name: "alt unicode", event: KeyEvent{Key: 'ж', Text: "ж", State: fltk_bridge.ALT}, want: append([]byte{0x1b}, []byte("ж")...), handled: true},
		{name: "up", event: KeyEvent{Key: fltk_bridge.UP}, want: []byte("\x1b[A"), handled: true},
		{name: "delete", event: KeyEvent{Key: fltk_bridge.DELETE}, want: []byte("\x1b[3~"), handled: true},
		{name: "f12", event: KeyEvent{Key: fltk_bridge.F12}, want: []byte("\x1b[24~"), handled: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, handled := EncodeKey(test.event)
			if handled != test.handled || !bytes.Equal(got, test.want) {
				t.Fatalf("EncodeKey(%+v) = %v, %t; want %v, %t", test.event, got, handled, test.want, test.handled)
			}
		})
	}
}

func TestEncodeKeyRejectsNULTextAndUnknownKeys(t *testing.T) {
	for _, event := range []KeyEvent{{Key: 0}, {Key: 'x', Text: "a\x00b"}} {
		if got, handled := EncodeKey(event); handled || got != nil {
			t.Fatalf("EncodeKey(%+v) = %v, %t; want nil, false", event, got, handled)
		}
	}
}

func TestTerminalClipboardShortcutRouting(t *testing.T) {
	tests := []struct {
		name  string
		event KeyEvent
		want  terminalClipboardAction
	}{
		{name: "copy", event: KeyEvent{Key: 'c', State: fltk_bridge.CTRL | fltk_bridge.SHIFT}, want: terminalClipboardCopy},
		{name: "uppercase copy", event: KeyEvent{Key: 'C', State: fltk_bridge.CTRL | fltk_bridge.SHIFT}, want: terminalClipboardCopy},
		{name: "paste", event: KeyEvent{Key: 'v', State: fltk_bridge.CTRL | fltk_bridge.SHIFT}, want: terminalClipboardPaste},
		{name: "shift insert", event: KeyEvent{Key: fltk_bridge.INSERT, State: fltk_bridge.SHIFT}, want: terminalClipboardPaste},
		{name: "interrupt", event: KeyEvent{Key: 'c', State: fltk_bridge.CTRL}, want: terminalClipboardNone},
		{name: "quoted insert", event: KeyEvent{Key: fltk_bridge.INSERT, State: fltk_bridge.CTRL}, want: terminalClipboardNone},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := clipboardActionForKey(test.event); got != test.want {
				t.Fatalf("clipboardActionForKey(%+v) = %v, want %v", test.event, got, test.want)
			}
		})
	}
}

func TestTerminalScrollbackShortcutRouting(t *testing.T) {
	tests := []struct {
		name  string
		event KeyEvent
		want  terminalScrollAction
	}{
		{name: "page up", event: KeyEvent{Key: fltk_bridge.PAGE_UP, State: fltk_bridge.SHIFT}, want: terminalScrollPageUp},
		{name: "page down", event: KeyEvent{Key: fltk_bridge.PAGE_DOWN, State: fltk_bridge.SHIFT}, want: terminalScrollPageDown},
		{name: "history start", event: KeyEvent{Key: fltk_bridge.HOME, State: fltk_bridge.SHIFT}, want: terminalScrollTop},
		{name: "live bottom", event: KeyEvent{Key: fltk_bridge.END, State: fltk_bridge.SHIFT}, want: terminalScrollBottom},
		{name: "plain page up remains PTY input", event: KeyEvent{Key: fltk_bridge.PAGE_UP}, want: terminalScrollNone},
		{name: "ctrl shift page up remains available", event: KeyEvent{Key: fltk_bridge.PAGE_UP, State: fltk_bridge.CTRL | fltk_bridge.SHIFT}, want: terminalScrollNone},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := scrollActionForKey(test.event); got != test.want {
				t.Fatalf("scrollActionForKey(%+v) = %v, want %v", test.event, got, test.want)
			}
			_, handled := EncodeKey(test.event)
			if test.want != terminalScrollNone && handled {
				t.Fatalf("local scroll shortcut reached PTY encoding: %+v", test.event)
			}
			if test.want == terminalScrollNone && !handled {
				t.Fatalf("non-scroll shortcut was lost: %+v", test.event)
			}
		})
	}
}

func TestTerminalShortcutCommandsRunBeforePTYInput(t *testing.T) {
	guitest.Run(t, testTerminalShortcutCommandsRunBeforePTYInput)
}

func testTerminalShortcutCommandsRunBeforePTYInput(t *testing.T) {
	terminal := NewUITerminalView(nil)
	shortcut := fltk_bridge.CTRL + int('k')
	commands := 0
	input := make([]byte, 0)
	terminal.OnShortcut(shortcut, func() { commands++ })
	terminal.OnInput(func(data []byte) { input = append(input, data...) })

	if !terminal.dispatchShortcut(func(candidate int) bool { return candidate == shortcut }) {
		t.Fatal("registered terminal shortcut was not dispatched")
	}
	if commands != 1 || len(input) != 0 {
		t.Fatalf("terminal shortcut leaked to PTY input: commands=%d input=%q", commands, input)
	}
	if terminal.dispatchShortcut(func(int) bool { return false }) {
		t.Fatal("unmatched key must remain available to terminal input")
	}
}

func TestTerminalInputEnabledDefaultsOnAndSuppressesTransportInputWhenDisabled(t *testing.T) {
	guitest.Run(t, testTerminalInputEnabledDefaultsOnAndSuppressesTransportInputWhenDisabled)
}

func testTerminalInputEnabledDefaultsOnAndSuppressesTransportInputWhenDisabled(t *testing.T) {
	terminal := NewUITerminalView(nil)
	var input []byte
	terminal.OnInput(func(data []byte) { input = append(input, data...) })

	if !terminal.InputEnabled() {
		t.Fatal("new terminal input must be enabled")
	}
	if got := terminal.View().AutomationSnapshot().Properties["inputEnabled"]; got != "true" {
		t.Fatalf("default semantic input state = %q, want true", got)
	}
	terminal.SetInputEnabled(false)
	if terminal.InputEnabled() {
		t.Fatal("disabled terminal still reports input enabled")
	}
	if !terminal.deliverInput([]byte("blocked")) || len(input) != 0 {
		t.Fatalf("disabled terminal input was not consumed safely: %q", input)
	}
	if got := terminal.View().AutomationSnapshot().Properties["inputEnabled"]; got != "false" {
		t.Fatalf("disabled semantic input state = %q, want false", got)
	}

	terminal.SetInputEnabled(true)
	if !terminal.deliverInput([]byte("allowed")) || string(input) != "allowed" {
		t.Fatalf("re-enabled terminal input = %q, want allowed", input)
	}
}

func TestTerminalContextMenuOnlyConsumesRightMousePush(t *testing.T) {
	guitest.Run(t, testTerminalContextMenuOnlyConsumesRightMousePush)
}

func testTerminalContextMenuOnlyConsumesRightMousePush(t *testing.T) {
	terminal := NewUITerminalView(nil)
	invocations := 0
	var state ContextMenuState
	terminal.OnContextMenu(func(got ContextMenuState) {
		invocations++
		state = got
	})

	if terminal.dispatchContextMenu(fltk_bridge.LeftMouse) {
		t.Fatal("left mouse push must remain available to native terminal selection")
	}
	if !terminal.dispatchContextMenu(fltk_bridge.RightMouse) {
		t.Fatal("right mouse push did not open the terminal context menu")
	}
	if invocations != 1 || state.HasSelection {
		t.Fatalf("context menu state = invocations:%d selection:%t, want 1/false", invocations, state.HasSelection)
	}
}

func TestTerminalClipboardCommandsAreSafeWithoutSelection(t *testing.T) {
	guitest.Run(t, testTerminalClipboardCommandsAreSafeWithoutSelection)
}

func testTerminalClipboardCommandsAreSafeWithoutSelection(t *testing.T) {
	terminal := NewUITerminalView(nil)
	if terminal.HasSelection() {
		t.Fatal("new terminal unexpectedly has a selection")
	}
	if got := terminal.SelectedText(); got != "" {
		t.Fatalf("new terminal selected text = %q, want empty", got)
	}
	if terminal.CopySelection() {
		t.Fatal("copy without a selection must report no action")
	}
	if terminal.CopyAllText() {
		t.Fatal("copy-all without terminal text must report no action")
	}
}

func TestTerminalCopyAllTextCopiesCompleteRenderedOutput(t *testing.T) {
	guitest.Run(t, testTerminalCopyAllTextCopiesCompleteRenderedOutput)
}

func testTerminalCopyAllTextCopiesCompleteRenderedOutput(t *testing.T) {
	terminal := NewUITerminalView(nil)
	terminal.Append("first line\r\nsecond line")
	if !terminal.CopyAllText() {
		t.Fatal("copy-all with terminal text must report success")
	}
}

func TestSearchTextFindsEveryCaseInsensitiveUnicodeOccurrence(t *testing.T) {
	matches := SearchText("Alpha needle\n简体 NEEDLE needle\nlast", "NeEdLe")
	if len(matches) != 3 {
		t.Fatalf("match count = %d, want 3: %#v", len(matches), matches)
	}
	want := []TextMatch{
		{Line: 0, Column: 6, Length: 6},
		{Line: 1, Column: 3, Length: 6},
		{Line: 1, Column: 10, Length: 6},
	}
	for i := range want {
		if matches[i] != want[i] {
			t.Fatalf("match %d = %#v, want %#v", i, matches[i], want[i])
		}
	}
}

func TestSearchTextUsesCompleteUnicodeSimpleFolding(t *testing.T) {
	matches := SearchText("ΟΣ ος οσ", "οσ")
	want := []TextMatch{
		{Line: 0, Column: 0, Length: 2},
		{Line: 0, Column: 3, Length: 2},
		{Line: 0, Column: 6, Length: 2},
	}
	if len(matches) != len(want) {
		t.Fatalf("Greek sigma match count = %d, want %d: %#v", len(matches), len(want), matches)
	}
	for i := range want {
		if matches[i] != want[i] {
			t.Fatalf("Greek sigma match %d = %#v, want %#v", i, matches[i], want[i])
		}
	}
}

func TestSearchTextWithOptionsSupportsCaseSensitiveMatching(t *testing.T) {
	guitest.Run(t, testSearchTextWithOptionsSupportsCaseSensitiveMatching)
}

func testSearchTextWithOptionsSupportsCaseSensitiveMatching(t *testing.T) {
	matches := SearchTextWithOptions("Needle needle NEEDLE", "Needle", TextSearchOptions{CaseSensitive: true})
	want := []TextMatch{{Line: 0, Column: 0, Length: 6}}
	if len(matches) != len(want) || matches[0] != want[0] {
		t.Fatalf("case-sensitive matches = %#v, want %#v", matches, want)
	}

	terminal := NewUITerminalView(nil)
	terminal.Append("Needle needle NEEDLE")
	if got := terminal.SearchTextWithOptions("needle", TextSearchOptions{CaseSensitive: true}); len(got) != 1 || got[0].Column != 7 {
		t.Fatalf("terminal case-sensitive matches = %#v, want one match at column 7", got)
	}
}

func TestSearchTextWithOptionsSupportsWholeWordMatching(t *testing.T) {
	matches := SearchTextWithOptions(
		"cat scatter cat_1 cat-cat 猫 猫咪 猫",
		"cat",
		TextSearchOptions{WholeWord: true},
	)
	want := []TextMatch{
		{Line: 0, Column: 0, Length: 3},
		{Line: 0, Column: 18, Length: 3},
		{Line: 0, Column: 22, Length: 3},
	}
	if len(matches) != len(want) {
		t.Fatalf("whole-word match count = %d, want %d: %#v", len(matches), len(want), matches)
	}
	for i := range want {
		if matches[i] != want[i] {
			t.Fatalf("whole-word match %d = %#v, want %#v", i, matches[i], want[i])
		}
	}

	cjk := SearchTextWithOptions("猫 猫咪 猫", "猫", TextSearchOptions{WholeWord: true})
	if len(cjk) != 2 || cjk[0].Column != 0 || cjk[1].Column != 5 {
		t.Fatalf("Unicode whole-word matches = %#v, want columns 0 and 5", cjk)
	}
}

func TestSearchTextWithOptionsSupportsRegularExpressions(t *testing.T) {
	matches := SearchTextWithOptions(
		"error-42 ERROR-7 error-x\n编号-１２",
		`error-\d+`,
		TextSearchOptions{RegularExpression: true},
	)
	want := []TextMatch{
		{Line: 0, Column: 0, Length: 8},
		{Line: 0, Column: 9, Length: 7},
	}
	if len(matches) != len(want) {
		t.Fatalf("regular-expression match count = %d, want %d: %#v", len(matches), len(want), matches)
	}
	for i := range want {
		if matches[i] != want[i] {
			t.Fatalf("regular-expression match %d = %#v, want %#v", i, matches[i], want[i])
		}
	}

	exact := SearchTextWithOptions("Error-42 error-42", `error-\d+`, TextSearchOptions{
		CaseSensitive:     true,
		RegularExpression: true,
	})
	if len(exact) != 1 || exact[0].Column != 9 {
		t.Fatalf("case-sensitive regular-expression matches = %#v, want column 9", exact)
	}

	whole := SearchTextWithOptions("cat42 scatter42 cat-42", `cat\d+`, TextSearchOptions{
		WholeWord:         true,
		RegularExpression: true,
	})
	if len(whole) != 1 || whole[0].Column != 0 {
		t.Fatalf("whole-word regular-expression matches = %#v, want only cat42", whole)
	}

	unicodeMatch := SearchTextWithOptions("前缀 编号-１２ 后缀", `编号-\p{N}+`, TextSearchOptions{RegularExpression: true})
	if len(unicodeMatch) != 1 || unicodeMatch[0] != (TextMatch{Line: 0, Column: 3, Length: 5}) {
		t.Fatalf("Unicode regular-expression coordinates = %#v, want rune column 3 length 5", unicodeMatch)
	}
}

func TestValidateTextSearchQueryRejectsInvalidRegularExpression(t *testing.T) {
	if err := ValidateTextSearchQuery("[", TextSearchOptions{RegularExpression: true}); err == nil {
		t.Fatal("invalid regular expression was accepted")
	}
	if err := ValidateTextSearchQuery("[", TextSearchOptions{}); err != nil {
		t.Fatalf("literal query must not be parsed as a regular expression: %v", err)
	}
}

func TestSearchTextTreatsQueryLiterallyAndRejectsBlankInput(t *testing.T) {
	if got := SearchText("a.b a-b", "."); len(got) != 1 || got[0].Column != 1 {
		t.Fatalf("literal dot matches = %#v, want one match at column 1", got)
	}
	if got := SearchText("text", "  "); got != nil {
		t.Fatalf("blank query matches = %#v, want nil", got)
	}
}

func TestTerminalSearchTextIncludesRetainedOutput(t *testing.T) {
	guitest.Run(t, testTerminalSearchTextIncludesRetainedOutput)
}

func testTerminalSearchTextIncludesRetainedOutput(t *testing.T) {
	terminal := NewUITerminalView(nil)
	terminal.Append("older NEEDLE\r\nnewer needle")
	if got := terminal.SearchText("needle"); len(got) != 2 {
		t.Fatalf("terminal match count = %d, want 2: %#v", len(got), got)
	}
}

func TestTerminalTextObserversTrackMutationsAndCanUnsubscribe(t *testing.T) {
	guitest.Run(t, testTerminalTextObserversTrackMutationsAndCanUnsubscribe)
}

func testTerminalTextObserversTrackMutationsAndCanUnsubscribe(t *testing.T) {
	terminal := NewUITerminalView(nil)
	firstCalls := 0
	secondCalls := 0
	stopFirst := terminal.ObserveTextChanged(func() { firstCalls++ })
	terminal.ObserveTextChanged(func() { secondCalls++ })

	terminal.Append("first")
	stopFirst()
	stopFirst() // unsubscription is intentionally idempotent
	terminal.Append(" second")
	terminal.Clear()
	terminal.ClearHistory()
	terminal.Reset()

	if firstCalls != 1 {
		t.Fatalf("unsubscribed observer calls = %d, want 1", firstCalls)
	}
	if secondCalls != 5 {
		t.Fatalf("active observer calls = %d, want 5", secondCalls)
	}
}

func TestTerminalTextObserversIgnoreFilteredMetadataOnlyChunks(t *testing.T) {
	guitest.Run(t, testTerminalTextObserversIgnoreFilteredMetadataOnlyChunks)
}

func testTerminalTextObserversIgnoreFilteredMetadataOnlyChunks(t *testing.T) {
	terminal := NewUITerminalView(nil)
	calls := 0
	terminal.ObserveTextChanged(func() { calls++ })
	terminal.Feed([]byte("\x1b]0;metadata only\x07"))
	if calls != 0 {
		t.Fatalf("metadata-only feed emitted %d text changes, want 0", calls)
	}
}

func TestTerminalRevealTextMatchCentersHistoryRow(t *testing.T) {
	guitest.Run(t, testTerminalRevealTextMatchCentersHistoryRow)
}

func testTerminalRevealTextMatchCentersHistoryRow(t *testing.T) {
	terminal := NewUITerminalView(nil)
	terminal.SetHistoryRows(200)
	for i := 0; i < 80; i++ {
		terminal.Append("line\r\n")
	}
	matches := SearchText(terminal.Text(), "line")
	if len(matches) < 40 {
		t.Fatalf("match count = %d, want retained history", len(matches))
	}
	terminal.RevealTextMatch(matches[0])
	if terminal.ScrollOffset() == 0 {
		t.Fatal("revealing an old match did not move away from live output")
	}
	terminal.RevealTextMatch(matches[len(matches)-1])
	if terminal.ScrollOffset() != 0 {
		t.Fatalf("revealing newest match left scroll offset %d, want live bottom", terminal.ScrollOffset())
	}
}
