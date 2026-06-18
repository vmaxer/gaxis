//go:build !windows

package gaxis

import "golang.org/x/sys/unix"

// Platform-specific ioctl constants
const (
	ioctlGetTermios = unix.TCGETS
	ioctlSetTermios = unix.TCSETS
)
