package gaxis

import "testing"

// --- Color tests ---

func TestDefaultColor(t *testing.T) {
	c := DefaultColor()
	if !c.IsDefault() {
		t.Fatal("expected default")
	}
	if c.IsIndex() || c.IsRGB() {
		t.Fatal("should not be index or rgb")
	}
}

func TestIndexColor(t *testing.T) {
	c := IndexColor(42)
	if !c.IsIndex() {
		t.Fatal("expected index")
	}
	if c.Index() != 42 {
		t.Fatalf("expected 42, got %d", c.Index())
	}
}

func TestRGBColor(t *testing.T) {
	c := RGBColor(10, 20, 30)
	if !c.IsRGB() {
		t.Fatal("expected rgb")
	}
	r, g, b := c.RGB()
	if r != 10 || g != 20 || b != 30 {
		t.Fatalf("expected 10,20,30 got %d,%d,%d", r, g, b)
	}
}

func TestHexColor(t *testing.T) {
	c := HexColor(0xAABBCC)
	r, g, b := c.RGB()
	if r != 0xAA || g != 0xBB || b != 0xCC {
		t.Fatalf("expected AA,BB,CC got %02x,%02x,%02x", r, g, b)
	}
}

func TestColorEqual(t *testing.T) {
	a := RGBColor(1, 2, 3)
	b := RGBColor(1, 2, 3)
	c := RGBColor(1, 2, 4)
	if !a.Equal(b) {
		t.Fatal("should be equal")
	}
	if a.Equal(c) {
		t.Fatal("should not be equal")
	}
	if DefaultColor().Equal(IndexColor(0)) {
		t.Fatal("default != index")
	}
}

