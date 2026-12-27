//go:build !windows

package main

import (
	"errors"
	"os"
	"runtime"
	"time"

	"golang.org/x/sys/unix"
)

type rtuiTerminalPlatformState struct {
	inputFD    int
	inputOwned bool
}

func (t *rtuiRealTerminal) enterRaw() error {
	if runtime.GOOS == "windows" {
		return errors.New("rtui: unsupported terminal platform")
	}
	if tt == nil {
		return errors.New("rtui: no terminal input device available")
	}
	startRaw(0)
	if isatty() {
		t.platform.inputFD = int(os.Stdin.Fd())
		t.platform.inputOwned = false
	} else if fd, err := unix.Open("/dev/tty", unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0); err == nil {
		t.platform.inputFD = fd
		t.platform.inputOwned = true
	} else {
		t.platform.inputFD = int(os.Stdin.Fd())
		t.platform.inputOwned = false
	}
	t.raw = true
	return nil
}

func (t *rtuiRealTerminal) leaveRaw() error {
	if t.platform.inputFD >= 0 {
		if t.platform.inputOwned && t.platform.inputFD > 2 {
			_ = unix.Close(t.platform.inputFD)
		}
		t.platform.inputFD = -1
		t.platform.inputOwned = false
	}
	if t.raw {
		endRaw()
		t.raw = false
	}
	return nil
}

func (t *rtuiRealTerminal) readInput(timeoutMs int) ([]byte, bool, error) {
	fd := t.platform.inputFD
	if fd < 0 {
		return nil, false, nil
	}
	var deadline time.Time
	if timeoutMs > 0 {
		deadline = time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	}
	for {
		to := timeoutMs
		if timeoutMs > 0 {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return nil, false, nil
			}
			to = int((remaining + time.Millisecond - 1) / time.Millisecond)
			if to < 1 {
				to = 1
			}
		} else if timeoutMs < 0 {
			to = -1
		}
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, to)
		if err == unix.EINTR {
			if timeoutMs == 0 {
				return nil, false, nil
			}
			continue
		}
		if err != nil {
			return nil, false, err
		}
		if n <= 0 || fds[0].Revents&(unix.POLLIN|unix.POLLHUP|unix.POLLERR) == 0 {
			return nil, false, nil
		}
		buf := make([]byte, 512)
		for {
			m, e := unix.Read(fd, buf)
			if e == unix.EINTR {
				continue
			}
			if e == unix.EAGAIN || e == unix.EWOULDBLOCK {
				return nil, false, nil
			}
			if e != nil {
				return nil, false, e
			}
			if m <= 0 {
				return nil, false, nil
			}
			out := make([]byte, m)
			copy(out, buf[:m])
			return out, true, nil
		}
	}
}

func (t *rtuiRealTerminal) enterAlt() error {
	if err := t.write([]byte("\x1b[?1049h\x1b[2J\x1b[H")); err != nil {
		return err
	}
	t.alt = true
	atlock.Lock()
	altScreen = true
	atlock.Unlock()
	return nil
}

func (t *rtuiRealTerminal) leaveAlt() error {
	if !t.alt {
		return nil
	}
	err := t.write([]byte("\x1b[?1049l"))
	t.alt = false
	atlock.Lock()
	altScreen = false
	atlock.Unlock()
	return err
}

func (t *rtuiRealTerminal) enableMouse() error {
	if err := t.write([]byte("\x1b[?1000h\x1b[?1002h\x1b[?1003h\x1b[?1015h\x1b[?1006h")); err != nil {
		return err
	}
	t.mouse = true
	return nil
}

func (t *rtuiRealTerminal) disableMouse() error {
	if !t.mouse {
		return nil
	}
	err := t.write([]byte("\x1b[?1006l\x1b[?1015l\x1b[?1003l\x1b[?1002l\x1b[?1000l"))
	t.mouse = false
	return err
}

func (t *rtuiRealTerminal) hideCursor() error {
	if err := t.write([]byte("\x1b[?25l")); err != nil {
		return err
	}
	t.cursorHidden = true
	return nil
}

func (t *rtuiRealTerminal) showCursor() error {
	if !t.cursorHidden {
		return nil
	}
	err := t.write([]byte("\x1b[?25h"))
	t.cursorHidden = false
	return err
}
