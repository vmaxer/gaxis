package gaxis

// Window is a rectangular view into the terminal screen.
// Windows are value types; pass and copy freely.
type Window struct {
	xOff       int
	yOff       int
	parentXOff int
	parentYOff int
	width      int
	height     int
	scr        *screen
}

// Width returns the window width in columns.
func (w Window) Width() int { return w.width }

// Height returns the window height in rows.
func (w Window) Height() int { return w.height }

// ChildOpts configures a child window.
type ChildOpts struct {
	X, Y          int
	Width, Height int // 0 = fill remaining
	Border        Border
}

// Child creates a sub-window. Borders are drawn and the returned window
// is the interior (inside any border).
func (w Window) Child(opts ChildOpts) Window {
	maxW := w.width - opts.X
	maxH := w.height - opts.Y
	if maxW < 0 {
		maxW = 0
	}
	if maxH < 0 {
		maxH = 0
	}
	cw := opts.Width
	if cw <= 0 {
		cw = maxW
	}
	if cw > maxW {
		cw = maxW
	}
	ch := opts.Height
	if ch <= 0 {
		ch = maxH
	}
	if ch > maxH {
		ch = maxH
	}

	child := Window{
		xOff:       w.xOff + opts.X,
		yOff:       w.yOff + opts.Y,
		parentXOff: min(w.parentXOff+opts.X, 0),
		parentYOff: min(w.parentYOff+opts.Y, 0),
		width:      cw,
		height:     ch,
		scr:        w.scr,
	}

	if opts.Border.Where == 0 {
		return child
	}

	// Draw borders
	child.drawBorder(opts.Border)

	// Return interior
	loc := opts.Border.locations()
	xInset, yInset := 0, 0
	wDelta, hDelta := 0, 0
	if loc.left {
		xInset = 1
	}
	if loc.top {
		yInset = 1
	}
	if loc.right {
		wDelta = 1
	}
	if loc.bottom {
		hDelta = 1
	}
	return Window{
		xOff:       child.xOff + xInset,
		yOff:       child.yOff + yInset,
		parentXOff: min(child.parentXOff+xInset, 0),
		parentYOff: min(child.parentYOff+yInset, 0),
		width:      child.width - xInset - wDelta,
		height:     child.height - yInset - hDelta,
		scr:        child.scr,
	}
}

// SetCell writes a cell at (x, y) relative to the window.
func (w Window) SetCell(x, y int, cell Cell) {
	if x < 0 || y < 0 || x >= w.width || y >= w.height {
		return
	}
	ax := x + w.xOff
	ay := y + w.yOff
	if ax < 0 || ay < 0 {
		return
	}
	if w.parentXOff+x < 0 || w.parentYOff+y < 0 {
		return
	}
	w.scr.writeCell(ax, ay, cell)
	// Mark continuation cells for wide characters, clipped to window bounds
	if cell.Width > 1 {
		for i := 1; i < cell.Width; i++ {
			if x+i >= w.width {
				break
			}
			cx := ax + i
			if cx < w.scr.width {
				w.scr.writeCell(cx, ay, Cell{})
			}
		}
	}
}

// GetCell reads the cell at (x, y). Returns zero Cell and false if out of bounds.
func (w Window) GetCell(x, y int) (Cell, bool) {
	if x < 0 || y < 0 || x >= w.width || y >= w.height {
		return Cell{}, false
	}
	ax := x + w.xOff
	ay := y + w.yOff
	if ax < 0 || ay < 0 {
		return Cell{}, false
	}
	c := w.scr.readCell(ax, ay)
	if c == nil {
		return Cell{}, false
	}
	return *c, true
}

// Clear fills the window with blank cells.
func (w Window) Clear() {
	w.Fill(Cell{Grapheme: " ", Width: 1})
}

// Fill writes cell to every position in the window.
func (w Window) Fill(cell Cell) {
	for row := 0; row < w.height; row++ {
		for col := 0; col < w.width; col++ {
			w.SetCell(col, row, cell)
		}
	}
}

// ShowCursor places the visible cursor at (x, y) in the window.
func (w Window) ShowCursor(x, y int) {
	if x < 0 || y < 0 || x >= w.width || y >= w.height {
		return
	}
	w.scr.cursorVis = true
	w.scr.cursor.col = x + w.xOff
	w.scr.cursor.row = y + w.yOff
}

// HideCursor hides the terminal cursor.
func (w Window) HideCursor() {
	w.scr.cursorVis = false
}

// SetCursorShape sets the cursor shape.
func (w Window) SetCursorShape(shape CursorShape) {
	w.scr.cursorShape = shape
}

// StringWidth returns the display width of s according to the terminal's width method.
func (w Window) StringWidth(s string) int {
	return StringWidth(s, w.scr.widthMethod)
}

