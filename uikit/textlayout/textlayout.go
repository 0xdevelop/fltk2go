package textlayout

import (
	"fmt"
	"strings"
	"sync"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
)

// SegmentType identifies the type of a text segment.
type SegmentType int

const (
	WordSegment SegmentType = iota
	SpaceSegment
	BreakSegment
)

// Segment holds cached measurement data for a piece of text.
type Segment struct {
	Text  string
	Width int
	Type  SegmentType
}

// PreparedText is text split into measured segments. Reuse it to lay out the same
// text at different widths.
type PreparedText struct {
	Segments []Segment
	Font     fltk_bridge.Font
	FontSize int
}

// LayoutLine represents a single computed line of text within a bounding box.
type LayoutLine struct {
	Text  string
	Width int
	Start int
	End   int // Exclusive
}

type LayoutResult struct {
	Height    int
	LineCount int
	Lines     []LayoutLine
}

var (
	measureCache = sync.Map{}
)

func getMeasure(text string, font fltk_bridge.Font, fontSize int) int {
	key := fmt.Sprintf("%d_%d_%s", font, fontSize, text)
	if val, ok := measureCache.Load(key); ok {
		return val.(int)
	}

	// Prepare has set the font.
	w, _ := fltk_bridge.MeasureText(text, false)
	measureCache.Store(key, w)
	return w
}

// Prepare splits text at spaces and newlines and measures the parts. Measuring is
// slow, so call it once per text and font. Call it on the UI thread.
func Prepare(text string, font fltk_bridge.Font, fontSize int) *PreparedText {
	fltk_bridge.SetDrawFont(font, fontSize)

	segments := []Segment{}
	var curWord strings.Builder

	for _, r := range text {
		if r == ' ' {
			if curWord.Len() > 0 {
				str := curWord.String()
				w := getMeasure(str, font, fontSize)
				segments = append(segments, Segment{Text: str, Width: w, Type: WordSegment})
				curWord.Reset()
			}
			w := getMeasure(" ", font, fontSize)
			segments = append(segments, Segment{Text: " ", Width: w, Type: SpaceSegment})
		} else if r == '\n' {
			if curWord.Len() > 0 {
				str := curWord.String()
				w := getMeasure(str, font, fontSize)
				segments = append(segments, Segment{Text: str, Width: w, Type: WordSegment})
				curWord.Reset()
			}
			segments = append(segments, Segment{Text: "\n", Width: 0, Type: BreakSegment})
		} else {
			curWord.WriteRune(r)
		}
	}
	if curWord.Len() > 0 {
		str := curWord.String()
		w := getMeasure(str, font, fontSize)
		segments = append(segments, Segment{Text: str, Width: w, Type: WordSegment})
	}

	return &PreparedText{
		Segments: segments,
		Font:     font,
		FontSize: fontSize,
	}
}

// Layout breaks prepared text into lines of at most maxWidth pixels.
func Layout(prepared *PreparedText, maxWidth int, lineHeight int) *LayoutResult {
	lines := []LayoutLine{}

	var currentLine strings.Builder
	currentWidth := 0
	startIdx := 0

	for i, seg := range prepared.Segments {
		if seg.Type == BreakSegment {
			lines = append(lines, LayoutLine{
				Text:  currentLine.String(),
				Width: currentWidth,
				Start: startIdx,
				End:   i + 1,
			})
			currentLine.Reset()
			currentWidth = 0
			startIdx = i + 1
			continue
		}

		if currentWidth+seg.Width > maxWidth && currentWidth > 0 {
			lines = append(lines, LayoutLine{
				Text:  currentLine.String(),
				Width: currentWidth,
				Start: startIdx,
				End:   i,
			})
			currentLine.Reset()
			currentWidth = 0
			startIdx = i

			if seg.Type == SpaceSegment {
				startIdx = i + 1
				continue
			}
		}

		currentLine.WriteString(seg.Text)
		currentWidth += seg.Width
	}

	if currentLine.Len() > 0 || startIdx < len(prepared.Segments) {
		lines = append(lines, LayoutLine{
			Text:  currentLine.String(),
			Width: currentWidth,
			Start: startIdx,
			End:   len(prepared.Segments),
		})
	}

	return &LayoutResult{
		Height:    len(lines) * lineHeight,
		LineCount: len(lines),
		Lines:     lines,
	}
}
