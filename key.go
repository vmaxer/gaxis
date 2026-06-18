package gaxis

// Key represents a keyboard event.
type Key struct {
	Code     rune   // unicode codepoint or special key constant
	Text     string // generated text (may be empty)
	Shifted  rune   // shifted codepoint (0 if none)
	BaseCode rune   // base layout codepoint for shortcut matching (0 if none)
	Mod      Mod    // active modifiers
}

// Mod is a bitmask of keyboard modifiers.
type Mod uint8

// Keyboard modifier bitmasks.
const (
	ModShift Mod = 1 << iota
	ModAlt
	ModCtrl
	ModSuper
	ModHyper
	ModMeta
	ModCapsLock
	ModNumLock
)

// KittyFlags configures the kitty keyboard protocol.
type KittyFlags uint8

// Kitty keyboard protocol flags.
const (
	KittyDisambiguate KittyFlags = 1 << iota
	KittyReportEvents
	KittyReportAlternateKeys
	KittyReportAllAsCtlSeqs
	KittyReportText
)

// KittyDefault is the recommended set of kitty keyboard protocol flags.
const KittyDefault = KittyDisambiguate | KittyReportAlternateKeys | KittyReportAllAsCtlSeqs | KittyReportText

// Matches reports whether this key event matches code+mod using loose matching:
// 1. Exact match (ignoring caps/num lock)
// 2. Text match (utf8(code) == key text, consuming shift/caps)
// 3. Shifted codepoint match
func (k Key) Matches(code rune, mod Mod) bool {
	if k.matchExact(code, mod) {
		return true
	}
	if k.matchText(code, mod) {
		return true
	}
	if k.matchShifted(code, mod) {
		return true
	}
	return false
}

// MatchAny matches against any of the given codepoints with the given modifiers.
func (k Key) MatchAny(codes []rune, mod Mod) bool {
	for _, code := range codes {
		if k.Matches(code, mod) {
			return true
		}
	}
	return false
}

// IsModifier reports whether this is a lone modifier key press.
func (k Key) IsModifier() bool {
	return k.Code >= KeyLeftShift && k.Code <= KeyISOLevel5Shift
}

func (k Key) matchExact(code rune, mod Mod) bool {
	self := k.Mod &^ (ModCapsLock | ModNumLock)
	tgt := mod &^ (ModCapsLock | ModNumLock)
	return k.Code == code && self == tgt
}

func (k Key) matchText(code rune, mod Mod) bool {
	if k.Text == "" {
		return false
	}
	self := k.Mod &^ (ModNumLock | ModShift | ModCapsLock)
	tgt := mod &^ (ModNumLock | ModShift | ModCapsLock)
	if self != tgt {
		return false
	}
	cp := code
	if cp < 128 && (mod&ModShift != 0 || mod&ModCapsLock != 0) {
		if cp >= 'a' && cp <= 'z' {
			cp = cp - 'a' + 'A'
		}
	}
	var buf [4]byte
	n := encodeRune(buf[:], cp)
	return k.Text == string(buf[:n])
}

func (k Key) matchShifted(code rune, mod Mod) bool {
	if k.Shifted == 0 || k.Mod&ModShift == 0 {
		return false
	}
	self := k.Mod &^ (ModCapsLock | ModNumLock | ModShift)
	tgt := mod &^ (ModCapsLock | ModNumLock)
	return code == k.Shifted && self == tgt
}

func encodeRune(buf []byte, r rune) int {
	if r < 0x80 {
		buf[0] = byte(r)
		return 1
	}
	if r < 0x800 {
		buf[0] = byte(0xC0 | (r >> 6))
		buf[1] = byte(0x80 | (r & 0x3F))
		return 2
	}
	if r < 0x10000 {
		buf[0] = byte(0xE0 | (r >> 12))
		buf[1] = byte(0x80 | ((r >> 6) & 0x3F))
		buf[2] = byte(0x80 | (r & 0x3F))
		return 3
	}
	buf[0] = byte(0xF0 | (r >> 18))
	buf[1] = byte(0x80 | ((r >> 12) & 0x3F))
	buf[2] = byte(0x80 | ((r >> 6) & 0x3F))
	buf[3] = byte(0x80 | (r & 0x3F))
	return 4
}

