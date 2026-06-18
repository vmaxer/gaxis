package gaxis

import "time"

// Capabilities holds detected terminal features.
type Capabilities struct {
	KittyKeyboard bool
	KittyGraphics bool
	RGB           bool
	Unicode       bool
	SGRPixels     bool
	ColorScheme   bool
	ExplicitWidth bool
	ScaledText    bool
	MultiCursor   bool
}

// Option configures a Terminal.
type Option func(*config)

type config struct {
	kittyFlags     KittyFlags
	altScreen      bool
	mouseMode      bool
	bracketedPaste bool
	clipboard      bool
	queryTimeout   time.Duration
}

// WithKittyKeyboard enables the kitty keyboard protocol with the given flags.
func WithKittyKeyboard(flags KittyFlags) Option {
	return func(c *config) { c.kittyFlags = flags }
}

// WithAltScreen enters the alternate screen buffer on init.
func WithAltScreen(enable bool) Option {
	return func(c *config) { c.altScreen = enable }
}

// WithMouseMode enables mouse event reporting.
func WithMouseMode(enable bool) Option {
	return func(c *config) { c.mouseMode = enable }
}

// WithBracketedPaste enables bracketed paste mode.
func WithBracketedPaste(enable bool) Option {
	return func(c *config) { c.bracketedPaste = enable }
}

// WithClipboard enables system clipboard access (OSC 52).
func WithClipboard(enable bool) Option {
	return func(c *config) { c.clipboard = enable }
}

// WithQueryTimeout sets the maximum time to wait for capability responses.
// The default (zero) means wait only for the DA1 sentinel with no fallback timeout.
func WithQueryTimeout(d time.Duration) Option {
	return func(c *config) { c.queryTimeout = d }
}
