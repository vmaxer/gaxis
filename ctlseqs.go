package gaxis

// Control sequences — terminal escape strings.
// These are used internally by the renderer and query system.

const (
	// Queries
	csiPrimaryDeviceAttrs = "\x1b[c"
	csiDeviceStatusReport = "\x1b[5n"
	csiXTVersion          = "\x1b[>0q"
	csiDECRQMSGRPixels    = "\x1b[?1016$p"
	csiDECRQMUnicode      = "\x1b[?2027$p"
	csiDECRQMColorScheme  = "\x1b[?2031$p"
	csiUQuery             = "\x1b[?u"
	csiKittyGraphicsQuery = "\x1b_Gi=1,a=q\x1b\\"
	csiCursorPosRequest   = "\x1b[6n"
	csiExplicitWidthQuery = "\x1b]66;w=1; \x1b\\"
	csiScaledTextQuery    = "\x1b]66;s=2; \x1b\\"
	csiMultiCursorQuery   = "\x1b[> q"

	// Mouse
	csiMouseSet       = "\x1b[?1002;1003;1004;1006h"
	csiMouseSetPixels = "\x1b[?1002;1003;1004;1016h"
	csiMouseReset     = "\x1b[?1002;1003;1004;1006;1016l"

	// In-band resize
	csiInBandResizeSet   = "\x1b[?2048h"
	csiInBandResizeReset = "\x1b[?2048l"

	// Synchronized output
	csiSyncSet   = "\x1b[?2026h"
	csiSyncReset = "\x1b[?2026l"

	// Unicode width mode
	csiUnicodeSet   = "\x1b[?2027h"
	csiUnicodeReset = "\x1b[?2027l"

	// Bracketed paste
	csiBPSet   = "\x1b[?2004h"
	csiBPReset = "\x1b[?2004l"

	// Kitty keyboard protocol
	csiKittyPush = "\x1b[>%du"
	csiKittyPop  = "\x1b[<u"

	// Cursor movement
	csiHome        = "\x1b[H"
	csiCUP         = "\x1b[%d;%dH"
	csiHideCursor  = "\x1b[?25l"
	csiShowCursor  = "\x1b[?25h"
	csiCursorShape = "\x1b[%d q"
	csiRI          = "\x1bM" // reverse index
	csiCUF         = "\x1b[%dC"

	// Erase
	csiEraseBelow = "\x1b[J"

	// Alt screen
	csiSMCUP = "\x1b[?1049h"
	csiRMCUP = "\x1b[?1049l"

	// SGR reset
	csiSGRReset = "\x1b[m"

	// Foreground colors
	csiFgReset  = "\x1b[39m"
	csiFgBase   = "\x1b[3%dm"
	csiFgBright = "\x1b[9%dm"
	csiFgIndex  = "\x1b[38:5:%dm"
	csiFgRGB    = "\x1b[38:2:%d:%d:%dm"
	csiFgIndexL = "\x1b[38;5;%dm"       // legacy
	csiFgRGBL   = "\x1b[38;2;%d;%d;%dm" // legacy

	// Background colors
	csiBgReset  = "\x1b[49m"
	csiBgBase   = "\x1b[4%dm"
	csiBgBright = "\x1b[10%dm"
	csiBgIndex  = "\x1b[48:5:%dm"
	csiBgRGB    = "\x1b[48:2:%d:%d:%dm"
	csiBgIndexL = "\x1b[48;5;%dm"
	csiBgRGBL   = "\x1b[48;2;%d;%d;%dm"

	// Underline colors
	csiUlReset  = "\x1b[59m"
	csiUlIndex  = "\x1b[58:5:%dm"
	csiUlRGB    = "\x1b[58:2:%d:%d:%dm"
	csiUlIndexL = "\x1b[58;5;%dm"
	csiUlRGBL   = "\x1b[58;2;%d;%d;%dm"

	// Underline styles
	csiUlOff    = "\x1b[24m"
	csiUlSingle = "\x1b[4m"
	csiUlDouble = "\x1b[4:2m"
	csiUlCurly  = "\x1b[4:3m"
	csiUlDotted = "\x1b[4:4m"
	csiUlDashed = "\x1b[4:5m"

	// Attributes
	csiBoldSet            = "\x1b[1m"
	csiDimSet             = "\x1b[2m"
	csiItalicSet          = "\x1b[3m"
	csiBlinkSet           = "\x1b[5m"
	csiReverseSet         = "\x1b[7m"
	csiInvisibleSet       = "\x1b[8m"
	csiStrikethroughSet   = "\x1b[9m"
	csiBoldDimReset       = "\x1b[22m"
	csiItalicReset        = "\x1b[23m"
	csiBlinkReset         = "\x1b[25m"
	csiReverseReset       = "\x1b[27m"
	csiInvisibleReset     = "\x1b[28m"
	csiStrikethroughReset = "\x1b[29m"

	// OSC sequences
	oscSetTitle       = "\x1b]2;%s\x1b\\"
	oscHyperlink      = "\x1b]8;%s;%s\x1b\\"
	oscHyperlinkClear = "\x1b]8;;\x1b\\"
	oscNotify9        = "\x1b]9;%s\x1b\\"
	oscNotify777      = "\x1b]777;notify;%s;%s\x1b\\"
	oscMouseShape     = "\x1b]22;%s\x1b\\"
	oscClipboardCopy  = "\x1b]52;c;%s\x1b\\"
	oscClipboardReq   = "\x1b]52;c;?\x1b\\"

	// Color queries/sets
	oscFgQuery  = "\x1b]10;?\x1b\\"
	oscFgSet    = "\x1b]10;rgb:%02x%02x/%02x%02x/%02x%02x\x1b\\"
	oscFgReset  = "\x1b]110\x1b\\"
	oscBgQuery  = "\x1b]11;?\x1b\\"
	oscBgSet    = "\x1b]11;rgb:%02x%02x/%02x%02x/%02x%02x\x1b\\"
	oscBgReset  = "\x1b]111\x1b\\"
	oscCurQuery = "\x1b]12;?\x1b\\"
	oscCurSet   = "\x1b]12;rgb:%02x%02x/%02x%02x/%02x%02x\x1b\\"
	oscCurReset = "\x1b]112\x1b\\"

	// Color scheme
	csiColorSchemeReq   = "\x1b[?996n"
	csiColorSchemeSet   = "\x1b[?2031h"
	csiColorSchemeReset = "\x1b[?2031l"

	// Kitty graphics
	csiKittyGraphicsClear = "\x1b_Ga=d\x1b\\"
)
