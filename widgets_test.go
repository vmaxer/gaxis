package gaxis

import "testing"

func TestTextInputBasic(t *testing.T) {
	ti := NewTextInput()
	ti.SetText("hello")
	if ti.Text() != "hello" {
		t.Fatalf("expected 'hello', got %q", ti.Text())
	}
	if ti.cursor != 5 {
		t.Fatalf("cursor should be at end")
	}
}

func TestTextInputType(t *testing.T) {
	ti := NewTextInput()
	ti.HandleEvent(EventKey{Key: Key{Code: 'h', Text: "h"}})
	ti.HandleEvent(EventKey{Key: Key{Code: 'i', Text: "i"}})
	if ti.Text() != "hi" {
		t.Fatalf("expected 'hi', got %q", ti.Text())
	}
}

func TestTextInputBackspace(t *testing.T) {
	ti := NewTextInput()
	ti.SetText("abc")
	ti.HandleEvent(EventKey{Key: Key{Code: KeyBackspace}})
	if ti.Text() != "ab" {
		t.Fatalf("expected 'ab', got %q", ti.Text())
	}
}

func TestTextInputNavigation(t *testing.T) {
	ti := NewTextInput()
	ti.SetText("abc")
	// Move left
	ti.HandleEvent(EventKey{Key: Key{Code: KeyLeft}})
	ti.HandleEvent(EventKey{Key: Key{Code: KeyLeft}})
	// Insert 'X'
	ti.HandleEvent(EventKey{Key: Key{Code: 'X', Text: "X"}})
	if ti.Text() != "aXbc" {
		t.Fatalf("expected 'aXbc', got %q", ti.Text())
	}
}

func TestTextInputHomeEnd(t *testing.T) {
	ti := NewTextInput()
	ti.SetText("abcdef")
	ti.HandleEvent(EventKey{Key: Key{Code: KeyHome}})
	if ti.cursor != 0 {
		t.Fatal("expected cursor at 0")
	}
	ti.HandleEvent(EventKey{Key: Key{Code: KeyEnd}})
	if ti.cursor != 6 {
		t.Fatal("expected cursor at 6")
	}
}

func TestTextInputCtrlK(t *testing.T) {
	ti := NewTextInput()
	ti.SetText("abcdef")
	ti.cursor = 3
	ti.HandleEvent(EventKey{Key: Key{Code: 'k', Mod: ModCtrl}})
	if ti.Text() != "abc" {
		t.Fatalf("expected 'abc', got %q", ti.Text())
	}
}

func TestTextInputDraw(t *testing.T) {
	s := newScreen(Size{Cols: 20, Rows: 1})
	win := Window{width: 20, height: 1, scr: s}
	ti := NewTextInput()
	ti.SetText("hello")
	ti.Draw(win)
	c := s.readCell(0, 0)
	if c == nil || c.Grapheme != "h" {
		t.Fatal("expected 'h' at 0,0")
	}
	if !s.cursorVis {
		t.Fatal("cursor should be visible")
	}
}

func TestScrollbarDraw(t *testing.T) {
	s := newScreen(Size{Cols: 1, Rows: 10})
	win := Window{width: 1, height: 10, scr: s}
	sb := &Scrollbar{Total: 100, Visible: 10, Offset: 0}
	sb.Draw(win)
	// First cell should be thick (thumb)
	c := s.readCell(0, 0)
	if c == nil || c.Grapheme != "┃" {
		t.Fatalf("expected ┃ at top, got %q", c.Grapheme)
	}
}

func TestTableDraw(t *testing.T) {
	s := newScreen(Size{Cols: 20, Rows: 5})
	win := Window{width: 20, height: 5, scr: s}
	tbl := &Table{
		Headers: []string{"Name", "Age"},
		Rows:    [][]string{{"Alice", "30"}, {"Bob", "25"}},
	}
	tbl.Draw(win)
	// Check header first char
	c := s.readCell(0, 0)
	if c == nil || c.Grapheme != "N" {
		t.Fatalf("expected 'N' at 0,0, got %q", c.Grapheme)
	}
}

func TestScrollViewDraw(t *testing.T) {
	s := newScreen(Size{Cols: 5, Rows: 3})
	win := Window{width: 5, height: 3, scr: s}
	sv := &ScrollView{ContentHeight: 10, OffsetY: 2}
	sv.Draw(win, func(vw Window) {
		for row := 0; row < vw.Height(); row++ {
			ch := string(rune('A' + row))
			vw.SetCell(0, row, Cell{Grapheme: ch, Width: 1})
		}
	})
	// With offset 2, row 0 of visible = row 2 of content = 'C'
	c := s.readCell(0, 0)
	if c == nil || c.Grapheme != "C" {
		t.Fatalf("expected 'C', got %q", c.Grapheme)
	}
}
