//go:build windows

package main

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	rtuiWindowsInputRecordBuffer = 64
	rtuiWindowsEmptyWakeBackoff  = 10 * time.Millisecond
)

// rtuiWindowsKeyEventRecord mirrors KEY_EVENT_RECORD's fields. The 16-byte
// size matches the largest member of INPUT_RECORD.Event and gives
// rtuiConsoleInputRecord the Win32 INPUT_RECORD size of 20 bytes.
type rtuiWindowsKeyEventRecord struct {
	KeyDown         int32
	RepeatCount     uint16
	VirtualKeyCode  uint16
	VirtualScanCode uint16
	UnicodeChar     uint16
	ControlKeyState uint32
}

type rtuiConsoleInputRecord struct {
	EventType uint16
	_         uint16
	Event     rtuiWindowsKeyEventRecord
}

type rtuiWindowsInputAction uint8

const (
	rtuiWindowsInputDrop rtuiWindowsInputAction = iota
	rtuiWindowsInputKey
)

var (
	rtuiKernel32              = windows.NewLazySystemDLL("kernel32.dll")
	rtuiProcPeekConsoleInputW = rtuiKernel32.NewProc("PeekConsoleInputW")
	rtuiProcReadConsoleInputW = rtuiKernel32.NewProc("ReadConsoleInputW")
)

func rtuiWindowsInputRecordAction(rec rtuiConsoleInputRecord) rtuiWindowsInputAction {
	if rec.EventType != windows.KEY_EVENT || rec.Event.KeyDown == 0 {
		return rtuiWindowsInputDrop
	}
	if rtuiWindowsKeyProducesVT(rec.Event) {
		return rtuiWindowsInputKey
	}
	return rtuiWindowsInputDrop
}

func rtuiWindowsKeyProducesVT(ev rtuiWindowsKeyEventRecord) bool {
	if ev.UnicodeChar != 0 {
		return true
	}
	vk := ev.VirtualKeyCode
	if vk >= windows.VK_F1 && vk <= windows.VK_F24 {
		return true
	}
	if vk >= windows.VK_NUMPAD0 && vk <= windows.VK_DIVIDE {
		return true
	}
	switch vk {
	case windows.VK_BACK, windows.VK_TAB, windows.VK_RETURN, windows.VK_ESCAPE,
		windows.VK_PRIOR, windows.VK_NEXT, windows.VK_END, windows.VK_HOME,
		windows.VK_LEFT, windows.VK_UP, windows.VK_RIGHT, windows.VK_DOWN,
		windows.VK_INSERT, windows.VK_DELETE, windows.VK_SPACE:
		return true
	}
	if ev.ControlKeyState&(windows.LEFT_ALT_PRESSED|windows.RIGHT_ALT_PRESSED) != 0 {
		// Alt+letter/punctuation may carry no UnicodeChar even though
		// ReadFile translates it into an ESC-prefixed VT sequence.
		if (vk >= '0' && vk <= '9') || (vk >= 'A' && vk <= 'Z') ||
			(vk >= 0xBA && vk <= 0xC0) || (vk >= 0xDB && vk <= 0xDF) ||
			vk == 0xE1 || vk == 0xE2 {
			return true
		}
	}
	return false
}

func rtuiPeekConsoleInputRecords(handle windows.Handle, records []rtuiConsoleInputRecord) (int, error) {
	if len(records) == 0 {
		return 0, nil
	}
	var count uint32
	r1, r2, callErr := rtuiProcPeekConsoleInputW.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&records[0])),
		uintptr(len(records)),
		uintptr(unsafe.Pointer(&count)),
	)
	if err := checkError(r1, r2, callErr); err != nil {
		return 0, fmt.Errorf("rtui: peek Windows console input: %w", err)
	}
	return int(count), nil
}

func rtuiConsumeConsoleInputRecords(handle windows.Handle, records []rtuiConsoleInputRecord) error {
	if len(records) == 0 {
		return nil
	}
	var count uint32
	r1, r2, callErr := rtuiProcReadConsoleInputW.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&records[0])),
		uintptr(len(records)),
		uintptr(unsafe.Pointer(&count)),
	)
	if err := checkError(r1, r2, callErr); err != nil {
		return fmt.Errorf("rtui: consume Windows console input: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("rtui: Windows console input record was not consumed")
	}
	return nil
}

type rtuiTerminalPlatformState struct {
	inHandle     windows.Handle
	outHandle    windows.Handle
	savedInMode  uint32
	savedOutMode uint32
	modesSaved   bool
}

