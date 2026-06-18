package gaxis

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	goimage "image"
	gocolor "image/color"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Terminal is the main entry point for gaxis.
type Terminal struct {
	Caps Capabilities

	cfg    config
	tty    *tty
	writer *bufio.Writer
	scr    *screen
	last   *internalScreen
	parser parser

	events  chan Event
	sigCh   chan os.Signal
	stopCh  chan struct{}
	stopped atomic.Bool
	wg      sync.WaitGroup

	state termState

	nextImgID atomic.Uint32
	refresh   bool
	legacy    bool // legacy SGR mode
}

type termState struct {
	altScreen      bool
	kittyKeyboard  bool
	bracketedPaste bool
	mouse          bool
	pixelMouse     bool
	colorScheme    bool
	cursor         cursor
}

// New creates and opens a Terminal. Call Init() to query capabilities and start events.
func New(opts ...Option) (*Terminal, error) {
	cfg := config{
		kittyFlags: KittyDefault,
	}
	for _, o := range opts {
		o(&cfg)
	}

	t, err := openTTY()
	if err != nil {
		return nil, err
	}

	term := &Terminal{
		cfg:    cfg,
		tty:    t,
		writer: bufio.NewWriterSize(t.file, 16384),
		scr:    newScreen(Size{Rows: 24, Cols: 80}),
		last:   newInternalScreen(80, 24),
		events: make(chan Event, 256),
		sigCh:  make(chan os.Signal, 4),
		stopCh: make(chan struct{}),
	}
	term.nextImgID.Store(1)

	setupRecover(t)
	return term, nil
}

// Init queries the terminal for capabilities and starts the event loop.
func (t *Terminal) Init(ctx context.Context) error {
	// Get initial size
	size, err := t.tty.winsize()
	if err == nil && size.Cols > 0 && size.Rows > 0 {
		t.scr.resize(size)
		t.last = newInternalScreen(size.Cols, size.Rows)
	}

	// Enter alt screen if requested
	if t.cfg.altScreen {
		t.writeStr(csiSMCUP)
		t.state.altScreen = true
	}

	// Query terminal capabilities (blocks until DA1 response or timeout)
	t.queryTerminal(ctx)

	// Enable features based on capabilities and config
	t.enableFeatures()

	// Start event loop
	watchWinsize(t.sigCh)
	t.wg.Add(2)
	go t.readLoop()
	go t.sigLoop()

	return nil
}

func (t *Terminal) queryTerminal(ctx context.Context) {
	// Send all queries; DA1 is last — its response signals all prior responses are in.
	t.writeStr(csiDECRQMSGRPixels)
	t.writeStr(csiDECRQMUnicode)
	t.writeStr(csiDECRQMColorScheme)
	t.writeStr(csiInBandResizeSet)
	t.writeStr(csiHome)
	t.writeStr(csiExplicitWidthQuery)
	t.writeStr(csiCursorPosRequest)
	t.writeStr(csiHome)
	t.writeStr(csiScaledTextQuery)
	t.writeStr(csiMultiCursorQuery)
	t.writeStr(csiCursorPosRequest)
	t.writeStr(csiXTVersion)
	t.writeStr(csiUQuery)
	t.writeStr(csiKittyGraphicsQuery)
	t.writeStr(csiPrimaryDeviceAttrs)
	t.flush()

	// Read responses until DA1 arrives (the sentinel).
	da1Done := make(chan struct{})
	go t.queryReadLoop(da1Done)

	if t.cfg.queryTimeout > 0 {
		timer := time.NewTimer(t.cfg.queryTimeout)
		defer timer.Stop()
		select {
		case <-ctx.Done():
		case <-timer.C:
		case <-da1Done:
		}
	} else {
		select {
		case <-ctx.Done():
		case <-da1Done:
		}
	}
}

