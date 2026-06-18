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

	count := 0
	label := "Click me! (press Enter)"

	render := func() {
		win := term.Window()
		win.Clear()
		w, h := win.Width(), win.Height()

		// Centered button
		btnW := len(label) + 4
		btnH := 3
		x := w/2 - btnW/2
		y := h/2 - btnH/2

		btnWin := win.Child(gaxis.ChildOpts{
			X: x, Y: y,
			Width: btnW, Height: btnH,
			Border: gaxis.Border{
				Where:  gaxis.BorderAll,
				Style:  gaxis.Style{Fg: gaxis.RGB(100, 200, 100)},
				Glyphs: gaxis.RoundedBorder,
			},
		})
		btnWin.Printf(gaxis.Style{Bold: true}, " %s ", label)

		// Status
		win.Child(gaxis.ChildOpts{Y: h - 1, Height: 1}).Printf(
			gaxis.Style{Fg: gaxis.RGB(128, 128, 128)},
			" Press Enter to click, q to quit")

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
				count++
				label = fmt.Sprintf("Clicks: %d", count)
			}
		case gaxis.EventResize:
			term.Resize(e.Size)
		}
		render()
	}
}
