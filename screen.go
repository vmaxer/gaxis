package gaxis

// screen is the internal cell buffer.
type screen struct {
	width       int
	height      int
	widthPix    int
	heightPix   int
	buf         []Cell
	cursor      cursor
	cursorVis   bool
	widthMethod WidthMethod
	mouseShape  MouseShape
	cursorShape CursorShape
}

type cursor struct {
	row int
	col int
}

func newScreen(size Size) *screen {
	w, h := size.Cols, size.Rows
	buf := make([]Cell, w*h)
	for i := range buf {
		buf[i] = Cell{Grapheme: " ", Width: 1}
	}
	return &screen{
		width:     w,
		height:    h,
		widthPix:  size.XPixel,
		heightPix: size.YPixel,
		buf:       buf,
	}
}

func (s *screen) writeCell(col, row int, cell Cell) {
	if col < 0 || row < 0 || col >= s.width || row >= s.height {
		return
	}
	s.buf[row*s.width+col] = cell
}

func (s *screen) readCell(col, row int) *Cell {
	if col < 0 || row < 0 || col >= s.width || row >= s.height {
		return nil
	}
	return &s.buf[row*s.width+col]
}

func (s *screen) clear() {
	for i := range s.buf {
		s.buf[i] = Cell{Grapheme: " ", Width: 1}
	}
}

func (s *screen) resize(size Size) {
	w, h := size.Cols, size.Rows
	s.width = w
	s.height = h
	s.widthPix = size.XPixel
	s.heightPix = size.YPixel
	s.buf = make([]Cell, w*h)
	for i := range s.buf {
		s.buf[i] = Cell{Grapheme: " ", Width: 1}
	}
}