// ContainsMouse reports whether the mouse event is within this window.
// If yes, it returns the mouse with coordinates adjusted to window-local.
func (w Window) ContainsMouse(m Mouse) (Mouse, bool) {
	if m.Col >= w.xOff && m.Col < w.xOff+w.width &&
		m.Row >= w.yOff && m.Row < w.yOff+w.height {
		local := m
		local.Col -= w.xOff
		local.Row -= w.yOff
		return local, true
	}
	return m, false
}

// Scroll shifts window contents up by n rows, clearing the bottom.
func (w Window) Scroll(n int) {
	if n <= 0 || n > w.height {
		return
	}
	for row := 0; row < w.height-n; row++ {
		for col := 0; col < w.width; col++ {
			srcRow := row + n
			c, ok := w.GetCell(col, srcRow)
			if ok {
				w.SetCell(col, row, c)
			}
		}
	}
	// Clear bottom n rows
	blank := Cell{Grapheme: " ", Width: 1}
	for row := w.height - n; row < w.height; row++ {
		for col := 0; col < w.width; col++ {
			w.SetCell(col, row, blank)
		}
	}
}

// WrapMode controls how text wraps in Print.
// WrapMode controls line wrapping behavior.
type WrapMode int

// Wrap modes for text rendering.
const (
	WrapGrapheme WrapMode = iota
	WrapWord
	NoWrap
)

// PrintOpt configures a Print call.
type PrintOpt func(*printConfig)

type printConfig struct {
	row    int
	col    int
	wrap   WrapMode
	commit bool
}

// AtRow sets the starting row for printing.
func AtRow(row int) PrintOpt { return func(c *printConfig) { c.row = row } }

// AtCol sets the starting column for printing.
func AtCol(col int) PrintOpt { return func(c *printConfig) { c.col = col } }

// Wrap sets the wrap mode.
func Wrap(mode WrapMode) PrintOpt { return func(c *printConfig) { c.wrap = mode } }

// DryRun measures without drawing.
func DryRun() PrintOpt { return func(c *printConfig) { c.commit = false } }

// PrintResult describes the outcome of a Print call.
type PrintResult struct {
	Col      int
	Row      int
	Overflow bool
}

// Print renders segments into the window.
func (w Window) Print(segments []Segment, opts ...PrintOpt) PrintResult {
	cfg := printConfig{commit: true, wrap: WrapGrapheme}
	for _, o := range opts {
		o(&cfg)
	}
	row, col := cfg.row, cfg.col

	switch cfg.wrap {
	case NoWrap:
		for _, seg := range segments {
			for _, r := range seg.Text {
				if col >= w.width {
					return PrintResult{Col: col, Row: row, Overflow: true}
				}
				if r == '\n' {
					return PrintResult{Col: col, Row: row, Overflow: true}
				}
				rw := charWidth(r, w.scr.widthMethod)
				if rw == 0 {
					continue
				}
				if cfg.commit {
					w.SetCell(col, row, Cell{
						Grapheme: string(r),
						Width:    rw,
						Style:    seg.Style,
						Link:     seg.Link,
					})
				}
				col += rw
			}
		}
		return PrintResult{Col: col, Row: row, Overflow: false}

	case WrapGrapheme:
		overflow := false
		for _, seg := range segments {
			for _, r := range seg.Text {
				if col >= w.width {
					row++
					col = 0
				}
				if row >= w.height {
					overflow = true
					break
				}
				if r == '\n' {
					row++
					col = 0
					continue
				}
				rw := charWidth(r, w.scr.widthMethod)
				if rw == 0 {
					continue
				}
				if cfg.commit {
					w.SetCell(col, row, Cell{
						Grapheme: string(r),
						Width:    rw,
						Style:    seg.Style,
						Link:     seg.Link,
					})
				}
				col += rw
			}
			if overflow {
				break
			}
		}
		if col >= w.width {
			row++
			col = 0
		}
		return PrintResult{Col: col, Row: row, Overflow: overflow}

	default: // WrapWord
		overflow := false
		for _, seg := range segments {
			i := 0
			text := seg.Text
			for i < len(text) {
				if row >= w.height {
					overflow = true
					break
				}
				if text[i] == '\n' {
					row++
					col = 0
					i++
					continue
				}
				if text[i] == ' ' || text[i] == '\t' {
					if col < w.width {
						if cfg.commit {
							w.SetCell(col, row, Cell{
								Grapheme: " ",
								Width:    1,
								Style:    seg.Style,
								Link:     seg.Link,
							})
						}
						col++
					} else {
						row++
						col = 0
					}
					i++
					continue
				}
				// Find word end
				end := i
				for end < len(text) && text[end] != ' ' && text[end] != '\t' && text[end] != '\n' {
					end++
				}
				word := text[i:end]
				wordW := StringWidth(word, w.scr.widthMethod)
				if wordW+col > w.width && wordW < w.width {
					row++
					col = 0
				}
				for _, r := range word {
					if row >= w.height {
						overflow = true
						break
					}
					if col >= w.width {
						row++
						col = 0
					}
					rw := charWidth(r, w.scr.widthMethod)
					if rw == 0 {
						continue
					}
					if cfg.commit {
						w.SetCell(col, row, Cell{
							Grapheme: string(r),
							Width:    rw,
							Style:    seg.Style,
							Link:     seg.Link,
						})
					}
					col += rw
				}
				i = end
			}
			if overflow {
				break
			}
		}
		return PrintResult{Col: col, Row: row, Overflow: overflow}
	}
}

