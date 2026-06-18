package gaxis

// ParseResult is the output of the parser.
type ParseResult struct {
	Event Event
	N     int // bytes consumed
}

// parser converts raw terminal input bytes into Events.
type parser struct{}

// parse attempts to parse one event from input. Returns the event (possibly nil)
// and the number of bytes consumed.
func (p *parser) parse(input []byte) ParseResult {
	if len(input) == 0 {
		return ParseResult{}
	}

	// ESC sequences
	if input[0] == 0x1b && len(input) > 1 {
		switch input[1] {
		case '[':
			return p.parseCSI(input)
		case ']':
			return p.parseOSC(input)
		case 'O':
			return p.parseSS3(input)
		case '_':
			return p.parseAPC(input)
		default:
			// Alt + key
			return ParseResult{
				Event: EventKey{Key: Key{Code: rune(input[1]), Mod: ModAlt}},
				N:     2,
			}
		}
	}

	return p.parseGround(input)
}

func (p *parser) parseGround(input []byte) ParseResult {
	b := input[0]

	// Single-byte control characters
	switch b {
	case 0x1b:
		// Lone escape (no following byte or end of input)
		return ParseResult{
			Event: EventKey{Key: Key{Code: KeyEscape}},
			N:     1,
		}
	case 0x00: // Ctrl+Space or Ctrl+@
		return ParseResult{
			Event: EventKey{Key: Key{Code: KeySpace, Mod: ModCtrl}},
			N:     1,
		}
	case 0x08: // Ctrl+H or Backspace
		return ParseResult{
			Event: EventKey{Key: Key{Code: KeyBackspace}},
			N:     1,
		}
	case 0x09:
		return ParseResult{
			Event: EventKey{Key: Key{Code: KeyTab}},
			N:     1,
		}
	case 0x0d:
		return ParseResult{
			Event: EventKey{Key: Key{Code: KeyEnter}},
			N:     1,
		}
	case 0x7f:
		return ParseResult{
			Event: EventKey{Key: Key{Code: KeyBackspace}},
			N:     1,
		}
	}

	// Ctrl+A through Ctrl+Z
	if b >= 1 && b <= 26 {
		return ParseResult{
			Event: EventKey{Key: Key{Code: rune('a' + b - 1), Mod: ModCtrl}},
			N:     1,
		}
	}

	// UTF-8 character
	r, size := decodeRune(input)
	if size == 0 {
		return ParseResult{N: 1} // invalid byte, skip
	}
	text := string(input[:size])
	return ParseResult{
		Event: EventKey{Key: Key{Code: r, Text: text}},
		N:     size,
	}
}

func (p *parser) parseCSI(input []byte) ParseResult {
	// Minimum: ESC [ <something>
	if len(input) < 3 {
		return ParseResult{} // incomplete
	}

	// Find the final byte (0x40-0x7e)
	end := 2
	for end < len(input) {
		if input[end] >= 0x40 && input[end] <= 0x7e {
			break
		}
		end++
	}
	if end >= len(input) {
		return ParseResult{} // incomplete sequence
	}

	seq := input[2:end]
	final := input[end]
	n := end + 1

	switch final {
	case 'u': // kitty keyboard protocol or capability query response
		if len(seq) > 0 && seq[0] == '?' {
			return ParseResult{Event: EventCap{Cap: CapKittyKeyboard}, N: n}
		}
		return p.parseKittyKey(seq, n)
	case '~': // legacy special keys
		return p.parseTilde(seq, n)
	case 'A':
		return p.parseArrow(KeyUp, seq, n)
	case 'B':
		return p.parseArrow(KeyDown, seq, n)
	case 'C':
		return p.parseArrow(KeyRight, seq, n)
	case 'D':
		return p.parseArrow(KeyLeft, seq, n)
	case 'H':
		return p.parseArrow(KeyHome, seq, n)
	case 'F':
		return p.parseArrow(KeyEnd, seq, n)
	case 'P':
		return p.parseArrow(KeyF1, seq, n)
	case 'Q':
		return p.parseArrow(KeyF2, seq, n)
	case 'R':
		// Could be cursor position report or F3
		return p.parseCPR(seq, n)
	case 'S':
		return p.parseArrow(KeyF4, seq, n)
	case 'M', 'm': // SGR mouse
		return p.parseSGRMouse(seq, final, n)
	case 'c': // Primary Device Attributes response (CSI ? Pm c)
		if len(seq) > 0 && seq[0] == '?' {
			return ParseResult{Event: EventCap{Cap: CapDA1}, N: n}
		}
		return ParseResult{N: n}
	case 'I': // focus in
		return ParseResult{Event: EventFocus{In: true}, N: n}
	case 'O': // focus out
		return ParseResult{Event: EventFocus{In: false}, N: n}
	case 'n': // device status report response or color scheme
		return p.parseDSR(seq, n)
	case 'y': // DECRPM response (CSI ? Ps ; Pm $ y)
		return p.parseDECRPM(seq, n)
	}

	// Unknown CSI - consume it
	return ParseResult{N: n}
}