// queryReadLoop reads from the TTY during capability detection.
// It closes da1Done when DA1 is received, then returns.
// Non-capability events received during detection are queued.
func (t *Terminal) queryReadLoop(da1Done chan struct{}) {
	buf := make([]byte, 4096)
	var pending []byte
	for {
		n, err := t.tty.read(buf)
		if err != nil || n == 0 {
			close(da1Done)
			return
		}
		pending = append(pending, buf[:n]...)
		for len(pending) > 0 {
			result := t.parser.parse(pending)
			if result.N == 0 {
				break
			}
			pending = pending[result.N:]
			if result.Event != nil {
				if cap, ok := result.Event.(EventCap); ok {
					t.handleCap(cap.Cap)
					if cap.Cap == CapDA1 {
						close(da1Done)
						return
					}
				} else {
					// Queue non-cap events for later consumption
					select {
					case t.events <- result.Event:
					default:
					}
				}
			}
		}
	}
}

func (t *Terminal) enableFeatures() {
	if t.Caps.KittyKeyboard && t.cfg.kittyFlags != 0 {
		fmt.Fprintf(t.writer, csiKittyPush, int(t.cfg.kittyFlags))
		t.state.kittyKeyboard = true
	}
	if t.Caps.Unicode && !t.Caps.ExplicitWidth {
		t.writeStr(csiUnicodeSet)
		t.scr.widthMethod = WidthUnicode
	}
	if t.cfg.mouseMode {
		if t.Caps.SGRPixels {
			t.writeStr(csiMouseSetPixels)
			t.state.pixelMouse = true
		} else {
			t.writeStr(csiMouseSet)
		}
		t.state.mouse = true
	}
	if t.cfg.bracketedPaste {
		t.writeStr(csiBPSet)
		t.state.bracketedPaste = true
	}
	t.flush()
}

// Close restores the terminal and stops the event loop.
func (t *Terminal) Close() error {
	if !t.stopped.CompareAndSwap(false, true) {
		return nil
	}
	close(t.stopCh)

	// Restore terminal state
	t.writeStr(csiShowCursor)
	t.writeStr(csiSGRReset)
	if t.state.kittyKeyboard {
		t.writeStr(csiKittyPop)
	}
	if t.state.mouse {
		t.writeStr(csiMouseReset)
	}
	if t.state.bracketedPaste {
		t.writeStr(csiBPReset)
	}
	if t.state.altScreen {
		t.writeStr(csiHome)
		t.writeStr(csiEraseBelow)
		t.writeStr(csiRMCUP)
	}
	t.flush()
	t.tty.close()
	// Wait for goroutines to finish, then close events channel
	t.wg.Wait()
	close(t.events)
	return nil
}

// Events returns the event channel. It is closed when the terminal is closed.
func (t *Terminal) Events() <-chan Event {
	return t.events
}

// PollEvent returns the next event if one is immediately available, or nil.
func (t *Terminal) PollEvent() Event {
	select {
	case ev := <-t.events:
		return ev
	default:
		return nil
	}
}

// HasEvent reports whether there is at least one event ready to be read.
func (t *Terminal) HasEvent() bool {
	return len(t.events) > 0
}

// Window returns the root window covering the entire screen.
func (t *Terminal) Window() Window {
	return Window{
		width:  t.scr.width,
		height: t.scr.height,
		scr:    t.scr,
	}
}

// Size returns the current terminal size.
func (t *Terminal) Size() Size {
	return Size{
		Rows:   t.scr.height,
		Cols:   t.scr.width,
		XPixel: t.scr.widthPix,
		YPixel: t.scr.heightPix,
	}
}

// Resize updates the screen buffers for the new size.
func (t *Terminal) Resize(size Size) error {
	t.scr.resize(size)
	t.last = newInternalScreen(size.Cols, size.Rows)
	t.refresh = true
	return nil
}

// Refresh forces a full redraw on the next Render.
func (t *Terminal) Refresh() {
	t.refresh = true
}

