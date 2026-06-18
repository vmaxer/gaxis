# gaxis

A Go terminal UI library. Port of [libvaxis](https://github.com/greenfork/libvaxis) (Zig) with an idiomatic Go API.

No terminfo. Queries the terminal directly for capabilities. Supports kitty keyboard protocol, kitty graphics, SGR mouse, synchronized output, Unicode grapheme clusters, and OSC 8 hyperlinks.

```
go get github.com/vmaxer/gaxis
```

## Quick Start

```go
package main

import (
    "context"
    "github.com/vmaxer/gaxis"
)

func main() {
    defer gaxis.Recover()

    term, _ := gaxis.New(
        gaxis.WithAltScreen(true),
        gaxis.WithMouseMode(true),
    )
    defer term.Close()
    term.Init(context.Background())

    win := term.Window()
    win.Clear()
    win.Printf(gaxis.Style{Fg: gaxis.RGB(100, 255, 100), Bold: true}, "Hello, terminal!")
    term.Render()

    for ev := range term.Events() {
        if key, ok := ev.(gaxis.EventKey); ok && key.Key.Matches('q', 0) {
            return
        }
    }
}
```

## Architecture

```
Terminal        → manages TTY, capabilities, event loop, rendering
  └─ Window    → rectangular drawing surface (value type, copy freely)
       └─ Cell → single character cell with grapheme + style + link
```

**Double-buffered rendering**: only changed cells are written to the terminal. Wrapped in synchronized output (mode 2026) to prevent tearing.

**Capability detection**: sends queries on init, waits for DA1 response as sentinel. Detected features are enabled automatically.

## Terminal

```go
term, err := gaxis.New(opts...)   // open TTY, configure
term.Init(ctx)                     // detect capabilities, start event loop
term.Close()                       // restore terminal state

term.Window()                      // root window (full screen)
term.Render()                      // flush changes to terminal
term.Refresh()                     // force full redraw next render
term.Resize(size)                  // update buffers after resize
term.Size()                        // current terminal dimensions
term.Events()                      // <-chan Event (buffered, cap 256)
```

### Options

```go
gaxis.WithAltScreen(true)          // use alternate screen buffer
gaxis.WithMouseMode(true)          // enable mouse events
gaxis.WithBracketedPaste(true)     // enable bracketed paste
gaxis.WithKittyKeyboard(flags)     // kitty keyboard protocol flags
gaxis.WithClipboard(true)          // enable OSC 52 clipboard
gaxis.WithQueryTimeout(d)          // fallback timeout for cap detection
```

## Window

Windows are value types. Create child windows for layout:

```go
win := term.Window()
win.Clear()
win.Fill(cell)
win.SetCell(x, y, cell)
win.GetCell(x, y)
win.Print(segments, opts...)
win.Printf(style, format, args...)
win.Scroll(n)
win.ShowCursor(x, y)
win.HideCursor()
win.StringWidth(s)
```

### Child Windows & Borders

```go
child := win.Child(gaxis.ChildOpts{
    X: 5, Y: 2,
    Width: 30, Height: 10,
    Border: gaxis.Border{
        Where:  gaxis.BorderAll,
        Style:  gaxis.Style{Fg: gaxis.RGB(80, 80, 200)},
        Glyphs: gaxis.RoundedBorder, // or SquareBorder, CustomBorder(...)
    },
})
```

### Print Options

```go
win.Print(segments, gaxis.AtRow(2), gaxis.AtCol(5), gaxis.Wrap(gaxis.WrapWord))
win.Print(segments, gaxis.DryRun()) // measure without drawing
```

Wrap modes: `WrapGrapheme`, `WrapWord`, `NoWrap`.

## Colors

```go
gaxis.Default()          // terminal default
gaxis.Indexed(idx)       // 256-color palette
gaxis.RGB(r, g, b)       // 24-bit true color
gaxis.Hex(0xFF8800)      // hex RGB
```

## Style

```go
gaxis.Style{
    Fg:            gaxis.RGB(255, 255, 255),
    Bg:            gaxis.RGB(0, 0, 0),
    Ul:            gaxis.RGB(255, 0, 0),  // underline color
    Underline:     gaxis.CurlyUnderline,
    Bold:          true,
    Italic:        true,
    Dim:           true,
    Blink:         true,
    Reverse:       true,
    Invisible:     true,
    Strikethrough: true,
}
```

## Events

```go
for ev := range term.Events() {
    switch e := ev.(type) {
    case gaxis.EventKey:
        // e.Key, e.Release
    case gaxis.EventMouse:
        // e.Mouse.Col, e.Mouse.Row, e.Mouse.Button, e.Mouse.Action
    case gaxis.EventResize:
        term.Resize(e.Size)
    case gaxis.EventFocus:
        // e.In
    case gaxis.EventPaste:
        // e.Text
    case gaxis.EventColorScheme:
        // e.Scheme (Dark/Light)
    }
}
```

## Key Matching

Uses the same 3-rule matching as libvaxis (exact, text, shifted codepoint):

```go
if key.Matches('q', 0) { ... }
if key.Matches('s', gaxis.ModCtrl) { ... }
if key.Matches(gaxis.KeyUp, gaxis.ModShift) { ... }
if key.MatchAny([]rune{'j', gaxis.KeyDown}, 0) { ... }
```

Modifier flags: `ModShift`, `ModAlt`, `ModCtrl`, `ModSuper`, `ModHyper`, `ModMeta`.

## Widgets

### TextInput

```go
input := gaxis.NewTextInput()
input.SetStyle(style)
input.HandleEvent(ev)     // returns true if consumed
input.Draw(win)
input.Text()              // current text
input.SetText("hello")
```

Supports backspace, delete, left/right, home/end, Ctrl+K (kill to end), Ctrl+U (kill to start).

### Table

```go
tbl := &gaxis.Table{
    Headers:     []string{"Name", "Age", "City"},
    Rows:        [][]string{{"Alice", "30", "NYC"}, ...},
    HeaderStyle: gaxis.Style{Bold: true},
    Selected:    0, // -1 for no selection
}
tbl.Draw(win)
```

### ScrollView

```go
sv := &gaxis.ScrollView{
    ContentHeight: 200,
    OffsetY:       scrollPos,
}
sv.Draw(win, func(vw gaxis.Window) {
    // draw into virtual window (may be larger than visible)
})
```

### Scrollbar

```go
sb := &gaxis.Scrollbar{Total: 100, Visible: 20, Offset: offset}
sb.Draw(win) // typically a 1-column wide window
```

## Images (Kitty Graphics)

```go
if term.Caps.KittyGraphics {
    img, _ := term.TransmitImage(rgbaPixels, width, height, "rgba")
    defer term.FreeImage(img)

    cols, rows := img.CellSize(win)
    imgWin := win.Child(gaxis.ChildOpts{Width: cols, Height: rows})
    img.Draw(imgWin, gaxis.DrawImageOpts{Scale: gaxis.ScaleContain})
}
```

Formats: `"rgba"`, `"rgb"`, `"png"`.

## Other Features

```go
term.SetTitle("My App")
term.Notify("title", "body")
term.CopyToClipboard("text")
term.RequestClipboard()
term.SetFgColor([3]uint8{...})
term.SetBgColor([3]uint8{...})
term.SetMouseShape(gaxis.MousePointer)
term.SubscribeColorScheme()
term.TranslateMouse(m)             // pixel coords → cell coords
```

## Capabilities

After `Init()`, check `term.Caps`:

```go
term.Caps.KittyKeyboard   // kitty keyboard protocol
term.Caps.KittyGraphics   // kitty graphics protocol
term.Caps.RGB             // 24-bit color
term.Caps.Unicode         // Unicode core (mode 2027)
term.Caps.SGRPixels       // pixel-precision mouse
term.Caps.ColorScheme     // dark/light mode detection
```

## Panic Safety

```go
func main() {
    defer gaxis.Recover() // restores terminal on panic or SIGINT/SIGTERM
    // ...
}
```

## Width Calculation

```go
gaxis.StringWidth("hello 世界", gaxis.WidthWcwidth)  // per-codepoint
gaxis.StringWidth("hello 世界", gaxis.WidthUnicode)  // UAX #29 grapheme clusters
gaxis.StringWidth("👨‍👩‍👧", gaxis.WidthNoZWJ)         // split on ZWJ
```

## Examples

```
go run ./cmd/table       # interactive data table
go run ./cmd/textinput   # bordered text input
go run ./cmd/counter     # click counter button
go run ./cmd/scroll      # scrollable text with word wrap
go run ./cmd/splitview   # resizable split pane
go run ./cmd/listview    # selectable list with scrollbar
go run ./cmd/textview    # appending text view
go run ./cmd/image       # kitty graphics display
```

## Requirements

- Go 1.21+
- Unix terminal (Linux, macOS, BSDs)
- Best experience with kitty, WezTerm, Ghostty, or foot

## General info

* Version: 0.0.1
* License: The Unlicense
