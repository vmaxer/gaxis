package gaxis

// Event is the interface satisfied by all terminal events.
type Event interface {
	eventMarker()
}

// EventKey is a key press or release event.
type EventKey struct {
	Key     Key
	Release bool
}

func (EventKey) eventMarker() {}

// EventMouse is a mouse event.
type EventMouse struct{ Mouse Mouse }

func (EventMouse) eventMarker() {}

// EventMouseLeave indicates the mouse left the terminal window.
type EventMouseLeave struct{}

func (EventMouseLeave) eventMarker() {}

// EventFocus indicates focus gained (In=true) or lost (In=false).
type EventFocus struct{ In bool }

func (EventFocus) eventMarker() {}

// EventPaste delivers pasted text (OSC 52).
type EventPaste struct{ Text string }

func (EventPaste) eventMarker() {}

// EventPasteToggle marks the start (Start=true) or end of a bracketed paste.
type EventPasteToggle struct{ Start bool }

func (EventPasteToggle) eventMarker() {}

// EventResize is sent when the terminal is resized.
type EventResize struct{ Size Size }

func (EventResize) eventMarker() {}

// EventColorReport is a response to a color query.
type EventColorReport struct{ Report ColorReport }

func (EventColorReport) eventMarker() {}

// EventColorScheme is sent when the terminal's color scheme changes.
type EventColorScheme struct{ Scheme ColorScheme }

func (EventColorScheme) eventMarker() {}

// EventCap is sent when a terminal capability is detected.
type EventCap struct{ Cap Capability }

func (EventCap) eventMarker() {}

// Capability identifies a detected terminal feature.
type Capability int

// Terminal capabilities.
const (
	CapKittyKeyboard Capability = iota
	CapKittyGraphics
	CapRGB
	CapSGRPixels
	CapUnicode
	CapDA1
	CapColorSchemeUpdates
	CapMultiCursor
)