func (p *parser) parseKittyKey(seq []byte, n int) ParseResult {
	// Format: codepoint;modifiers:event_type u
	// or: codepoint u
	parts := splitSemicolon(seq)
	if len(parts) == 0 {
		return ParseResult{N: n}
	}

	cp := parseNum(parts[0])
	var mods Mod
	release := false
	var shifted rune
	var text string

	if len(parts) >= 2 {
		// modifiers[:event_type]
		modParts := splitColon(parts[1])
		if len(modParts) >= 1 {
			m := parseNum(modParts[0])
			if m > 0 {
				mods = kittyModToMod(m - 1)
			}
		}
		if len(modParts) >= 2 {
			evType := parseNum(modParts[1])
			if evType == 3 {
				release = true
			}
		}
	}

	if len(parts) >= 3 {
		// shifted codepoint or text
		shifted = rune(parseNum(parts[2]))
	}

	// Generate text from codepoint if printable
	if cp >= 32 && cp < 0x110000 && mods&(ModCtrl|ModAlt|ModSuper|ModHyper|ModMeta) == 0 {
		var buf [4]byte
		sz := encodeRune(buf[:], rune(cp))
		text = string(buf[:sz])
	}

	key := Key{
		Code:    rune(cp),
		Text:    text,
		Shifted: shifted,
		Mod:     mods,
	}
	return ParseResult{Event: EventKey{Key: key, Release: release}, N: n}
}

func (p *parser) parseTilde(seq []byte, n int) ParseResult {
	parts := splitSemicolon(seq)
	if len(parts) == 0 {
		return ParseResult{N: n}
	}
	num := parseNum(parts[0])
	var mods Mod
	if len(parts) >= 2 {
		m := parseNum(parts[1])
		if m > 0 {
			mods = kittyModToMod(m - 1)
		}
	}

	var code rune
	switch num {
	case 1:
		code = KeyHome
	case 2:
		code = KeyInsert
	case 3:
		code = KeyDelete
	case 4:
		code = KeyEnd
	case 5:
		code = KeyPageUp
	case 6:
		code = KeyPageDown
	case 7:
		code = KeyHome
	case 8:
		code = KeyEnd
	case 11:
		code = KeyF1
	case 12:
		code = KeyF2
	case 13:
		code = KeyF3
	case 14:
		code = KeyF4
	case 15:
		code = KeyF5
	case 17:
		code = KeyF6
	case 18:
		code = KeyF7
	case 19:
		code = KeyF8
	case 20:
		code = KeyF9
	case 21:
		code = KeyF10
	case 23:
		code = KeyF11
	case 24:
		code = KeyF12
	case 200:
		return ParseResult{Event: EventPasteToggle{Start: true}, N: n}
	case 201:
		return ParseResult{Event: EventPasteToggle{Start: false}, N: n}
	default:
		return ParseResult{N: n}
	}
	return ParseResult{Event: EventKey{Key: Key{Code: code, Mod: mods}}, N: n}
}

