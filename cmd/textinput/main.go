package main

import (
	"context"
	"fmt"
	"os"

	"github.com/vmaxer/gaxis"
)

func main() {
	defer gaxis.Recover()

	term, err := gaxis.New(
		gaxis.WithAltScreen(true),
		gaxis.WithMouseMode(true),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer term.Close()

	if err := term.Init(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "init: %v\n", err)
		os.Exit(1)
	}

	colorIdx := uint8(0)
	input := gaxis.NewTextInput()

	render := func() {
		win := term.Window()
		win.Clear()
		w, h := win.Width(), win.Height()

		// Centered bordered text input
		boxW, boxH := 40, 3
		x := w/2 - boxW/2
		y := h/2 - boxH/2
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}

		child := win.Child(gaxis.ChildOpts{
			X: x, Y: y,
			Width: boxW, Height: boxH,
			Border: gaxis.Border{
				Where:  gaxis.BorderAll,
				Style:  gaxis.Style{Fg: gaxis.Indexed(colorIdx)},
				Glyphs: gaxis.RoundedBorder,
			},
		})

		input.Draw(child)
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
			case k.Matches('c', gaxis.ModCtrl):
				return
			case k.Matches('l', gaxis.ModCtrl):
				term.Refresh()
			case k.Matches(gaxis.KeyEnter, 0):
				input.SetText("")
			default:
				input.HandleEvent(ev)
			}
			colorIdx++
		case gaxis.EventResize:
			term.Resize(e.Size)
		}
		render()
	}
}
