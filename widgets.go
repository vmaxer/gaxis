package gaxis

// TextInput is a single-line text input widget with horizontal scrolling.
type TextInput struct {
	text       []rune
	cursor     int
	drawOffset int // first visible grapheme index
	style      Style
}

// NewTextInput creates a new empty text input.
func NewTextInput() *TextInput {
	return &TextInput{}
}

// SetStyle sets the rendering style.
func (ti *TextInput) SetStyle(s Style) {
	ti.style = s
}

// Text returns the current input text.
func (ti *TextInput) Text() string {
	return string(ti.text)
}

// SetText replaces the input text and moves cursor to end.
func (ti *TextInput) SetText(s string) {
	ti.text = []rune(s)
	ti.cursor = len(ti.text)
	ti.drawOffset = 0
}

// HandleEvent processes a key event. Returns true if the event was consumed.
func (ti *TextInput) HandleEvent(ev Event) bool {
	key, ok := ev.(EventKey)
	if !ok || key.Release {
		return false
	}
	k := key.Key

	switch {
	case k.Matches(KeyBackspace, 0):
		if ti.cursor > 0 {
			ti.text = append(ti.text[:ti.cursor-1], ti.text[ti.cursor:]...)
			ti.cursor--
		}
		return true
	case k.Matches(KeyDelete, 0):
		if ti.cursor < len(ti.text) {
			ti.text = append(ti.text[:ti.cursor], ti.text[ti.cursor+1:]...)
		}
		return true
	case k.Matches(KeyLeft, 0):
		if ti.cursor > 0 {
			ti.cursor--
		}
		return true
	case k.Matches(KeyRight, 0):
		if ti.cursor < len(ti.text) {
			ti.cursor++
		}
		return true
	case k.Matches(KeyHome, 0), k.Matches('a', ModCtrl):
		ti.cursor = 0
		return true
	case k.Matches(KeyEnd, 0), k.Matches('e', ModCtrl):
		ti.cursor = len(ti.text)
		return true
	case k.Matches('k', ModCtrl): // kill to end
		ti.text = ti.text[:ti.cursor]
		return true
	case k.Matches('u', ModCtrl): // kill to beginning
		ti.text = ti.text[ti.cursor:]
		ti.cursor = 0
		return true
	default:
		// Insert text if the key produced printable text
		if k.Text != "" && k.Mod&(ModCtrl|ModAlt|ModSuper) == 0 {
			runes := []rune(k.Text)
			newText := make([]rune, 0, len(ti.text)+len(runes))
			newText = append(newText, ti.text[:ti.cursor]...)
			newText = append(newText, runes...)
			newText = append(newText, ti.text[ti.cursor:]...)
			ti.text = newText
			ti.cursor += len(runes)
			return true
		}
	}
	return false
}

// Draw renders the text input in the given window with horizontal scrolling.
func (ti *TextInput) Draw(w Window) {
	w.Clear()
	width := w.Width()
	if width <= 0 {
		return
	}
	method := w.scr.widthMethod

	// Ensure cursor is visible by adjusting drawOffset
	if ti.cursor < ti.drawOffset {
		ti.drawOffset = ti.cursor
	}
	for {
		cursorCol := ti.widthBetween(ti.drawOffset, ti.cursor, method)
		if cursorCol < width {
			break
		}
		ti.drawOffset++
	}

	// Draw visible text starting from drawOffset
	col := 0
	showLeftEllipsis := ti.drawOffset > 0
	showRightEllipsis := false

	for i := ti.drawOffset; i < len(ti.text); i++ {
		rw := charWidth(ti.text[i], method)
		if rw <= 0 {
			rw = 1
		}
		if col+rw > width {
			showRightEllipsis = true
			break
		}
		w.SetCell(col, 0, Cell{
			Grapheme: string(ti.text[i]),
			Width:    rw,
			Style:    ti.style,
		})
		col += rw
	}

	// Draw ellipsis indicators
	ellipsis := Cell{Grapheme: "…", Width: 1, Style: ti.style}
	if showLeftEllipsis {
		w.SetCell(0, 0, ellipsis)
	}
	if showRightEllipsis && width > 0 {
		w.SetCell(width-1, 0, ellipsis)
	}

	// Position cursor
	cursorCol := ti.widthBetween(ti.drawOffset, ti.cursor, method)
	w.ShowCursor(cursorCol, 0)
}