func (p *parser) parseArrow(code rune, seq []byte, n int) ParseResult {
	var mods Mod
	parts := splitSemicolon(seq)
	if len(parts) >= 2 {
		m := parseNum(parts[1])
		if m > 0 {
			mods = kittyModToMod(m - 1)
		}
	}
	return ParseResult{Event: EventKey{Key: Key{Code: code, Mod: mods}}, N: n}
}

func (p *parser) parseSGRMouse(seq []byte, final byte, n int) ParseResult {
	parts := splitSemicolon(seq)
	if len(parts) < 3 {
		return ParseResult{N: n}
	}
	btn := parseNum(parts[0])
	col := parseNum(parts[1]) - 1
	row := parseNum(parts[2]) - 1

	var action MouseAction
	if final == 'm' {
		action = MouseRelease
	} else if btn&32 != 0 {
		if btn&64 != 0 {
			action = MouseDrag
		} else {
			action = MouseMotion
		}
	} else {
		action = MousePress
	}

	var mods Mod
	if btn&4 != 0 {
		mods |= ModShift
	}
	if btn&8 != 0 {
		mods |= ModAlt
	}
	if btn&16 != 0 {
		mods |= ModCtrl
	}

	var button MouseButton
	lowBits := btn & 3
	highBits := btn & 192
	switch {
	case highBits == 64:
		button = MouseButton(64 + lowBits)
	case highBits == 128:
		button = MouseButton(128 + lowBits)
	default:
		switch lowBits {
		case 0:
			button = ButtonLeft
		case 1:
			button = ButtonMiddle
		case 2:
			button = ButtonRight
		case 3:
			button = ButtonNone
		}
	}

	mouse := Mouse{
		Col:    col,
		Row:    row,
		Button: button,
		Mod:    mods,
		Action: action,
	}
	return ParseResult{Event: EventMouse{Mouse: mouse}, N: n}
}

func (p *parser) parseCPR(seq []byte, n int) ParseResult {
	// Cursor position report: row;col
	// Also used as F3 in some encodings
	parts := splitSemicolon(seq)
	if len(parts) >= 2 {
		// This is a CPR - we consume it internally
		return ParseResult{N: n}
	}
	// Treat as F3
	return ParseResult{Event: EventKey{Key: Key{Code: KeyF3}}, N: n}
}

func (p *parser) parseDSR(seq []byte, n int) ParseResult {
	// Check for color scheme report (mode 997)
	s := string(seq)
	if len(s) > 0 && s[0] == '?' {
		parts := splitSemicolon(seq[1:])
		if len(parts) >= 2 {
			mode := parseNum(parts[0])
			val := parseNum(parts[1])
			if mode == 997 {
				scheme := Dark
				if val == 1 {
					scheme = Light
				}
				return ParseResult{Event: EventColorScheme{Scheme: scheme}, N: n}
			}
		}
	}
	return ParseResult{N: n}
}

func (p *parser) parseDECRPM(seq []byte, n int) ParseResult {
	// Format: ? Ps ; Pm $  (the $ and final 'y' are consumed, seq has content between [ and y)
	// seq looks like: "?1016;1$" or "?2027;2$"
	if len(seq) < 4 || seq[0] != '?' {
		return ParseResult{N: n}
	}
	// Strip leading ? and trailing $
	inner := seq[1:]
	if len(inner) > 0 && inner[len(inner)-1] == '$' {
		inner = inner[:len(inner)-1]
	}
	parts := splitSemicolon(inner)
	if len(parts) < 2 {
		return ParseResult{N: n}
	}
	ps := parseNum(parts[0])
	pm := parseNum(parts[1])
	// pm==0 or pm==4 means not recognized/not set
	if pm == 0 || pm == 4 {
		return ParseResult{N: n}
	}
	switch ps {
	case 1016:
		return ParseResult{Event: EventCap{Cap: CapSGRPixels}, N: n}
	case 2027:
		return ParseResult{Event: EventCap{Cap: CapUnicode}, N: n}
	case 2031:
		return ParseResult{Event: EventCap{Cap: CapColorSchemeUpdates}, N: n}
	}
	return ParseResult{N: n}
}