// Printf is a convenience for printing a formatted string with a style.
func (w Window) Printf(style Style, format string, args ...any) PrintResult {
	text := sprintf(format, args...)
	return w.Print([]Segment{{Text: text, Style: style}})
}

func charWidth(r rune, method WidthMethod) int {
	if r < 32 {
		return 0
	}
	switch method {
	case WidthUnicode:
		return StringWidth(string(r), WidthUnicode)
	default:
		return runeWidth(r)
	}
}

// Border configuration.
type Border struct {
	Style  Style
	Where  BorderSide
	Glyphs BorderGlyphSet
}

// BorderSide is a bitmask selecting which sides get a border.
type BorderSide uint8

// Border side bitmasks.
const (
	BorderTop BorderSide = 1 << iota
	BorderRight
	BorderBottom
	BorderLeft
	BorderAll = BorderTop | BorderRight | BorderBottom | BorderLeft
)

// BorderGlyphSet selects the border glyph set.
type BorderGlyphSet struct {
	kind   int // 0=rounded, 1=square, 2=custom
	custom [6]string
}

var (
	// RoundedBorder uses rounded corner glyphs (╭╮╯╰).
	RoundedBorder = BorderGlyphSet{kind: 0}
	// SquareBorder uses square corner glyphs (┌┐┘└).
	SquareBorder = BorderGlyphSet{kind: 1}
)

// CustomBorder creates a border with custom glyphs.
// Order: [topLeft, horizontal, topRight, vertical, bottomRight, bottomLeft]
func CustomBorder(glyphs [6]string) BorderGlyphSet {
	return BorderGlyphSet{kind: 2, custom: glyphs}
}

var (
	roundedGlyphs = [6]string{"╭", "─", "╮", "│", "╯", "╰"}
	squareGlyphs  = [6]string{"┌", "─", "┐", "│", "┘", "└"}
)

type borderLocs struct {
	top, right, bottom, left bool
}

func (b Border) locations() borderLocs {
	return borderLocs{
		top:    b.Where&BorderTop != 0,
		right:  b.Where&BorderRight != 0,
		bottom: b.Where&BorderBottom != 0,
		left:   b.Where&BorderLeft != 0,
	}
}

func (w Window) drawBorder(b Border) {
	glyphs := roundedGlyphs
	switch b.Glyphs.kind {
	case 1:
		glyphs = squareGlyphs
	case 2:
		glyphs = b.Glyphs.custom
	}

	loc := b.locations()
	h := w.height
	ww := w.width

	if loc.top {
		for i := range ww {
			w.SetCell(i, 0, Cell{Grapheme: glyphs[1], Width: 1, Style: b.Style})
		}
	}
	if loc.bottom {
		for i := range ww {
			w.SetCell(i, h-1, Cell{Grapheme: glyphs[1], Width: 1, Style: b.Style})
		}
	}
	if loc.left {
		for i := range h {
			w.SetCell(0, i, Cell{Grapheme: glyphs[3], Width: 1, Style: b.Style})
		}
	}
	if loc.right {
		for i := range h {
			w.SetCell(ww-1, i, Cell{Grapheme: glyphs[3], Width: 1, Style: b.Style})
		}
	}
	if loc.top && loc.left {
		w.SetCell(0, 0, Cell{Grapheme: glyphs[0], Width: 1, Style: b.Style})
	}
	if loc.top && loc.right {
		w.SetCell(ww-1, 0, Cell{Grapheme: glyphs[2], Width: 1, Style: b.Style})
	}
	if loc.bottom && loc.left {
		w.SetCell(0, h-1, Cell{Grapheme: glyphs[5], Width: 1, Style: b.Style})
	}
	if loc.bottom && loc.right {
		w.SetCell(ww-1, h-1, Cell{Grapheme: glyphs[4], Width: 1, Style: b.Style})
	}
}
