package main

import (
	"context"
	"fmt"
	"os"

	"github.com/vmaxer/gaxis"
)

func main() {
	defer gaxis.Recover()

	term, err := gaxis.New(gaxis.WithAltScreen(true))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer term.Close()

	if err := term.Init(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "init: %v\n", err)
		os.Exit(1)
	}

	lines := []string{"Press Enter to add a line, ↑/↓ to scroll, q to quit."}
	counter := 0
	offset := 0
	followTail := true // auto-scroll when at bottom

	render := func() {
		win := term.Window()
		win.Clear()
		h := win.Height()
		w := win.Width()

		visH := max(h-1, 1)

		// Auto-scroll to bottom only if following tail
		if followTail && len(lines) > visH {
			offset = len(lines) - visH
		}
		// Clamp offset
		maxOffset := max(len(lines)-visH, 0)
		if offset > maxOffset {
			offset = maxOffset
		}
		if offset < 0 {
			offset = 0
		}

		for vi := 0; vi < visH && offset+vi < len(lines); vi++ {
			line := lines[offset+vi]
			for col, r := range line {
				if col >= w {
					break
				}
				win.SetCell(col, vi, gaxis.Cell{
					Grapheme: string(r), Width: 1,
					Style: gaxis.Style{Fg: gaxis.RGB(200, 200, 200)},
				})
			}
		}

		// Status
		statusWin := win.Child(gaxis.ChildOpts{Y: h - 1, Height: 1})
		statusWin.Fill(gaxis.Cell{Grapheme: " ", Width: 1, Style: gaxis.Style{Bg: gaxis.RGB(32, 32, 48)}})
		statusWin.Printf(gaxis.Style{Fg: gaxis.RGB(180, 180, 180), Bg: gaxis.RGB(32, 32, 48)},
			" Lines: %d | Offset: %d", len(lines), offset)

		term.Render()
	}

	render()

	for ev := range term.Events() {
		switch e := ev.(type) {
		case gaxis.EventKey:
			if e.Release {
				continue
			}
			k := e.Key
			switch {
			case k.Matches('q', 0), k.Matches('c', gaxis.ModCtrl):
				return
			case k.Matches(gaxis.KeyEnter, 0):
				counter++
				lines = append(lines, fmt.Sprintf("Line %d", counter))
			case k.Matches(gaxis.KeyUp, 0), k.Matches('k', 0):
				followTail = false
				if offset > 0 {
					offset--
				}
			case k.Matches(gaxis.KeyDown, 0), k.Matches('j', 0):
				if offset < len(lines)-1 {
					offset++
				}
				// Re-enable follow if scrolled to bottom
				size := term.Size()
				visH := size.Rows - 1
				if offset >= len(lines)-visH {
					followTail = true
				}
			case k.Matches(gaxis.KeyPageUp, 0):
				offset -= 10
				if offset < 0 {
					offset = 0
				}
				followTail = false
			case k.Matches(gaxis.KeyPageDown, 0):
				offset += 10
				if offset >= len(lines) {
					offset = len(lines) - 1
				}
				size := term.Size()
				visH := size.Rows - 1
				if offset >= len(lines)-visH {
					followTail = true
				}
			case k.Matches(gaxis.KeyEnd, 0), k.Matches('G', 0):
				followTail = true
			case k.Matches(gaxis.KeyHome, 0), k.Matches('g', 0):
				offset = 0
				followTail = false
			}
		case gaxis.EventResize:
			term.Resize(e.Size)
		}
		render()
	}
}