// widthBetween returns the display width of text[from:to].
func (ti *TextInput) widthBetween(from, to int, method WidthMethod) int {
	w := 0
	for i := from; i < to && i < len(ti.text); i++ {
		cw := charWidth(ti.text[i], method)
		if cw <= 0 {
			cw = 1
		}
		w += cw
	}
	return w
}

// ScrollView is a scrollable viewport widget.
type ScrollView struct {
	OffsetY       int
	OffsetX       int
	ContentHeight int
	ContentWidth  int
}

// Draw renders the scroll view. The draw function receives a virtual window
// which may be larger than the visible area.
func (sv *ScrollView) Draw(w Window, drawContent func(Window)) {
	// Create a virtual screen for content
	contentW := sv.ContentWidth
	if contentW <= 0 {
		contentW = w.Width()
	}
	contentH := sv.ContentHeight
	if contentH <= 0 {
		contentH = w.Height()
	}

	vscr := newScreen(Size{Cols: contentW, Rows: contentH})
	vwin := Window{width: contentW, height: contentH, scr: vscr}
	drawContent(vwin)

	// Blit visible portion
	for row := 0; row < w.Height(); row++ {
		srcRow := row + sv.OffsetY
		if srcRow < 0 || srcRow >= contentH {
			continue
		}
		for col := 0; col < w.Width(); col++ {
			srcCol := col + sv.OffsetX
			if srcCol < 0 || srcCol >= contentW {
				continue
			}
			c := vscr.readCell(srcCol, srcRow)
			if c != nil {
				w.SetCell(col, row, *c)
			}
		}
	}
}

// Scrollbar draws a vertical scroll indicator.
type Scrollbar struct {
	Total   int // total number of items/rows
	Visible int // number visible
	Offset  int // current scroll offset
	Style   Style
}

// Draw renders the scrollbar in the given window (typically 1 column wide).
func (sb *Scrollbar) Draw(w Window) {
	h := w.Height()
	if h <= 0 || sb.Total <= 0 {
		return
	}
	// Calculate thumb position and size
	thumbH := max(h*sb.Visible/sb.Total, 1)
	thumbPos := 0
	if sb.Total > sb.Visible {
		thumbPos = h * sb.Offset / (sb.Total - sb.Visible)
	}
	if thumbPos+thumbH > h {
		thumbPos = h - thumbH
	}

	for row := range h {
		ch := "│"
		if row >= thumbPos && row < thumbPos+thumbH {
			ch = "┃"
		}
		w.SetCell(0, row, Cell{Grapheme: ch, Width: 1, Style: sb.Style})
	}
}

// Table renders tabular data.
type Table struct {
	Headers     []string
	Rows        [][]string
	Style       Style
	HeaderStyle Style
	Selected    int // -1 for no selection
}

// Draw renders the table in the given window.
func (tbl *Table) Draw(w Window) {
	if len(tbl.Headers) == 0 && len(tbl.Rows) == 0 {
		return
	}

	cols := len(tbl.Headers)
	if cols == 0 && len(tbl.Rows) > 0 {
		cols = len(tbl.Rows[0])
	}
	colWidth := max(w.Width()/cols, 1)

	row := 0
	// Draw headers
	if len(tbl.Headers) > 0 {
		for i, hdr := range tbl.Headers {
			x := i * colWidth
			for j, r := range hdr {
				if x+j >= w.Width() {
					break
				}
				w.SetCell(x+j, row, Cell{
					Grapheme: string(r),
					Width:    1,
					Style:    tbl.HeaderStyle,
				})
			}
		}
		row++
	}

	// Draw rows
	for ri, dataRow := range tbl.Rows {
		if row >= w.Height() {
			break
		}
		style := tbl.Style
		if ri == tbl.Selected {
			style.Reverse = true
		}
		for ci, cell := range dataRow {
			if ci >= cols {
				break
			}
			x := ci * colWidth
			for j, r := range cell {
				if x+j >= w.Width() {
					break
				}
				w.SetCell(x+j, row, Cell{
					Grapheme: string(r),
					Width:    1,
					Style:    style,
				})
			}
		}
		row++
	}
}
