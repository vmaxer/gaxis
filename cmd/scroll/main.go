package main

import (
	"context"
	"fmt"
	"os"

	"github.com/vmaxer/gaxis"
)

var paragraphs = []string{
	"    Lorem ipsum dolor sit amet, consectetur adipiscing elit. Nunc sit amet nunc porta, commodo tellus eu, blandit lectus. Aliquam dignissim rhoncus mi eu ultrices.",
	"    Vivamus elit massa, commodo in laoreet nec, scelerisque ac orci. Donec nec ante sit amet nisi ullamcorper dictum quis non enim. Proin ante libero.",
	"    Cras interdum mattis elit non varius. In condimentum velit a tellus sollicitudin interdum. Etiam pulvinar semper ex, eget congue ante tristique ut.",
	"    Morbi facilisis libero nec viverra imperdiet. Ut dictum faucibus bibendum. Vestibulum ut nisl eu magna sollicitudin elementum vel eu ante.",
	"    Nullam vitae euismod mauris, eu gravida dolor. Nunc vel urna laoreet justo faucibus tempus. Vestibulum tincidunt sagittis metus ac dignissim.",
	"    Nullam auctor lobortis libero non viverra. Mauris a imperdiet eros, a luctus est. Integer pellentesque eros et metus rhoncus egestas.",
	"    Proin rhoncus tincidunt congue. Curabitur pretium mauris eu erat iaculis semper. Vestibulum augue tortor, vehicula id maximus at, semper eu leo.",
	"    Duis rutrum orci sit amet dui imperdiet porta. In pulvinar imperdiet enim nec tristique. Etiam egestas pulvinar arcu, viverra mollis ipsum.",
	"    Etiam lacinia ornare mauris, ut lacinia elit sollicitudin non. Morbi cursus dictum enim, et vulputate mi sollicitudin vel. Fusce rutrum augue justo.",
	"    Mauris nisi tortor, auctor venenatis turpis a, finibus condimentum lectus. Donec id velit odio. Curabitur ac varius lorem.",
}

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

	// Build content: 10 repetitions of paragraphs
	var lines []string
	for rep := range 10 {
		for i, p := range paragraphs {
			lines = append(lines, fmt.Sprintf("%4d  %s", rep*len(paragraphs)+i, p))
		}
	}

	offset := 0
	wrapMode := true

	render := func() {
		win := term.Window()
		win.Clear()
		h := win.Height()
		w := win.Width()

		row := 0
		for i := offset; i < len(lines) && row < h-1; i++ {
			line := lines[i]
			if wrapMode {
				for len(line) > 0 && row < h-1 {
					end := min(w, len(line))
					chunk := line[:end]
					for col, r := range chunk {
						if col >= w {
							break
						}
						win.SetCell(col, row, gaxis.Cell{
							Grapheme: string(r), Width: 1,
							Style: gaxis.Style{Fg: gaxis.RGB(200, 200, 200)},
						})
					}
					line = line[end:]
					row++
				}
			} else {
				if len(line) > w {
					line = line[:w]
				}
				for col, r := range line {
					win.SetCell(col, row, gaxis.Cell{
						Grapheme: string(r), Width: 1,
						Style: gaxis.Style{Fg: gaxis.RGB(200, 200, 200)},
					})
				}
				row++
			}
		}

		// Status bar
		status := fmt.Sprintf(" Line %d/%d | Wrap: %v | j/k scroll, w toggle wrap, q quit",
			offset+1, len(lines), wrapMode)
		statusWin := win.Child(gaxis.ChildOpts{Y: h - 1, Height: 1})
		statusWin.Fill(gaxis.Cell{Grapheme: " ", Width: 1, Style: gaxis.Style{Bg: gaxis.RGB(32, 32, 48)}})
		for i, r := range status {
			if i >= w {
				break
			}
			statusWin.SetCell(i, 0, gaxis.Cell{
				Grapheme: string(r), Width: 1,
				Style: gaxis.Style{Fg: gaxis.RGB(180, 180, 180), Bg: gaxis.RGB(32, 32, 48)},
			})
		}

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
				if offset > 0 {
					offset--
				}
			case k.Matches(gaxis.KeyDown, 0), k.Matches('j', 0):
				maxOff := max(len(lines)-(term.Size().Rows-1), 0)
				if offset < maxOff {
					offset++
				}
			case k.Matches(gaxis.KeyPageUp, 0):
				offset -= 20
				if offset < 0 {
					offset = 0
				}
			case k.Matches(gaxis.KeyPageDown, 0):
				offset += 20
				maxOff := max(len(lines)-(term.Size().Rows-1), 0)
				if offset > maxOff {
					offset = maxOff
				}
			case k.Matches('w', 0):
				wrapMode = !wrapMode
			case k.Matches('g', 0):
				offset = 0
			case k.Matches('G', 0):
				h := term.Size().Rows - 1
				offset = max(len(lines)-h, 0)
			}
		case gaxis.EventResize:
			term.Resize(e.Size)
		}
		render()
	}
}
