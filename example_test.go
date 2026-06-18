package gaxis_test

import (
	"fmt"

	"github.com/vmaxer/gaxis"
)

func Example_colorCreation() {
	// Value-type color constructors
	red := gaxis.RGB(255, 0, 0)
	blue := gaxis.Indexed(12)
	_ = gaxis.Default()
	fmt.Printf("red=%v blue=%v\n", red, blue)
}

func Example_keyMatching() {
	k := gaxis.Key{Code: 'q', Mod: gaxis.ModCtrl}
	if k.Matches('q', gaxis.ModCtrl) {
		fmt.Println("Ctrl+Q pressed")
	}
	// Output: Ctrl+Q pressed
}

func Example_stringWidth() {
	w := gaxis.StringWidth("hello", gaxis.WidthWcwidth)
	fmt.Printf("width=%d\n", w)
	// Output: width=5
}
