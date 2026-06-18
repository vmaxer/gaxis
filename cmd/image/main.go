package main

import (
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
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

	if !term.Caps.KittyGraphics {
		term.Close()
		fmt.Println("This example requires kitty graphics protocol support.")
		fmt.Println("Try running in kitty, WezTerm, or another compatible terminal.")
		os.Exit(1)
	}

	// Load image from file argument, or generate a test gradient
	var pixels []byte
	var imgW, imgH int
	var imgFormat string

	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			term.Close()
			fmt.Fprintf(os.Stderr, "open: %v\n", err)
			os.Exit(1)
		}
		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			term.Close()
			fmt.Fprintf(os.Stderr, "decode: %v\n", err)
			os.Exit(1)
		}
		bounds := img.Bounds()
		imgW = bounds.Dx()
		imgH = bounds.Dy()
		imgFormat = "rgba"
		pixels = make([]byte, imgW*imgH*4)
		for y := range imgH {
			for x := range imgW {
				r, g, b, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
				i := (y*imgW + x) * 4
				pixels[i] = byte(r >> 8)
				pixels[i+1] = byte(g >> 8)
				pixels[i+2] = byte(b >> 8)
				pixels[i+3] = byte(a >> 8)
			}
		}
	} else {
		// Generate gradient test image
		imgW, imgH = 64, 64
		imgFormat = "rgba"
		pixels = make([]byte, imgW*imgH*4)
		for y := range imgH {
			for x := range imgW {
				i := (y*imgW + x) * 4
				pixels[i] = byte(x * 4)
				pixels[i+1] = byte(y * 4)
				pixels[i+2] = 128
				pixels[i+3] = 255
			}
		}
	}

	img, err := term.TransmitImage(pixels, imgW, imgH, imgFormat)
	if err != nil {
		term.Close()
		fmt.Fprintf(os.Stderr, "transmit: %v\n", err)
		os.Exit(1)
	}
	defer term.FreeImage(img)

	offsetY := 0

	render := func() {
		win := term.Window()
		win.Clear()

		// Center the image
		cols, rows := img.CellSize(win)
		if cols == 0 || rows == 0 {
			// Fallback: estimate from terminal size
			cols = win.Width() / 2
			rows = win.Height() / 2
			if cols < 1 {
				cols = 1
			}
			if rows < 1 {
				rows = 1
			}
		}
		x := (win.Width() - cols) / 2
		y := (win.Height()-rows)/2 + offsetY
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		if y+rows > win.Height() {
			y = win.Height() - rows
		}

		imgWin := win.Child(gaxis.ChildOpts{X: x, Y: y, Width: cols, Height: rows})
		img.Draw(imgWin, gaxis.DrawImageOpts{
			Size: &[2]int{cols, rows},
		})

		// Title
		win.Printf(gaxis.Style{Fg: gaxis.RGB(200, 200, 200)},
			"Image Demo — j/k to move, q to quit")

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
			case k.Matches('j', 0), k.Matches(gaxis.KeyDown, 0):
				offsetY++
			case k.Matches('k', 0), k.Matches(gaxis.KeyUp, 0):
				offsetY--
			case k.Matches('l', gaxis.ModCtrl):
				term.Refresh()
			}
		case gaxis.EventResize:
			term.Resize(e.Size)
		}
		render()
	}
}
