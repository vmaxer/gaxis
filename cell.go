package gaxis

// Color represents a terminal color. Zero value is "default" (no color set).
type Color struct {
	typ uint8    // 0=default, 1=indexed, 2=rgb
	val [3]uint8 // index uses val[0]; rgb uses all three
}

// DefaultColor returns the default (unset) color.
func DefaultColor() Color { return Color{} }

// IndexColor returns a 256-palette indexed color.
func IndexColor(idx uint8) Color { return Color{typ: 1, val: [3]uint8{idx}} }

// RGBColor returns a 24-bit true color.
func RGBColor(r, g, b uint8) Color { return Color{typ: 2, val: [3]uint8{r, g, b}} }

// HexColor returns a color from a hex value like 0xFF8800.
func HexColor(hex uint32) Color {
	return Color{typ: 2, val: [3]uint8{uint8(hex >> 16), uint8(hex >> 8), uint8(hex)}}
}

// Default returns the default (unset) color.
func Default() Color { return DefaultColor() }

// Indexed returns a 256-palette indexed color.
func Indexed(idx uint8) Color { return IndexColor(idx) }

// RGB returns a 24-bit true color.
func RGB(r, g, b uint8) Color { return RGBColor(r, g, b) }

// Hex returns a color from a hex value like 0xFF8800.
func Hex(hex uint32) Color { return HexColor(hex) }

// IsDefault reports whether this is the default (unset) color.
func (c Color) IsDefault() bool { return c.typ == 0 }

// IsIndex reports whether this is an indexed color.
func (c Color) IsIndex() bool { return c.typ == 1 }

// IsRGB reports whether this is a 24-bit RGB color.
func (c Color) IsRGB() bool { return c.typ == 2 }

// Index returns the palette index (valid only if IsIndex is true).
func (c Color) Index() uint8 { return c.val[0] }

// RGB returns the red, green, blue components (valid only if IsRGB is true).
func (c Color) RGB() (r, g, b uint8) { return c.val[0], c.val[1], c.val[2] }

// Equal reports whether two colors are identical.
func (c Color) Equal(other Color) bool { return c == other }

// ParseColorSpec parses an XParseColor-style spec: "rgb:rrrr/gggg/bbbb"
func ParseColorSpec(spec string) (Color, error) {
	if len(spec) < 4 || spec[:4] != "rgb:" {
		return Color{}, errInvalidColorSpec
	}
	rest := spec[4:]
	if len(rest) != 14 { // "rrrr/gggg/bbbb"
		return Color{}, errInvalidColorSpec
	}
	if rest[4] != '/' || rest[9] != '/' {
		return Color{}, errInvalidColorSpec
	}
	r, err := parseHexByte(rest[2:4])
	if err != nil {
		return Color{}, err
	}
	g, err := parseHexByte(rest[7:9])
	if err != nil {
		return Color{}, err
	}
	b, err := parseHexByte(rest[12:14])
	if err != nil {
		return Color{}, err
	}
	return RGBColor(r, g, b), nil
}

// Underline style for cells.
type Underline uint8

// Underline styles.
const (
	NoUnderline Underline = iota
	SingleUnderline
	DoubleUnderline
	CurlyUnderline
	DottedUnderline
	DashedUnderline
)

// Style holds all visual attributes for a cell.
type Style struct {
	Fg            Color
	Bg            Color
	Ul            Color
	Underline     Underline
	Bold          bool
	Dim           bool
	Italic        bool
	Blink         bool
	Reverse       bool
	Invisible     bool
	Strikethrough bool
}

// Link is an OSC 8 hyperlink.
type Link struct {
	URI    string
	Params string
}

// Cell is a single terminal cell.
type Cell struct {
	Grapheme string
	Width    int // display width in columns; 0 means auto-measure
	Style    Style
	Link     Link
	Image    *ImagePlacement
}

// Segment is a contiguous run of styled text.
type Segment struct {
	Text  string
	Style Style
	Link  Link
}

// CursorShape is the shape of the terminal cursor.
type CursorShape int

// Cursor shapes.
const (
	CursorDefault CursorShape = iota
	CursorBlockBlink
	CursorBlock
	CursorUnderlineBlink
	CursorUnderline
	CursorBeamBlink
	CursorBeam
)

// ColorKind identifies which terminal color to query.
type ColorKind int

// Color kinds for queries.
const (
	ColorFg ColorKind = iota
	ColorBg
	ColorCursor
	ColorIndex // with an associated index
)

// ColorScheme indicates the terminal's light/dark mode.
type ColorScheme int

// Color schemes.
const (
	Dark ColorScheme = iota
	Light
)

// ColorReport is the response to a color query.
type ColorReport struct {
	Kind  ColorKind
	Index uint8
	Value [3]uint8
}

// Size represents the terminal dimensions.
type Size struct {
	Rows   int
	Cols   int
	XPixel int
	YPixel int
}

// StyledText is a builder for constructing []Segment for use with Window.Print.
type StyledText struct {
	segs []Segment
}

// NewStyledText creates a new styled text builder.
func NewStyledText() *StyledText {
	return &StyledText{}
}

// Add appends a styled text span.
func (st *StyledText) Add(text string, style Style) *StyledText {
	st.segs = append(st.segs, Segment{Text: text, Style: style})
	return st
}

// AddLink appends a hyperlinked text span.
func (st *StyledText) AddLink(text string, style Style, link Link) *StyledText {
	st.segs = append(st.segs, Segment{Text: text, Style: style, Link: link})
	return st
}

// Plain appends unstyled text.
func (st *StyledText) Plain(text string) *StyledText {
	st.segs = append(st.segs, Segment{Text: text})
	return st
}

// Bold appends bold text with the given foreground color.
func (st *StyledText) Bold(text string, fg Color) *StyledText {
	st.segs = append(st.segs, Segment{Text: text, Style: Style{Fg: fg, Bold: true}})
	return st
}

// Segments returns the built segment slice.
func (st *StyledText) Segments() []Segment {
	return st.segs
}

// Reset clears the builder for reuse.
func (st *StyledText) Reset() *StyledText {
	st.segs = st.segs[:0]
	return st
}
