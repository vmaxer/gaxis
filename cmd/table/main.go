package main

import (
	"context"
	"fmt"
	"os"

	"github.com/vmaxer/gaxis"
)

type user struct {
	First, Last, Username, Email, Phone string
}

var users = []user{
	{"Nancy", "Dudley", "angela73", "brian47@rodriguez.biz", ""},
	{"Emily", "Thornton", "mrogers", "", "(558)888-8604x094"},
	{"Kyle", "Huff", "xsmith", "", "301.127.0801x12398"},
	{"Christine", "Dodson", "amandabradley", "cheryl21@sullivan.com", ""},
	{"Nathaniel", "Kennedy", "nrobinson", "", ""},
	{"Laura", "Leon", "dawnjones", "fjenkins@patel.com", "1833013180"},
	{"Patrick", "Landry", "michaelhutchinson", "daniel17@medina-wallace.net", "+1-634-486-6444x964"},
	{"Tammy", "Hall", "jamessmith", "", "(926)810-3385x22059"},
	{"Stephanie", "Anderson", "wgillespie", "campbelljaime@yahoo.com", ""},
	{"Jennifer", "Williams", "shawn60", "", "611-385-4771x97523"},
	{"Elizabeth", "Ortiz", "jennifer76", "johnbradley@delgado.info", ""},
	{"Stacy", "Mays", "scottgonzalez", "kramermatthew@gmail.com", ""},
	{"Jennifer", "Smith", "joseph75", "masseyalexander@hill-moore.net", ""},
	{"Gary", "Hammond", "brittany26", "", ""},
	{"Lisa", "Johnson", "tina28", "", "850-606-2978x1081"},
	{"Zachary", "Hopkins", "vargasmichael", "", ""},
	{"Joshua", "Kidd", "ghanna", "jbrown@yahoo.com", ""},
	{"Dawn", "Jones", "alisonlindsey", "", ""},
	{"Monica", "Berry", "barbara40", "michael00@hotmail.com", "(295)346-6453x343"},
	{"Shannon", "Roberts", "krystal37", "", "980-920-9386x454"},
	{"Thomas", "Mitchell", "williamscorey", "richardduncan@roberts.com", ""},
	{"Nicole", "Shaffer", "rogerstroy", "", "(570)128-5662"},
	{"Edward", "Bennett", "andersonchristina", "", ""},
	{"Duane", "Howard", "pcarpenter", "griffithwayne@parker.net", ""},
	{"Mary", "Brown", "kimberlyfrost", "perezsara@anderson-andrews.net", ""},
	{"Pamela", "Sloan", "kvelez", "huynhlacey@moore-bell.biz", "001-359-125-1393x8716"},
	{"Timothy", "Charles", "anthony04", "morrissara@hawkins.info", "+1-619-369-9572"},
	{"Sydney", "Torres", "scott42", "asnyder@mitchell.net", ""},
	{"John", "Jones", "anthonymoore", "", "701.236.0571x99622"},
	{"Erik", "Johnson", "allisonsanders", "", ""},
	{"Donna", "Kirk", "laurie81", "", ""},
	{"Karina", "White", "uperez", "", ""},
	{"Jesse", "Schwartz", "ryan60", "latoyawilliams@gmail.com", ""},
	{"Cindy", "Romero", "christopher78", "faulknerchristina@gmail.com", "780.288.2319x583"},
	{"Tyler", "Sanders", "bennettjessica", "", "1966269423"},
	{"Pamela", "Carter", "zsnyder", "", "125-062-9130x58413"},
}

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

	ctx := context.Background()
	if err := term.Init(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "init: %v\n", err)
		os.Exit(1)
	}

	// Colors
	activeBg := gaxis.RGB(64, 128, 255)
	selectedBg := gaxis.RGB(32, 64, 255)
	headerBg := gaxis.RGB(32, 32, 48)
	rowBg1 := gaxis.RGB(8, 8, 8)
	rowBg2 := gaxis.RGB(16, 16, 16)

	headers := []string{"First", "Last", "Username", "Email", "Phone"}
	selectedRow := 0
	scrollOffset := 0

	render := func() {
		win := term.Window()
		win.Clear()
		w, h := win.Width(), win.Height()

		// Title bar
		titleH := 3
		titleWin := win.Child(gaxis.ChildOpts{Height: titleH})
		titleWin.Fill(gaxis.Cell{Grapheme: " ", Width: 1, Style: gaxis.Style{Bg: headerBg}})
		titleWin.Printf(gaxis.Style{Fg: activeBg, Bg: headerBg, Bold: true},
			"  Gaxis Table Demo — %d users  [↑/↓ navigate, q quit]", len(users))

		// Table area
		tableH := max(h-titleH-1, 1)
		tableWin := win.Child(gaxis.ChildOpts{Y: titleH, Height: tableH})

		// Calculate column widths
		cols := len(headers)
		colW := max(w/cols, 5)

		// Draw headers
		for ci, hdr := range headers {
			x := ci * colW
			for j, r := range hdr {
				if x+j >= w {
					break
				}
				tableWin.SetCell(x+j, 0, gaxis.Cell{
					Grapheme: string(r),
					Width:    1,
					Style:    gaxis.Style{Fg: gaxis.RGB(255, 255, 255), Bg: headerBg, Bold: true},
				})
			}
		}

		// Draw rows
		visibleRows := tableH - 1
		if scrollOffset > selectedRow {
			scrollOffset = selectedRow
		}
		if selectedRow >= scrollOffset+visibleRows {
			scrollOffset = selectedRow - visibleRows + 1
		}

		for vi := 0; vi < visibleRows && scrollOffset+vi < len(users); vi++ {
			ri := scrollOffset + vi
			u := users[ri]
			row := vi + 1
			fields := []string{u.First, u.Last, u.Username, u.Email, u.Phone}

			bg := rowBg1
			if ri%2 == 1 {
				bg = rowBg2
			}
			if ri == selectedRow {
				bg = selectedBg
			}
			style := gaxis.Style{Fg: gaxis.RGB(200, 200, 200), Bg: bg}

			// Fill row background
			for x := range w {
				tableWin.SetCell(x, row, gaxis.Cell{Grapheme: " ", Width: 1, Style: style})
			}

			for ci, field := range fields {
				if field == "" {
					field = "—"
				}
				x := ci * colW
				maxLen := colW - 1
				displayed := field
				if len(displayed) > maxLen {
					displayed = displayed[:maxLen-1] + "…"
				}
				for j, r := range displayed {
					if x+j >= w {
						break
					}
					tableWin.SetCell(x+j, row, gaxis.Cell{
						Grapheme: string(r),
						Width:    1,
						Style:    style,
					})
				}
			}
		}

		// Status bar
		statusWin := win.Child(gaxis.ChildOpts{Y: h - 1, Height: 1})
		statusWin.Fill(gaxis.Cell{Grapheme: " ", Width: 1, Style: gaxis.Style{Bg: headerBg}})
		statusWin.Printf(gaxis.Style{Fg: gaxis.RGB(180, 180, 180), Bg: headerBg},
			" Row %d/%d", selectedRow+1, len(users))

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
				if selectedRow > 0 {
					selectedRow--
				}
			case k.Matches(gaxis.KeyDown, 0), k.Matches('j', 0):
				if selectedRow < len(users)-1 {
					selectedRow++
				}
			case k.Matches(gaxis.KeyPageUp, 0):
				selectedRow -= 10
				if selectedRow < 0 {
					selectedRow = 0
				}
			case k.Matches(gaxis.KeyPageDown, 0):
				selectedRow += 10
				if selectedRow >= len(users) {
					selectedRow = len(users) - 1
				}
			case k.Matches('g', 0):
				selectedRow = 0
			case k.Matches('G', 0):
				selectedRow = len(users) - 1
			case k.Matches('l', gaxis.ModCtrl):
				term.Refresh()
			}
		case gaxis.EventResize:
			term.Resize(e.Size)
		}
		render()
	}
}
