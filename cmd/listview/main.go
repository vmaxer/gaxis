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

	n := 80
	items := make([]string, n)
	for i := range items {
		items[i] = fmt.Sprintf("List Item %d of %d", i+1, n)
	}

	selected := 0
	scrollOffset := 0

	render := func() {
		win := term.Window()
		win.Clear()
		w, h := win.Width(), win.Height()

		visH := h - 1 // leave room for status bar
		if scrollOffset > selected {
			scrollOffset = selected
		}
		if selected >= scrollOffset+visH {
			scrollOffset = selected - visH + 1
		}

		for vi := 0; vi < visH && scrollOffset+vi < len(items); vi++ {
			idx := scrollOffset + vi
			item := items[idx]
			style := gaxis.Style{Fg: gaxis.RGB(200, 200, 200)}
			if idx == selected {
				style.Bg = gaxis.RGB(64, 64, 128)
				style.Bold = true
			}
			// Fill row bg
			for col := range w {
				win.SetCell(col, vi, gaxis.Cell{Grapheme: " ", Width: 1, Style: style})
			}
			prefix := "  "
			if idx == selected {
				prefix = "▸ "
			}
			display := prefix + item
			for col, r := range display {
				if col >= w {
					break
				}
				win.SetCell(col, vi, gaxis.Cell{
					Grapheme: string(r), Width: 1, Style: style,
				})
			}
		}

		// Scrollbar
		if len(items) > visH {
			sb := &gaxis.Scrollbar{
				Total:   len(items),
				Visible: visH,
				Offset:  scrollOffset,
				Style:   gaxis.Style{Fg: gaxis.RGB(80, 80, 160)},
			}
			sbWin := win.Child(gaxis.ChildOpts{X: w - 1, Width: 1, Height: visH})
			sb.Draw(sbWin)
		}

		// Status
		statusWin := win.Child(gaxis.ChildOpts{Y: h - 1, Height: 1})
		statusWin.Fill(gaxis.Cell{Grapheme: " ", Width: 1, Style: gaxis.Style{Bg: gaxis.RGB(32, 32, 48)}})
		statusWin.Printf(gaxis.Style{Fg: gaxis.RGB(180, 180, 180), Bg: gaxis.RGB(32, 32, 48)},
			" %d/%d | ↑↓/j/k navigate, q quit", selected+1, len(items))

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
			case k.Matches(gaxis.KeyUp, 0), k.Matches('k', 0):
				if selected > 0 {
					selected--
				}
			case k.Matches(gaxis.KeyDown, 0), k.Matches('j', 0):
				if selected < len(items)-1 {
					selected++
				}
			case k.Matches(gaxis.KeyPageUp, 0):
				selected -= 10
				if selected < 0 {
					selected = 0
				}
			case k.Matches(gaxis.KeyPageDown, 0):
				selected += 10
				if selected >= len(items) {
					selected = len(items) - 1
				}
			case k.Matches('g', 0):
				selected = 0
			case k.Matches('G', 0):
				selected = len(items) - 1
			}
		case gaxis.EventResize:
			term.Resize(e.Size)
		}
		render()
	}
}