func (t *rtuiRealTerminal) enterRaw() error {
	inHandle, err := windows.GetStdHandle(windows.STD_INPUT_HANDLE)
	if err != nil {
		return fmt.Errorf("rtui: get stdin handle: %w", err)
	}
	outHandle, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
	if err != nil {
		return fmt.Errorf("rtui: get stdout handle: %w", err)
	}
	var inMode, outMode uint32
	if err := windows.GetConsoleMode(inHandle, &inMode); err != nil {
		return fmt.Errorf("rtui: stdin is not a Windows console: %w", err)
	}
	if err := windows.GetConsoleMode(outHandle, &outMode); err != nil {
		return fmt.Errorf("rtui: stdout is not a Windows console: %w", err)
	}
	newOut := outMode | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	newIn := inMode &^ (windows.ENABLE_LINE_INPUT | windows.ENABLE_ECHO_INPUT | windows.ENABLE_PROCESSED_INPUT)
	newIn |= windows.ENABLE_VIRTUAL_TERMINAL_INPUT
	if err := windows.SetConsoleMode(outHandle, newOut); err != nil {
		return fmt.Errorf("rtui: enable Windows virtual-terminal output: %w", err)
	}
	if err := windows.SetConsoleMode(inHandle, newIn); err != nil {
		_ = windows.SetConsoleMode(outHandle, outMode)
		return fmt.Errorf("rtui: enable Windows raw/VT input mode: %w", err)
	}
	t.platform = rtuiTerminalPlatformState{
		inHandle: inHandle, outHandle: outHandle,
		savedInMode: inMode, savedOutMode: outMode, modesSaved: true,
	}
	t.raw = true
	return nil
}

func (t *rtuiRealTerminal) leaveRaw() error {
	if !t.raw {
		return nil
	}
	var firstErr error
	if t.platform.modesSaved {
		if err := windows.SetConsoleMode(t.platform.inHandle, t.platform.savedInMode); err != nil && firstErr == nil {
			firstErr = err
		}
		if err := windows.SetConsoleMode(t.platform.outHandle, t.platform.savedOutMode); err != nil && firstErr == nil {
			firstErr = err
		}
		t.platform.modesSaved = false
	}
	t.raw = false
	if firstErr != nil {
		return fmt.Errorf("rtui: restore Windows console mode: %w", firstErr)
	}
	return nil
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

func (t *rtuiRealTerminal) readInput(timeoutMs int) ([]byte, bool, error) {
	if !t.platform.modesSaved {
		return nil, false, nil
	}
	var deadline time.Time
	if timeoutMs > 0 {
		deadline = time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	}
	records := make([]rtuiConsoleInputRecord, rtuiWindowsInputRecordBuffer)
	wokeEmpty := false
	for {
		n, err := rtuiPeekConsoleInputRecords(t.platform.inHandle, records)
		if err != nil {
			return nil, false, err
		}
		if n > 0 {
			wokeEmpty = false
			keyAt := -1
			for i := 0; i < n; i++ {
				if rtuiWindowsInputRecordAction(records[i]) == rtuiWindowsInputKey {
					keyAt = i
					break
				}
			}
			if keyAt == 0 {
				buf := make([]byte, 512)
				var got uint32
				if err := windows.ReadFile(t.platform.inHandle, buf, &got, nil); err != nil {
					return nil, false, err
				}
				if got == 0 {
					return nil, false, nil
				}
				return append([]byte(nil), buf[:got]...), true, nil
			}
			// Consume records ReadFile would skip (focus/menu/mouse/window
			// records, key releases, modifier-only keys), or the prefix before
			// the next real key. Returning lets the poll loop refresh terminal
			// size and redraw immediately instead of blocking in ReadFile.
			consume := n
			if keyAt > 0 {
				consume = keyAt
			}
			if err := rtuiConsumeConsoleInputRecords(t.platform.inHandle, records[:consume]); err != nil {
				return nil, false, err
			}
			return nil, false, nil
		}
		if timeoutMs == 0 {
			return nil, false, nil
		}
		if timeoutMs > 0 && time.Until(deadline) <= 0 {
			return nil, false, nil
		}
		if wokeEmpty {
			backoff := rtuiWindowsEmptyWakeBackoff
			if timeoutMs > 0 {
				remaining := time.Until(deadline)
				if remaining <= 0 {
					return nil, false, nil
				}
				if remaining < backoff {
					backoff = remaining
				}
			}
			if backoff > 0 {
				time.Sleep(backoff)
			}
			if timeoutMs > 0 && time.Until(deadline) <= 0 {
				return nil, false, nil
			}
			wokeEmpty = false
			continue
		}
		wait := uint32(windows.INFINITE)
		if timeoutMs > 0 {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return nil, false, nil
			}
			ms := (remaining + time.Millisecond - 1) / time.Millisecond
			if ms < 1 {
				ms = 1
			}
			if int64(ms) > int64(^uint32(0)-1) {
				wait = ^uint32(0) - 1
			} else {
				wait = uint32(ms)
			}
		}
		event, err := windows.WaitForSingleObject(t.platform.inHandle, wait)
		if err != nil {
			return nil, false, err
		}
		if event == uint32(windows.WAIT_TIMEOUT) {
			return nil, false, nil
		}
		wokeEmpty = true
	}
}