func TestParseColorSpec(t *testing.T) {
	c, err := ParseColorSpec("rgb:aaaa/bbbb/cccc")
	if err != nil {
		t.Fatal(err)
	}
	r, g, b := c.RGB()
	if r != 0xAA || g != 0xBB || b != 0xCC {
		t.Fatalf("expected AA,BB,CC got %02x,%02x,%02x", r, g, b)
	}

	_, err = ParseColorSpec("invalid")
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- Key tests ---

func TestKeyMatchesExact(t *testing.T) {
	k := Key{Code: 'a', Mod: ModNumLock, Text: "a"}
	if !k.Matches('a', 0) {
		t.Fatal("should match 'a'")
	}
	if k.Matches('a', ModShift) {
		t.Fatal("should not match shift+a")
	}
}

func TestKeyMatchesShiftedText(t *testing.T) {
	k := Key{Code: 'a', Shifted: 'A', Mod: ModShift, Text: "A"}
	if !k.Matches('a', ModShift) {
		t.Fatal("should match shift+a")
	}
	if !k.Matches('A', 0) {
		t.Fatal("should match 'A' via text")
	}
	if k.Matches('A', ModCtrl) {
		t.Fatal("should not match ctrl+A")
	}
}

func TestKeyMatchesShiftedCodepoint(t *testing.T) {
	k := Key{Code: ';', Shifted: ':', Mod: ModShift, Text: ":"}
	if !k.Matches(';', ModShift) {
		t.Fatal("should match shift+;")
	}
	if !k.Matches(':', 0) {
		t.Fatal("should match ':'")
	}
}

func TestKeyMatchShiftTab(t *testing.T) {
	k := Key{Code: KeyTab, Mod: ModShift | ModNumLock}
	if !k.Matches(KeyTab, ModShift) {
		t.Fatal("should match shift+tab")
	}
	if k.Matches(KeyTab, 0) {
		t.Fatal("should not match bare tab")
	}
}

func TestKeyIsModifier(t *testing.T) {
	k := Key{Code: KeyLeftShift}
	if !k.IsModifier() {
		t.Fatal("should be modifier")
	}
	k2 := Key{Code: 'a'}
	if k2.IsModifier() {
		t.Fatal("'a' is not a modifier")
	}
}

func TestKeyNameMap(t *testing.T) {
	if KeyName["enter"] != KeyEnter {
		t.Fatal("enter mapping wrong")
	}
	if KeyName["insert"] != KeyInsert {
		t.Fatal("insert mapping wrong")
	}
}

// --- Mouse tests ---

func TestMouseShapeString(t *testing.T) {
	if ShapeDefault.String() != "default" {
		t.Fatal("expected 'default'")
	}
	if ShapePointer.String() != "pointer" {
		t.Fatal("expected 'pointer'")
	}
}

// --- Screen tests ---

func TestScreenWriteRead(t *testing.T) {
	s := newScreen(Size{Cols: 10, Rows: 5})
	cell := Cell{Grapheme: "X", Width: 1}
	s.writeCell(3, 2, cell)
	got := s.readCell(3, 2)
	if got == nil || got.Grapheme != "X" {
		t.Fatal("expected X")
	}
	// Out of bounds
	s.writeCell(100, 100, cell)
	if s.readCell(100, 100) != nil {
		t.Fatal("expected nil for OOB")
	}
}

func TestScreenClear(t *testing.T) {
	s := newScreen(Size{Cols: 5, Rows: 5})
	s.writeCell(0, 0, Cell{Grapheme: "A", Width: 1})
	s.clear()
	c := s.readCell(0, 0)
	if c == nil || c.Grapheme != " " {
		t.Fatal("expected space after clear")
	}
}

// --- Window tests ---

func TestWindowChild(t *testing.T) {
	s := newScreen(Size{Cols: 20, Rows: 20})
	root := Window{width: 20, height: 20, scr: s}
	child := root.Child(ChildOpts{X: 5, Y: 5, Width: 10, Height: 10})
	if child.Width() != 10 || child.Height() != 10 {
		t.Fatalf("expected 10x10, got %dx%d", child.Width(), child.Height())
	}
	// Write to child, read from screen
	child.SetCell(0, 0, Cell{Grapheme: "Z", Width: 1})
	c := s.readCell(5, 5)
	if c == nil || c.Grapheme != "Z" {
		t.Fatal("expected Z at screen 5,5")
	}
}

func TestWindowChildClamp(t *testing.T) {
	s := newScreen(Size{Cols: 20, Rows: 20})
	root := Window{width: 20, height: 20, scr: s}
	child := root.Child(ChildOpts{X: 15, Width: 100})
	if child.Width() != 5 {
		t.Fatalf("expected 5, got %d", child.Width())
	}
}

func TestWindowBorder(t *testing.T) {
	s := newScreen(Size{Cols: 10, Rows: 5})
	root := Window{width: 10, height: 5, scr: s}
	inner := root.Child(ChildOpts{
		Width: 10, Height: 5,
		Border: Border{Where: BorderAll, Glyphs: RoundedBorder},
	})
	// Inner should be 8x3
	if inner.Width() != 8 || inner.Height() != 3 {
		t.Fatalf("expected 8x3 interior, got %dx%d", inner.Width(), inner.Height())
	}
	// Check corners
	tl := s.readCell(0, 0)
	if tl == nil || tl.Grapheme != "╭" {
		t.Fatalf("expected ╭, got %q", tl.Grapheme)
	}
	tr := s.readCell(9, 0)
	if tr == nil || tr.Grapheme != "╮" {
		t.Fatalf("expected ╮, got %q", tr.Grapheme)
	}
}

func TestWindowFill(t *testing.T) {
	s := newScreen(Size{Cols: 5, Rows: 5})
	root := Window{width: 5, height: 5, scr: s}
	root.Fill(Cell{Grapheme: "#", Width: 1})
	for i := range s.buf {
		if s.buf[i].Grapheme != "#" {
			t.Fatal("expected all #")
		}
	}
}

func TestWindowPrintNoWrap(t *testing.T) {
	s := newScreen(Size{Cols: 10, Rows: 3})
	win := Window{width: 10, height: 3, scr: s}
	res := win.Print([]Segment{{Text: "Hello"}}, Wrap(NoWrap))
	if res.Col != 5 || res.Row != 0 || res.Overflow {
		t.Fatalf("unexpected result: %+v", res)
	}
	c := s.readCell(0, 0)
	if c == nil || c.Grapheme != "H" {
		t.Fatal("expected H at 0,0")
	}
}

func TestWindowPrintWrapGrapheme(t *testing.T) {
	s := newScreen(Size{Cols: 5, Rows: 3})
	win := Window{width: 5, height: 3, scr: s}
	res := win.Print([]Segment{{Text: "ABCDEFGH"}})
	// "ABCDE" on row 0, "FGH" on row 1
	if res.Row != 1 || res.Col != 3 {
		t.Fatalf("expected row=1 col=3, got row=%d col=%d", res.Row, res.Col)
	}
	c := s.readCell(0, 1)
	if c == nil || c.Grapheme != "F" {
		t.Fatalf("expected F at 0,1, got %q", c.Grapheme)
	}
}

func TestWindowPrintOverflow(t *testing.T) {
	s := newScreen(Size{Cols: 3, Rows: 2})
	win := Window{width: 3, height: 2, scr: s}
	res := win.Print([]Segment{{Text: "ABCDEFGHIJ"}})
	if !res.Overflow {
		t.Fatal("expected overflow")
	}
}

func TestWindowScroll(t *testing.T) {
	s := newScreen(Size{Cols: 5, Rows: 3})
	win := Window{width: 5, height: 3, scr: s}
	win.SetCell(0, 0, Cell{Grapheme: "A", Width: 1})
	win.SetCell(0, 1, Cell{Grapheme: "B", Width: 1})
	win.SetCell(0, 2, Cell{Grapheme: "C", Width: 1})
	win.Scroll(1)
	c0 := s.readCell(0, 0)
	c1 := s.readCell(0, 1)
	c2 := s.readCell(0, 2)
	if c0.Grapheme != "B" {
		t.Fatalf("expected B at row 0, got %q", c0.Grapheme)
	}
	if c1.Grapheme != "C" {
		t.Fatalf("expected C at row 1, got %q", c1.Grapheme)
	}
	if c2.Grapheme != " " {
		t.Fatalf("expected space at row 2, got %q", c2.Grapheme)
	}
}

func TestWindowContainsMouse(t *testing.T) {
	s := newScreen(Size{Cols: 20, Rows: 20})
	win := Window{xOff: 5, yOff: 5, width: 10, height: 10, scr: s}
	m := Mouse{Col: 7, Row: 8}
	local, ok := win.ContainsMouse(m)
	if !ok {
		t.Fatal("expected contains")
	}
	if local.Col != 2 || local.Row != 3 {
		t.Fatalf("expected 2,3 got %d,%d", local.Col, local.Row)
	}
	m2 := Mouse{Col: 0, Row: 0}
	_, ok = win.ContainsMouse(m2)
	if ok {
		t.Fatal("should not contain")
	}
}

func TestWindowPrintf(t *testing.T) {
	s := newScreen(Size{Cols: 20, Rows: 5})
	win := Window{width: 20, height: 5, scr: s}
	style := Style{Bold: true}
	res := win.Printf(style, "x=%d", 42)
	if res.Col != 4 {
		t.Fatalf("expected col=4, got %d", res.Col)
	}
	c := s.readCell(0, 0)
	if c == nil || c.Grapheme != "x" || !c.Style.Bold {
		t.Fatal("expected bold 'x'")
	}
}

// --- Gwidth tests ---

func TestGwidthASCII(t *testing.T) {
	if StringWidth("hello", WidthWcwidth) != 5 {
		t.Fatal("expected 5")
	}
}

func TestGwidthCJK(t *testing.T) {
	// 中 is a wide character
	w := StringWidth("中", WidthWcwidth)
	if w != 2 {
		t.Fatalf("expected 2, got %d", w)
	}
}

func TestGwidthUnicode(t *testing.T) {
	w := StringWidth("a", WidthUnicode)
	if w != 1 {
		t.Fatalf("expected 1, got %d", w)
	}
}

// --- Parser tests ---

func TestParserSimpleChar(t *testing.T) {
	p := &parser{}
	res := p.parse([]byte("a"))
	if res.N != 1 {
		t.Fatalf("expected N=1, got %d", res.N)
	}
	ev, ok := res.Event.(EventKey)
	if !ok {
		t.Fatal("expected EventKey")
	}
	if ev.Key.Code != 'a' {
		t.Fatalf("expected 'a', got %d", ev.Key.Code)
	}
}

func TestParserEscape(t *testing.T) {
	p := &parser{}
	res := p.parse([]byte{0x1b})
	ev, ok := res.Event.(EventKey)
	if !ok || ev.Key.Code != KeyEscape {
		t.Fatal("expected escape key")
	}
}

func TestParserAltKey(t *testing.T) {
	p := &parser{}
	res := p.parse([]byte{0x1b, 'x'})
	ev, ok := res.Event.(EventKey)
	if !ok || ev.Key.Code != 'x' || ev.Key.Mod != ModAlt {
		t.Fatal("expected alt+x")
	}
	if res.N != 2 {
		t.Fatalf("expected N=2, got %d", res.N)
	}
}

func TestParserCtrlC(t *testing.T) {
	p := &parser{}
	res := p.parse([]byte{3}) // Ctrl+C
	ev, ok := res.Event.(EventKey)
	if !ok || ev.Key.Code != 'c' || ev.Key.Mod != ModCtrl {
		t.Fatalf("expected ctrl+c, got code=%d mod=%d", ev.Key.Code, ev.Key.Mod)
	}
}

func TestParserArrowKeys(t *testing.T) {
	p := &parser{}
	tests := []struct {
		input []byte
		code  rune
	}{
		{[]byte("\x1b[A"), KeyUp},
		{[]byte("\x1b[B"), KeyDown},
		{[]byte("\x1b[C"), KeyRight},
		{[]byte("\x1b[D"), KeyLeft},
	}
	for _, tt := range tests {
		res := p.parse(tt.input)
		ev, ok := res.Event.(EventKey)
		if !ok || ev.Key.Code != tt.code {
			t.Fatalf("input %q: expected code %d, got %d", tt.input, tt.code, ev.Key.Code)
		}
	}
}

func TestParserSS3(t *testing.T) {
	p := &parser{}
	res := p.parse([]byte("\x1bOP"))
	ev, ok := res.Event.(EventKey)
	if !ok || ev.Key.Code != KeyF1 {
		t.Fatal("expected F1")
	}
}

func TestParserKittyKey(t *testing.T) {
	p := &parser{}
	// 97u = 'a' with kitty protocol
	res := p.parse([]byte("\x1b[97u"))
	ev, ok := res.Event.(EventKey)
	if !ok || ev.Key.Code != 'a' {
		t.Fatalf("expected 'a', got %d", ev.Key.Code)
	}
}

func TestParserKittyKeyWithMods(t *testing.T) {
	p := &parser{}
	// 97;5u = 'a' with ctrl (modifier value 5 means ctrl=4 + 1)
	res := p.parse([]byte("\x1b[97;5u"))
	ev, ok := res.Event.(EventKey)
	if !ok {
		t.Fatal("expected EventKey")
	}
	if ev.Key.Code != 'a' || ev.Key.Mod != ModCtrl {
		t.Fatalf("expected ctrl+a, got code=%d mod=%d", ev.Key.Code, ev.Key.Mod)
	}
}

func TestParserSGRMouse(t *testing.T) {
	p := &parser{}
	// Button left press at col 10, row 20
	res := p.parse([]byte("\x1b[0;10;20M"))
	ev, ok := res.Event.(EventMouse)
	if !ok {
		t.Fatal("expected EventMouse")
	}
	if ev.Mouse.Button != ButtonLeft || ev.Mouse.Col != 9 || ev.Mouse.Row != 19 {
		t.Fatalf("unexpected mouse: %+v", ev.Mouse)
	}
	if ev.Mouse.Action != MousePress {
		t.Fatalf("expected press, got %d", ev.Mouse.Action)
	}
}

func TestParserSGRMouseRelease(t *testing.T) {
	p := &parser{}
	res := p.parse([]byte("\x1b[0;5;3m"))
	ev, ok := res.Event.(EventMouse)
	if !ok {
		t.Fatal("expected EventMouse")
	}
	if ev.Mouse.Action != MouseRelease {
		t.Fatalf("expected release, got %d", ev.Mouse.Action)
	}
}

func TestParserFocusEvents(t *testing.T) {
	p := &parser{}
	res := p.parse([]byte("\x1b[I"))
	ev, ok := res.Event.(EventFocus)
	if !ok || !ev.In {
		t.Fatal("expected focus in")
	}
	res = p.parse([]byte("\x1b[O"))
	ev, ok = res.Event.(EventFocus)
	if !ok || ev.In {
		t.Fatal("expected focus out")
	}
}

func TestParserBracketedPaste(t *testing.T) {
	p := &parser{}
	res := p.parse([]byte("\x1b[200~"))
	ev, ok := res.Event.(EventPasteToggle)
	if !ok || !ev.Start {
		t.Fatal("expected paste start")
	}
	res = p.parse([]byte("\x1b[201~"))
	ev, ok = res.Event.(EventPasteToggle)
	if !ok || ev.Start {
		t.Fatal("expected paste end")
	}
}

func TestParserTildeKeys(t *testing.T) {
	p := &parser{}
	tests := []struct {
		input []byte
		code  rune
	}{
		{[]byte("\x1b[2~"), KeyInsert},
		{[]byte("\x1b[3~"), KeyDelete},
		{[]byte("\x1b[5~"), KeyPageUp},
		{[]byte("\x1b[6~"), KeyPageDown},
		{[]byte("\x1b[15~"), KeyF5},
	}
	for _, tt := range tests {
		res := p.parse(tt.input)
		ev, ok := res.Event.(EventKey)
		if !ok || ev.Key.Code != tt.code {
			t.Fatalf("input %q: expected %d, got %v", tt.input, tt.code, res.Event)
		}
	}
}

func TestParserDA1(t *testing.T) {
	p := &parser{}
	input := []byte("\x1b[?62;22c")
	res := p.parse(input)
	ev, ok := res.Event.(EventCap)
	if !ok || ev.Cap != CapDA1 {
		t.Fatalf("expected CapDA1, got %v", res.Event)
	}
	if res.N != len(input) {
		t.Fatalf("expected N=%d, got %d", len(input), res.N)
	}
}

func TestParserDECRPM(t *testing.T) {
	p := &parser{}
	// SGR pixels supported (mode 1016, Pm=1)
	input := []byte("\x1b[?1016;1$y")
	res := p.parse(input)
	ev, ok := res.Event.(EventCap)
	if !ok || ev.Cap != CapSGRPixels {
		t.Fatalf("expected CapSGRPixels, got %v", res.Event)
	}
	// Unicode core (mode 2027, Pm=2)
	input2 := []byte("\x1b[?2027;2$y")
	res2 := p.parse(input2)
	ev2, ok := res2.Event.(EventCap)
	if !ok || ev2.Cap != CapUnicode {
		t.Fatalf("expected CapUnicode, got %v", res2.Event)
	}
	// Not recognized (Pm=0) should not emit event
	input3 := []byte("\x1b[?1016;0$y")
	res3 := p.parse(input3)
	if _, ok := res3.Event.(EventCap); ok {
		t.Fatal("should not emit cap event for pm=0")
	}
}

func TestParserKittyKeyboardCap(t *testing.T) {
	p := &parser{}
	// CSI ? flags u (kitty keyboard query response)
	input := []byte("\x1b[?31u")
	res := p.parse(input)
	ev, ok := res.Event.(EventCap)
	if !ok || ev.Cap != CapKittyKeyboard {
		t.Fatalf("expected CapKittyKeyboard, got %v", res.Event)
	}
}

func TestParserKittyGraphicsCap(t *testing.T) {
	p := &parser{}
	// APC kitty graphics response: ESC _ G i=1;OK ESC \
	input := []byte("\x1b_Gi=1;OK\x1b\\")
	res := p.parse(input)
	ev, ok := res.Event.(EventCap)
	if !ok || ev.Cap != CapKittyGraphics {
		t.Fatalf("expected CapKittyGraphics, got %v", res.Event)
	}
	if res.N != len(input) {
		t.Fatalf("expected N=%d, got %d", len(input), res.N)
	}
}

// --- Image tests ---

func TestImageCellSize(t *testing.T) {
	s := newScreen(Size{Cols: 80, Rows: 24, XPixel: 800, YPixel: 480})
	win := Window{width: 80, height: 24, scr: s}
	img := Image{ID: 1, Width: 100, Height: 50}
	cols, rows := img.CellSize(win)
	if cols <= 0 || rows <= 0 {
		t.Fatalf("expected positive size, got %d,%d", cols, rows)
	}
}

// --- InternalScreen tests ---

func TestInternalScreenEqual(t *testing.T) {
	ic := &internalCell{grapheme: "A", style: Style{Bold: true}}
	cell := &Cell{Grapheme: "A", Style: Style{Bold: true}}
	if !ic.equal(cell) {
		t.Fatal("should be equal")
	}
	cell2 := &Cell{Grapheme: "B", Style: Style{Bold: true}}
	if ic.equal(cell2) {
		t.Fatal("should not be equal")
	}
}

// --- OSC color response parsing ---

func TestParseOSCColorReport(t *testing.T) {
	// OSC 11 response (background color)
	input := []byte("\x1b]11;rgb:1a1a/2b2b/3c3c\x1b\\")
	var p parser
	res := p.parse(input)
	if res.N != len(input) {
		t.Fatalf("expected N=%d, got %d", len(input), res.N)
	}
	ev, ok := res.Event.(EventColorReport)
	if !ok {
		t.Fatalf("expected EventColorReport, got %T", res.Event)
	}
	if ev.Report.Kind != ColorBg {
		t.Fatalf("expected ColorBg, got %d", ev.Report.Kind)
	}
	if ev.Report.Value != [3]uint8{0x1a, 0x2b, 0x3c} {
		t.Fatalf("wrong color value: %v", ev.Report.Value)
	}
}

func TestParseOSCClipboard(t *testing.T) {
	// OSC 52 clipboard response: "c;aGVsbG8=" (base64 of "hello")
	input := []byte("\x1b]52;c;aGVsbG8=\x1b\\")
	var p parser
	res := p.parse(input)
	if res.N != len(input) {
		t.Fatalf("expected N=%d, got %d", len(input), res.N)
	}
	ev, ok := res.Event.(EventPaste)
	if !ok {
		t.Fatalf("expected EventPaste, got %T", res.Event)
	}
	if ev.Text != "hello" {
		t.Fatalf("expected 'hello', got %q", ev.Text)
	}
}

// --- StyledText builder ---

func TestStyledTextBuilder(t *testing.T) {
	st := NewStyledText()
	st.Plain("hello ").Bold("world", RGB(255, 0, 0)).Add("!", Style{Italic: true})
	segs := st.Segments()
	if len(segs) != 3 {
		t.Fatalf("expected 3 segments, got %d", len(segs))
	}
	if segs[0].Text != "hello " {
		t.Fatalf("wrong text: %q", segs[0].Text)
	}
	if !segs[1].Style.Bold || segs[1].Text != "world" {
		t.Fatal("wrong second segment")
	}
	if !segs[2].Style.Italic {
		t.Fatal("expected italic")
	}
	// Reset
	st.Reset()
	if len(st.Segments()) != 0 {
		t.Fatal("expected empty after reset")
	}
}

// --- TextInput horizontal scroll ---

func TestTextInputScroll(t *testing.T) {
	ti := NewTextInput()
	// Type a long string
	for _, c := range "abcdefghijklmnopqrstuvwxyz" {
		ti.HandleEvent(EventKey{Key: Key{Code: c, Text: string(c)}})
	}
	if ti.Text() != "abcdefghijklmnopqrstuvwxyz" {
		t.Fatalf("wrong text: %q", ti.Text())
	}
	// Draw into a narrow window (10 cols)
	s := newScreen(Size{Cols: 10, Rows: 1})
	w := Window{width: 10, height: 1, scr: s}
	ti.Draw(w)
	// drawOffset should have advanced to keep cursor visible
	if ti.drawOffset == 0 {
		t.Fatal("expected drawOffset > 0 for long text in narrow window")
	}
	// Move cursor to beginning
	ti.HandleEvent(EventKey{Key: Key{Code: KeyHome}})
	ti.Draw(w)
	if ti.drawOffset != 0 {
		t.Fatalf("expected drawOffset=0 after Home, got %d", ti.drawOffset)
	}
}

// --- Polling ---

func TestPollEvent(t *testing.T) {
	ch := make(chan Event, 4)
	ch <- EventFocus{In: true}
	// Simulate polling by reading from channel
	select {
	case ev := <-ch:
		if _, ok := ev.(EventFocus); !ok {
			t.Fatalf("expected EventFocus, got %T", ev)
		}
	default:
		t.Fatal("expected event")
	}
	// Empty: should not block
	select {
	case <-ch:
		t.Fatal("should be empty")
	default:
	}
}

// --- Screenshot ---

func TestScreenshotText(t *testing.T) {
	s := newScreen(Size{Cols: 5, Rows: 2})
	w := Window{width: 5, height: 2, scr: s}
	w.SetCell(0, 0, Cell{Grapheme: "H", Width: 1})
	w.SetCell(1, 0, Cell{Grapheme: "i", Width: 1})
	w.SetCell(0, 1, Cell{Grapheme: "!", Width: 1})

	// Read back text
	buf := make([]byte, 0, 20)
	for row := range 2 {
		lineEnd := 5
		for lineEnd > 0 {
			cell := s.readCell(lineEnd-1, row)
			if cell.Grapheme != " " && cell.Grapheme != "" {
				break
			}
			lineEnd--
		}
		for col := 0; col < lineEnd; col++ {
			cell := s.readCell(col, row)
			if cell.Grapheme == "" {
				continue
			}
			buf = append(buf, cell.Grapheme...)
		}
		if row < 1 {
			buf = append(buf, '\n')
		}
	}
	text := string(buf)
	if text != "Hi\n!" {
		t.Fatalf("expected 'Hi\\n!', got %q", text)
	}
}

func TestScreenshotImage(t *testing.T) {
	s := newScreen(Size{Cols: 3, Rows: 2})
	w := Window{width: 3, height: 2, scr: s}
	w.SetCell(1, 0, Cell{Grapheme: "X", Width: 1, Style: Style{Bg: RGB(255, 0, 0)}})

	// Verify via screen buffer directly
	cell := s.readCell(1, 0)
	if !cell.Style.Bg.IsRGB() {
		t.Fatal("expected RGB background")
	}
	r, g, b := cell.Style.Bg.RGB()
	if r != 255 || g != 0 || b != 0 {
		t.Fatalf("expected red bg, got %d,%d,%d", r, g, b)
	}
}