// Key constants — special keys encoded in Unicode private use area (Kitty protocol).
const (
	KeyTab       rune = '\t'
	KeyEnter     rune = '\r'
	KeyEscape    rune = 0x1B
	KeySpace     rune = ' '
	KeyBackspace rune = 0x7F

	KeyInsert      rune = 57348
	KeyDelete      rune = 57349
	KeyLeft        rune = 57350
	KeyRight       rune = 57351
	KeyUp          rune = 57352
	KeyDown        rune = 57353
	KeyPageUp      rune = 57354
	KeyPageDown    rune = 57355
	KeyHome        rune = 57356
	KeyEnd         rune = 57357
	KeyCapsLock    rune = 57358
	KeyScrollLock  rune = 57359
	KeyNumLock     rune = 57360
	KeyPrintScreen rune = 57361
	KeyPause       rune = 57362
	KeyMenu        rune = 57363

	KeyF1  rune = 57364
	KeyF2  rune = 57365
	KeyF3  rune = 57366
	KeyF4  rune = 57367
	KeyF5  rune = 57368
	KeyF6  rune = 57369
	KeyF7  rune = 57370
	KeyF8  rune = 57371
	KeyF9  rune = 57372
	KeyF10 rune = 57373
	KeyF11 rune = 57374
	KeyF12 rune = 57375
	KeyF13 rune = 57376
	KeyF14 rune = 57377
	KeyF15 rune = 57378
	KeyF16 rune = 57379
	KeyF17 rune = 57380
	KeyF18 rune = 57381
	KeyF19 rune = 57382
	KeyF20 rune = 57383
	KeyF21 rune = 57384
	KeyF22 rune = 57385
	KeyF23 rune = 57386
	KeyF24 rune = 57387
	KeyF25 rune = 57388
	KeyF26 rune = 57389
	KeyF27 rune = 57390
	KeyF28 rune = 57391
	KeyF29 rune = 57392
	KeyF30 rune = 57393
	KeyF31 rune = 57394
	KeyF32 rune = 57395
	KeyF33 rune = 57396
	KeyF34 rune = 57397
	KeyF35 rune = 57398

	KeyKP0         rune = 57399
	KeyKP1         rune = 57400
	KeyKP2         rune = 57401
	KeyKP3         rune = 57402
	KeyKP4         rune = 57403
	KeyKP5         rune = 57404
	KeyKP6         rune = 57405
	KeyKP7         rune = 57406
	KeyKP8         rune = 57407
	KeyKP9         rune = 57408
	KeyKPDecimal   rune = 57409
	KeyKPDivide    rune = 57410
	KeyKPMultiply  rune = 57411
	KeyKPSubtract  rune = 57412
	KeyKPAdd       rune = 57413
	KeyKPEnter     rune = 57414
	KeyKPEqual     rune = 57415
	KeyKPSeparator rune = 57416
	KeyKPLeft      rune = 57417
	KeyKPRight     rune = 57418
	KeyKPUp        rune = 57419
	KeyKPDown      rune = 57420
	KeyKPPageUp    rune = 57421
	KeyKPPageDown  rune = 57422
	KeyKPHome      rune = 57423
	KeyKPEnd       rune = 57424
	KeyKPInsert    rune = 57425
	KeyKPDelete    rune = 57426
	KeyKPBegin     rune = 57427

	KeyMediaPlay          rune = 57428
	KeyMediaPause         rune = 57429
	KeyMediaPlayPause     rune = 57430
	KeyMediaReverse       rune = 57431
	KeyMediaStop          rune = 57432
	KeyMediaFastForward   rune = 57433
	KeyMediaRewind        rune = 57434
	KeyMediaTrackNext     rune = 57435
	KeyMediaTrackPrevious rune = 57436
	KeyMediaRecord        rune = 57437
	KeyLowerVolume        rune = 57438
	KeyRaiseVolume        rune = 57439
	KeyMuteVolume         rune = 57440

	KeyLeftShift      rune = 57441
	KeyLeftControl    rune = 57442
	KeyLeftAlt        rune = 57443
	KeyLeftSuper      rune = 57444
	KeyLeftHyper      rune = 57445
	KeyLeftMeta       rune = 57446
	KeyRightShift     rune = 57447
	KeyRightControl   rune = 57448
	KeyRightAlt       rune = 57449
	KeyRightSuper     rune = 57450
	KeyRightHyper     rune = 57451
	KeyRightMeta      rune = 57452
	KeyISOLevel3Shift rune = 57453
	KeyISOLevel5Shift rune = 57454
)

// KeyName maps human-readable names to key codepoints.
var KeyName = map[string]rune{
	"tab": KeyTab, "enter": KeyEnter, "escape": KeyEscape,
	"space": KeySpace, "backspace": KeyBackspace,
	"insert": KeyInsert, "delete": KeyDelete,
	"left": KeyLeft, "right": KeyRight, "up": KeyUp, "down": KeyDown,
	"page_up": KeyPageUp, "page_down": KeyPageDown,
	"home": KeyHome, "end": KeyEnd,
	"caps_lock": KeyCapsLock, "scroll_lock": KeyScrollLock, "num_lock": KeyNumLock,
	"print_screen": KeyPrintScreen, "pause": KeyPause, "menu": KeyMenu,
	"f1": KeyF1, "f2": KeyF2, "f3": KeyF3, "f4": KeyF4,
	"f5": KeyF5, "f6": KeyF6, "f7": KeyF7, "f8": KeyF8,
	"f9": KeyF9, "f10": KeyF10, "f11": KeyF11, "f12": KeyF12,
	"plus": '+', "minus": '-', "colon": ':', "semicolon": ';', "comma": ',',
}