func (p *parser) parseOSC(input []byte) ParseResult {
	// Find ST (ESC \ or BEL)
	end := findST(input, 2)
	if end < 0 {
		return ParseResult{} // incomplete
	}
	// Extract payload (between ] and ST)
	payload := input[2:end]
	if len(payload) > 0 && payload[len(payload)-1] == '\\' && len(payload) > 1 && payload[len(payload)-2] == 0x1b {
		payload = payload[:len(payload)-2]
	} else if len(payload) > 0 && payload[len(payload)-1] == 0x07 {
		payload = payload[:len(payload)-1]
	}

	// Find the OSC number (before first ';')
	semi := -1
	for i, c := range payload {
		if c == ';' {
			semi = i
			break
		}
	}
	if semi < 0 {
		return ParseResult{N: end}
	}
	oscNum := parseNum(payload[:semi])
	data := payload[semi+1:]

	switch oscNum {
	case 10, 11, 12:
		// Color report: rgb:RRRR/GGGG/BBBB
		r, g, b, ok := parseRGBSpec(data)
		if !ok {
			return ParseResult{N: end}
		}
		var kind ColorKind
		switch oscNum {
		case 10:
			kind = ColorFg
		case 11:
			kind = ColorBg
		case 12:
			kind = ColorCursor
		}
		return ParseResult{
			Event: EventColorReport{Report: ColorReport{Kind: kind, Value: [3]uint8{r, g, b}}},
			N:     end,
		}
	case 52:
		// Clipboard response: c;<base64-data>
		if len(data) > 2 && data[0] == 'c' && data[1] == ';' {
			decoded, err := base64Decode(data[2:])
			if err == nil {
				return ParseResult{Event: EventPaste{Text: string(decoded)}, N: end}
			}
		}
		return ParseResult{N: end}
	}
	return ParseResult{N: end}
}

// parseRGBSpec parses "rgb:RRRR/GGGG/BBBB" or "rgb:RR/GG/BB" color specs.
func parseRGBSpec(data []byte) (r, g, b uint8, ok bool) {
	s := string(data)
	if len(s) < 4 {
		return 0, 0, 0, false
	}
	// Strip "rgb:" prefix
	if len(s) >= 4 && s[:4] == "rgb:" {
		s = s[4:]
	} else {
		return 0, 0, 0, false
	}
	// Split on '/'
	parts := [3]string{}
	idx := 0
	start := 0
	for i, c := range s {
		if c == '/' {
			if idx >= 2 {
				return 0, 0, 0, false
			}
			parts[idx] = s[start:i]
			idx++
			start = i + 1
		}
	}
	if idx != 2 {
		return 0, 0, 0, false
	}
	parts[2] = s[start:]

	// Parse each component — take the first 2 hex digits (high byte of 16-bit value)
	for i, p := range parts {
		if len(p) < 2 {
			return 0, 0, 0, false
		}
		v, err := parseHexByte(p[:2])
		if err != nil {
			return 0, 0, 0, false
		}
		switch i {
		case 0:
			r = v
		case 1:
			g = v
		case 2:
			b = v
		}
	}
	return r, g, b, true
}

// base64Decode decodes base64-encoded bytes.
func base64Decode(data []byte) ([]byte, error) {
	// Standard base64 decoding
	n := len(data)
	buf := make([]byte, n)
	written := 0
	acc := 0
	bits := 0
	for _, c := range data {
		var val int
		switch {
		case c >= 'A' && c <= 'Z':
			val = int(c - 'A')
		case c >= 'a' && c <= 'z':
			val = int(c-'a') + 26
		case c >= '0' && c <= '9':
			val = int(c-'0') + 52
		case c == '+':
			val = 62
		case c == '/':
			val = 63
		case c == '=':
			continue
		default:
			continue
		}
		acc = acc<<6 | val
		bits += 6
		if bits >= 8 {
			bits -= 8
			buf[written] = byte(acc >> bits)
			acc &= (1 << bits) - 1
			written++
		}
	}
	return buf[:written], nil
}

