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

	// Split position (columns for left pane)
	splitCol := 0 // 0 means auto (50%)
	leftText := "This is the left pane.\n\nYou can resize the split with h/l or ←/→."
	rightText := "This is the right pane.\n\nPress q or Ctrl+C to quit."

	render := func() {
		win := term.Window()
		win.Clear()
		w, h := win.Width(), win.Height()

		split := splitCol
		if split <= 0 || split >= w-1 {
			split = w / 2
		}

		// Left pane
		leftWin := win.Child(gaxis.ChildOpts{Width: split - 1, Height: h})
		leftWin.Fill(gaxis.Cell{Grapheme: " ", Width: 1, Style: gaxis.Style{Bg: gaxis.RGB(16, 16, 32)}})
		leftWin.Print([]gaxis.Segment{{
			Text:  leftText,
			Style: gaxis.Style{Fg: gaxis.RGB(200, 200, 255), Bg: gaxis.RGB(16, 16, 32)},
		}}, gaxis.Wrap(gaxis.WrapWord))

		// Divider
		divStyle := gaxis.Style{Fg: gaxis.RGB(80, 80, 120)}
		for row := range h {
			win.SetCell(split-1, row, gaxis.Cell{Grapheme: "│", Width: 1, Style: divStyle})
		}

		// Right pane
		rightWin := win.Child(gaxis.ChildOpts{X: split, Width: w - split, Height: h})
		rightWin.Fill(gaxis.Cell{Grapheme: " ", Width: 1, Style: gaxis.Style{Bg: gaxis.RGB(32, 16, 16)}})
		rightWin.Print([]gaxis.Segment{{
			Text:  rightText,
			Style: gaxis.Style{Fg: gaxis.RGB(255, 200, 200), Bg: gaxis.RGB(32, 16, 16)},
		}}, gaxis.Wrap(gaxis.WrapWord))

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
			w := term.Size().Cols
			if splitCol <= 0 {
				splitCol = w / 2
			}
			switch {
			case k.Matches('q', 0), k.Matches('c', gaxis.ModCtrl):
				return
			case k.Matches(gaxis.KeyLeft, 0), k.Matches('h', 0):
				if splitCol > 3 {
					splitCol--
				}
			case k.Matches(gaxis.KeyRight, 0), k.Matches('l', 0):
				if splitCol < w-3 {
					splitCol++
				}
			case k.Matches('=', 0):
				splitCol = w / 2
			}
		case gaxis.EventResize:
			term.Resize(e.Size)
			splitCol = 0 // reset to 50%
		}
		render()
	}
}
