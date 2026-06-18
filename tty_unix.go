//go:build !windows

package gaxis

import (
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sys/unix"
)

// tty manages the terminal file descriptor.
type tty struct {
	file    *os.File
	origios *unix.Termios
}

func openTTY() (*tty, error) {
	f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	fd := int(f.Fd())
	origios, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		f.Close()
		return nil, err
	}
	// Make raw
	raw := *origios
	raw.Iflag &^= unix.IGNBRK | unix.BRKINT | unix.PARMRK | unix.ISTRIP |
		unix.INLCR | unix.IGNCR | unix.ICRNL | unix.IXON
	raw.Oflag &^= unix.OPOST
	raw.Lflag &^= unix.ECHO | unix.ECHONL | unix.ICANON | unix.ISIG | unix.IEXTEN
	raw.Cflag &^= unix.CSIZE | unix.PARENB
	raw.Cflag |= unix.CS8
	raw.Cc[unix.VMIN] = 1
	raw.Cc[unix.VTIME] = 0
	if err := unix.IoctlSetTermios(fd, ioctlSetTermios, &raw); err != nil {
		f.Close()
		return nil, err
	}
	return &tty{file: f, origios: origios}, nil
}

func (t *tty) close() {
	if t.origios != nil {
		unix.IoctlSetTermios(int(t.file.Fd()), ioctlSetTermios, t.origios)
	}
	t.file.Close()
}

func (t *tty) read(buf []byte) (int, error) {
	return t.file.Read(buf)
}

func (t *tty) write(b []byte) (int, error) {
	return t.file.Write(b)
}

func (t *tty) fd() int {
	return int(t.file.Fd())
}

func (t *tty) winsize() (Size, error) {
	ws, err := unix.IoctlGetWinsize(t.fd(), unix.TIOCGWINSZ)
	if err != nil {
		return Size{}, err
	}
	return Size{
		Rows:   int(ws.Row),
		Cols:   int(ws.Col),
		XPixel: int(ws.Xpixel),
		YPixel: int(ws.Ypixel),
	}, nil
}

func watchWinsize(ch chan<- os.Signal) {
	signal.Notify(ch, syscall.SIGWINCH)
}