func (p *parser) parseSS3(input []byte) ParseResult {
	if len(input) < 3 {
		return ParseResult{}
	}
	var code rune
	switch input[2] {
	case 'P':
		code = KeyF1
	case 'Q':
		code = KeyF2
	case 'R':
		code = KeyF3
	case 'S':
		code = KeyF4
	case 'A':
		code = KeyUp
	case 'B':
		code = KeyDown
	case 'C':
		code = KeyRight
	case 'D':
		code = KeyLeft
	case 'H':
		code = KeyHome
	case 'F':
		code = KeyEnd
	default:
		return ParseResult{N: 3}
	}
	return ParseResult{Event: EventKey{Key: Key{Code: code}}, N: 3}
}

func (p *parser) parseAPC(input []byte) ParseResult {
	end := findST(input, 2)
	if end < 0 {
		return ParseResult{}
	}
	// Kitty graphics response: ESC _ G <payload> ST
	// Payload contains "i=<id>;" or starts with "G"
	if len(input) > 2 && input[2] == 'G' {
		return ParseResult{Event: EventCap{Cap: CapKittyGraphics}, N: end}
	}
	return ParseResult{N: end}
}

// Helper functions

func findST(input []byte, start int) int {
	for i := start; i < len(input); i++ {
		if input[i] == 0x07 { // BEL
			return i + 1
		}
		if input[i] == 0x1b && i+1 < len(input) && input[i+1] == '\\' {
			return i + 2
		}
	}
	return -1
}

func splitSemicolon(b []byte) [][]byte {
	parts := make([][]byte, 0, 4)
	start := 0
	for i, c := range b {
		if c == ';' {
			parts = append(parts, b[start:i])
			start = i + 1
		}
	}
	parts = append(parts, b[start:])
	return parts
}

func splitColon(b []byte) [][]byte {
	parts := make([][]byte, 0, 4)
	start := 0
	for i, c := range b {
		if c == ':' {
			parts = append(parts, b[start:i])
			start = i + 1
		}
	}
	parts = append(parts, b[start:])
	return parts
}

func parseNum(b []byte) int {
	n := 0
	for _, c := range b {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}

func kittyModToMod(m int) Mod {
	var mod Mod
	if m&1 != 0 {
		mod |= ModShift
	}
	if m&2 != 0 {
		mod |= ModAlt
	}
	if m&4 != 0 {
		mod |= ModCtrl
	}
	if m&8 != 0 {
		mod |= ModSuper
	}
	if m&16 != 0 {
		mod |= ModHyper
	}
	if m&32 != 0 {
		mod |= ModMeta
	}
	if m&64 != 0 {
		mod |= ModCapsLock
	}
	if m&128 != 0 {
		mod |= ModNumLock
	}
	return mod
}

func decodeRune(b []byte) (rune, int) {
	if len(b) == 0 {
		return 0, 0
	}
	c := b[0]
	if c < 0x80 {
		return rune(c), 1
	}
	if c < 0xC0 {
		return 0xFFFD, 1 // invalid continuation byte
	}
	if c < 0xE0 {
		if len(b) < 2 {
			return 0, 0
		}
		r := rune(c&0x1F)<<6 | rune(b[1]&0x3F)
		return r, 2
	}
	if c < 0xF0 {
		if len(b) < 3 {
			return 0, 0
		}
		r := rune(c&0x0F)<<12 | rune(b[1]&0x3F)<<6 | rune(b[2]&0x3F)
		return r, 3
	}
	if len(b) < 4 {
		return 0, 0
	}
	r := rune(c&0x07)<<18 | rune(b[1]&0x3F)<<12 | rune(b[2]&0x3F)<<6 | rune(b[3]&0x3F)
	return r, 4
}
