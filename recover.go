package gaxis

import (
	"os"
	"os/signal"
	"syscall"
)

// globalTTY is used by Recover to restore the terminal on panic.
var globalTTY *tty

// Recover restores the terminal to a sane state. Place at the top of main:
//
//	defer gaxis.Recover()
func Recover() {
	if r := recover(); r != nil {
		restoreTerminal()
		panic(r) // re-panic after restoring
	}
}

// SetupRecover installs signal handlers for SIGINT/SIGTERM that restore the
// terminal before exiting. Called automatically by New().
func setupRecover(t *tty) {
	globalTTY = t
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-ch
		restoreTerminal()
		os.Exit(1)
	}()
}

func restoreTerminal() {
	if globalTTY == nil {
		return
	}
	// Write reset sequences
	reset := csiKittyPop + csiMouseReset + csiBPReset + csiRMCUP + csiShowCursor + csiSGRReset
	globalTTY.write([]byte(reset))
	globalTTY.close()
	globalTTY = nil
}