// Screenshot returns a copy of the current screen buffer as a grid of Cells.
// The returned slice is row-major with dimensions [height][width].
func (t *Terminal) Screenshot() [][]Cell {
	w, h := t.scr.width, t.scr.height
	grid := make([][]Cell, h)
	for row := range h {
		grid[row] = make([]Cell, w)
		copy(grid[row], t.scr.buf[row*w:(row+1)*w])
	}
	return grid
}

// ScreenshotText returns the screen content as plain text with newlines.
func (t *Terminal) ScreenshotText() string {
	w, h := t.scr.width, t.scr.height
	buf := make([]byte, 0, (w+1)*h)
	for row := range h {
		lineEnd := w
		// Trim trailing spaces
		for lineEnd > 0 {
			cell := &t.scr.buf[row*w+lineEnd-1]
			if cell.Grapheme != " " && cell.Grapheme != "" {
				break
			}
			lineEnd--
		}
		for col := 0; col < lineEnd; col++ {
			cell := &t.scr.buf[row*w+col]
			if cell.Grapheme == "" {
				continue // skip continuation cells
			}
			buf = append(buf, cell.Grapheme...)
		}
		if row < h-1 {
			buf = append(buf, '\n')
		}
	}
	return string(buf)
}

// ScreenshotImage returns the screen as an image.RGBA where each cell is
// rendered as a single pixel using its background color (or black if default).
// Useful for thumbnails or visual testing.
func (t *Terminal) ScreenshotImage() *goimage.RGBA {
	w, h := t.scr.width, t.scr.height
	img := goimage.NewRGBA(goimage.Rect(0, 0, w, h))
	for row := range h {
		for col := range w {
			cell := &t.scr.buf[row*w+col]
			var r, g, b uint8
			if cell.Style.Bg.IsRGB() {
				r, g, b = cell.Style.Bg.RGB()
			} else if cell.Style.Fg.IsRGB() && cell.Grapheme != " " && cell.Grapheme != "" {
				r, g, b = cell.Style.Fg.RGB()
			}
			img.SetRGBA(col, row, gocolor.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return img
}

// Render diffs the screen and writes changes to the terminal.
func (t *Terminal) Render() error {
	defer func() { t.refresh = false }()

	w := t.scr.width
	h := t.scr.height
	if len(t.scr.buf) != w*h || len(t.last.buf) != w*h {
		return nil
	}

	// Start sync
	t.writeStr(csiSyncSet)
	t.writeStr(csiHideCursor)

	if t.state.altScreen {
		t.writeStr(csiHome)
	} else {
		t.writer.WriteByte('\r')
		for range t.state.cursor.row {
			t.writeStr(csiRI)
		}
	}
	t.writeStr(csiSGRReset)

	if t.Caps.KittyGraphics {
		t.writeStr(csiKittyGraphicsClear)
	}

	var curStyle Style
	var curLink Link
	reposition := true

	for i := range t.scr.buf {
		cell := &t.scr.buf[i]
		col := i % w
		row := i / w

		// Skip continuation cells (cells covered by a preceding wide character)
		if cell.Grapheme == "" {
			reposition = true
			continue
		}

		// Check if cell changed
		if !t.refresh && t.last.buf[i].equal(cell) {
			reposition = true
			continue
		}

		// Record in last buffer
		t.last.writeCell(col, row, cell)

		// Reposition cursor if needed
		if reposition {
			reposition = false
			curLink = Link{}
			if t.state.altScreen {
				fmt.Fprintf(t.writer, csiCUP, row+1, col+1)
			} else {
				// Relative positioning
				t.writer.WriteByte('\r')
				if col > 0 {
					fmt.Fprintf(t.writer, csiCUF, col)
				}
			}
		}

		// Render style changes
		t.renderStyleDiff(&curStyle, &cell.Style)

		// Render link
		if curLink.URI != cell.Link.URI {
			if cell.Link.URI == "" {
				t.writeStr(oscHyperlinkClear)
			} else {
				fmt.Fprintf(t.writer, oscHyperlink, cell.Link.Params, cell.Link.URI)
			}
			curLink = cell.Link
		}

		// Render image
		if cell.Image != nil {
			t.renderImage(cell.Image)
		}

		// Write the grapheme
		t.writeStr(cell.Grapheme)
	}

	// Handle cursor visibility
	if t.scr.cursorVis {
		if t.state.altScreen {
			fmt.Fprintf(t.writer, csiCUP, t.scr.cursor.row+1, t.scr.cursor.col+1)
		}
		t.state.cursor = t.scr.cursor
		t.writeStr(csiShowCursor)
	} else {
		// Track cursor at end of last written position
		lastIdx := len(t.scr.buf) - 1
		t.state.cursor = cursor{row: lastIdx / w, col: lastIdx % w}
	}

	// Mouse shape
	if t.scr.mouseShape != t.last.mouseShape {
		fmt.Fprintf(t.writer, oscMouseShape, t.scr.mouseShape.String())
		t.last.mouseShape = t.scr.mouseShape
	}

	// Cursor shape
	if t.scr.cursorShape != t.last.cursorShape {
		fmt.Fprintf(t.writer, csiCursorShape, int(t.scr.cursorShape))
		t.last.cursorShape = t.scr.cursorShape
	}

	t.writeStr(csiSyncReset)
	return t.flush()
}

func (t *Terminal) renderStyleDiff(cur *Style, next *Style) {
	if !cur.Fg.Equal(next.Fg) {
		t.renderColor(next.Fg, 'f')
	}
	if !cur.Bg.Equal(next.Bg) {
		t.renderColor(next.Bg, 'b')
	}
	if !cur.Ul.Equal(next.Ul) {
		t.renderColor(next.Ul, 'u')
	}
	if cur.Underline != next.Underline {
		switch next.Underline {
		case NoUnderline:
			t.writeStr(csiUlOff)
		case SingleUnderline:
			t.writeStr(csiUlSingle)
		case DoubleUnderline:
			t.writeStr(csiUlDouble)
		case CurlyUnderline:
			t.writeStr(csiUlCurly)
		case DottedUnderline:
			t.writeStr(csiUlDotted)
		case DashedUnderline:
			t.writeStr(csiUlDashed)
		}
	}
	if cur.Bold != next.Bold {
		if next.Bold {
			t.writeStr(csiBoldSet)
		} else {
			t.writeStr(csiBoldDimReset)
			if next.Dim {
				t.writeStr(csiDimSet)
			}
		}
	}
	if cur.Dim != next.Dim {
		if next.Dim {
			t.writeStr(csiDimSet)
		} else {
			t.writeStr(csiBoldDimReset)
			if next.Bold {
				t.writeStr(csiBoldSet)
			}
		}
	}
	if cur.Italic != next.Italic {
		if next.Italic {
			t.writeStr(csiItalicSet)
		} else {
			t.writeStr(csiItalicReset)
		}
	}
	if cur.Blink != next.Blink {
		if next.Blink {
			t.writeStr(csiBlinkSet)
		} else {
			t.writeStr(csiBlinkReset)
		}
	}
	if cur.Reverse != next.Reverse {
		if next.Reverse {
			t.writeStr(csiReverseSet)
		} else {
			t.writeStr(csiReverseReset)
		}
	}
	if cur.Invisible != next.Invisible {
		if next.Invisible {
			t.writeStr(csiInvisibleSet)
		} else {
			t.writeStr(csiInvisibleReset)
		}
	}
	if cur.Strikethrough != next.Strikethrough {
		if next.Strikethrough {
			t.writeStr(csiStrikethroughSet)
		} else {
			t.writeStr(csiStrikethroughReset)
		}
	}
	*cur = *next
}

func (t *Terminal) renderColor(c Color, kind byte) {
	switch kind {
	case 'f':
		if c.IsDefault() {
			t.writeStr(csiFgReset)
		} else if c.IsIndex() {
			idx := c.Index()
			if idx < 8 {
				fmt.Fprintf(t.writer, csiFgBase, idx)
			} else if idx < 16 {
				fmt.Fprintf(t.writer, csiFgBright, idx-8)
			} else if t.legacy {
				fmt.Fprintf(t.writer, csiFgIndexL, idx)
			} else {
				fmt.Fprintf(t.writer, csiFgIndex, idx)
			}
		} else {
			r, g, b := c.RGB()
			if t.legacy {
				fmt.Fprintf(t.writer, csiFgRGBL, r, g, b)
			} else {
				fmt.Fprintf(t.writer, csiFgRGB, r, g, b)
			}
		}
	case 'b':
		if c.IsDefault() {
			t.writeStr(csiBgReset)
		} else if c.IsIndex() {
			idx := c.Index()
			if idx < 8 {
				fmt.Fprintf(t.writer, csiBgBase, idx)
			} else if idx < 16 {
				fmt.Fprintf(t.writer, csiBgBright, idx-8)
			} else if t.legacy {
				fmt.Fprintf(t.writer, csiBgIndexL, idx)
			} else {
				fmt.Fprintf(t.writer, csiBgIndex, idx)
			}
		} else {
			r, g, b := c.RGB()
			if t.legacy {
				fmt.Fprintf(t.writer, csiBgRGBL, r, g, b)
			} else {
				fmt.Fprintf(t.writer, csiBgRGB, r, g, b)
			}
		}
	case 'u':
		if c.IsDefault() {
			t.writeStr(csiUlReset)
		} else if c.IsIndex() {
			idx := c.Index()
			if t.legacy {
				fmt.Fprintf(t.writer, csiUlIndexL, idx)
			} else {
				fmt.Fprintf(t.writer, csiUlIndex, idx)
			}
		} else {
			r, g, b := c.RGB()
			if t.legacy {
				fmt.Fprintf(t.writer, csiUlRGBL, r, g, b)
			} else {
				fmt.Fprintf(t.writer, csiUlRGB, r, g, b)
			}
		}
	}
}

func (t *Terminal) renderImage(p *ImagePlacement) {
	// Save and restore cursor around image placement since a=p moves cursor
	t.writeStr("\x1b7") // DECSC - save cursor
	fmt.Fprintf(t.writer, "\x1b_Ga=p,i=%d,q=2", p.ImageID)
	if p.Options.PixelOffset != nil {
		fmt.Fprintf(t.writer, ",X=%d,Y=%d", p.Options.PixelOffset[0], p.Options.PixelOffset[1])
	}
	if p.Options.Clip != nil {
		c := p.Options.Clip
		if c.X != 0 {
			fmt.Fprintf(t.writer, ",x=%d", c.X)
		}
		if c.Y != 0 {
			fmt.Fprintf(t.writer, ",y=%d", c.Y)
		}
		if c.Width != 0 {
			fmt.Fprintf(t.writer, ",w=%d", c.Width)
		}
		if c.Height != 0 {
			fmt.Fprintf(t.writer, ",h=%d", c.Height)
		}
	}
	if p.Options.Size != nil {
		fmt.Fprintf(t.writer, ",r=%d,c=%d", p.Options.Size[1], p.Options.Size[0])
	}
	if p.Options.ZIndex != 0 {
		fmt.Fprintf(t.writer, ",z=%d", p.Options.ZIndex)
	}
	t.writeStr("\x1b\\")
	t.writeStr("\x1b8") // DECRC - restore cursor
}

// SetTitle sets the terminal window title.
func (t *Terminal) SetTitle(title string) error {
	fmt.Fprintf(t.writer, oscSetTitle, title)
	return t.flush()
}

// Notify sends a system notification.
func (t *Terminal) Notify(title, body string) error {
	if title != "" {
		fmt.Fprintf(t.writer, oscNotify777, title, body)
	} else {
		fmt.Fprintf(t.writer, oscNotify9, body)
	}
	return t.flush()
}

// CopyToClipboard copies text to the system clipboard via OSC 52.
func (t *Terminal) CopyToClipboard(text string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	fmt.Fprintf(t.writer, oscClipboardCopy, encoded)
	return t.flush()
}

// RequestClipboard requests the system clipboard contents.
func (t *Terminal) RequestClipboard() error {
	t.writeStr(oscClipboardReq)
	return t.flush()
}

// SetMouseShape sets the terminal mouse cursor shape hint.
func (t *Terminal) SetMouseShape(shape MouseShape) {
	t.scr.mouseShape = shape
}

// SetFgColor sets the default terminal foreground color.
func (t *Terminal) SetFgColor(rgb [3]uint8) error {
	fmt.Fprintf(t.writer, oscFgSet, rgb[0], rgb[0], rgb[1], rgb[1], rgb[2], rgb[2])
	return t.flush()
}

// SetBgColor sets the default terminal background color.
func (t *Terminal) SetBgColor(rgb [3]uint8) error {
	fmt.Fprintf(t.writer, oscBgSet, rgb[0], rgb[0], rgb[1], rgb[1], rgb[2], rgb[2])
	return t.flush()
}

// SetCursorColor sets the terminal cursor color.
func (t *Terminal) SetCursorColor(rgb [3]uint8) error {
	fmt.Fprintf(t.writer, oscCurSet, rgb[0], rgb[0], rgb[1], rgb[1], rgb[2], rgb[2])
	return t.flush()
}

// QueryColor requests a color report from the terminal.
func (t *Terminal) QueryColor(kind ColorKind) error {
	switch kind {
	case ColorFg:
		t.writeStr(oscFgQuery)
	case ColorBg:
		t.writeStr(oscBgQuery)
	case ColorCursor:
		t.writeStr(oscCurQuery)
	}
	return t.flush()
}

// SubscribeColorScheme subscribes to color scheme change notifications.
func (t *Terminal) SubscribeColorScheme() error {
	t.writeStr(csiColorSchemeReq)
	t.writeStr(csiColorSchemeSet)
	t.state.colorScheme = true
	return t.flush()
}

// TransmitImage transmits image data to the terminal using the kitty graphics protocol.
func (t *Terminal) TransmitImage(data []byte, width, height int, format string) (Image, error) {
	if !t.Caps.KittyGraphics {
		return Image{}, fmt.Errorf("terminal does not support kitty graphics")
	}
	id := t.nextImgID.Add(1)

	encoded := base64.StdEncoding.EncodeToString(data)

	fmtCode := 32 // rgba
	switch format {
	case "rgb":
		fmtCode = 24
	case "png":
		fmtCode = 100
	}

	if len(encoded) < 4096 {
		fmt.Fprintf(t.writer, "\x1b_Ga=t,f=%d,s=%d,v=%d,i=%d;%s\x1b\\",
			fmtCode, width, height, id, encoded)
	} else {
		// Chunked transmission
		for i := 0; i < len(encoded); i += 4096 {
			end := min(i+4096, len(encoded))
			m := 1
			if end == len(encoded) {
				m = 0
			}
			if i == 0 {
				fmt.Fprintf(t.writer, "\x1b_Ga=t,f=%d,s=%d,v=%d,i=%d,m=%d;%s\x1b\\",
					fmtCode, width, height, id, m, encoded[i:end])
			} else {
				fmt.Fprintf(t.writer, "\x1b_Gm=%d;%s\x1b\\", m, encoded[i:end])
			}
		}
	}
	t.flush()
	return Image{ID: id, Width: width, Height: height}, nil
}

// FreeImage deletes an image from the terminal's memory.
func (t *Terminal) FreeImage(img Image) {
	fmt.Fprintf(t.writer, "\x1b_Ga=d,d=I,i=%d;\x1b\\", img.ID)
	t.flush()
}

// TranslateMouse converts pixel mouse coordinates to cell + offset.
func (t *Terminal) TranslateMouse(m Mouse) Mouse {
	if !t.state.pixelMouse || t.scr.width == 0 || t.scr.height == 0 {
		return m
	}
	if t.scr.widthPix == 0 || t.scr.heightPix == 0 {
		return m
	}
	xcell := t.scr.widthPix / t.scr.width
	ycell := t.scr.heightPix / t.scr.height
	if xcell == 0 || ycell == 0 {
		return m
	}
	result := m
	result.Col = m.Col / xcell
	result.Row = m.Row / ycell
	result.XOffset = m.Col % xcell
	result.YOffset = m.Row % ycell
	return result
}

func (t *Terminal) writeStr(s string) {
	io.WriteString(t.writer, s)
}

func (t *Terminal) flush() error {
	return t.writer.Flush()
}

// readLoop reads from the TTY and parses events.
func (t *Terminal) readLoop() {
	defer t.wg.Done()
	buf := make([]byte, 4096)
	var pending []byte

	for {
		select {
		case <-t.stopCh:
			return
		default:
		}

		n, err := t.tty.read(buf)
		if err != nil {
			return
		}
		if n == 0 {
			continue
		}

		pending = append(pending, buf[:n]...)

		for len(pending) > 0 {
			result := t.parser.parse(pending)
			if result.N == 0 {
				break // incomplete sequence
			}
			pending = pending[result.N:]
			if result.Event != nil {
				// Handle capability events internally
				if cap, ok := result.Event.(EventCap); ok {
					t.handleCap(cap.Cap)
				}
				select {
				case t.events <- result.Event:
				default:
					// drop event if channel is full
				}
			}
		}
	}
}

func (t *Terminal) sigLoop() {
	defer t.wg.Done()
	for {
		select {
		case <-t.stopCh:
			return
		case <-t.sigCh:
			size, err := t.tty.winsize()
			if err == nil {
				select {
				case t.events <- EventResize{Size: size}:
				default:
				}
			}
		}
	}
}

func (t *Terminal) handleCap(cap Capability) {
	switch cap {
	case CapKittyKeyboard:
		t.Caps.KittyKeyboard = true
	case CapKittyGraphics:
		t.Caps.KittyGraphics = true
	case CapRGB:
		t.Caps.RGB = true
	case CapSGRPixels:
		t.Caps.SGRPixels = true
	case CapUnicode:
		t.Caps.Unicode = true
	case CapColorSchemeUpdates:
		t.Caps.ColorScheme = true
	case CapMultiCursor:
		t.Caps.MultiCursor = true
	}
}

// internalScreen is the last-rendered frame for diffing.
type internalScreen struct {
	width       int
	height      int
	buf         []internalCell
	cursorShape CursorShape
	mouseShape  MouseShape
}

type internalCell struct {
	grapheme string
	style    Style
	link     Link
	hasImage bool
}

func (ic *internalCell) equal(cell *Cell) bool {
	if cell.Image != nil {
		return false // always re-render image cells
	}
	return ic.grapheme == cell.Grapheme &&
		ic.style == cell.Style &&
		ic.link == cell.Link &&
		!ic.hasImage
}

func newInternalScreen(w, h int) *internalScreen {
	buf := make([]internalCell, w*h)
	for i := range buf {
		buf[i].grapheme = " "
	}
	return &internalScreen{width: w, height: h, buf: buf}
}

func (s *internalScreen) writeCell(col, row int, cell *Cell) {
	if col < 0 || row < 0 || col >= s.width || row >= s.height {
		return
	}
	i := row*s.width + col
	s.buf[i].grapheme = cell.Grapheme
	s.buf[i].style = cell.Style
	s.buf[i].link = cell.Link
	s.buf[i].hasImage = cell.Image != nil
}
