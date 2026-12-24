//go:build windows

package main

import (
	"fmt"

	"golang.org/x/sys/windows"
)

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
	if err := t.write([]byte("\x1b[?1000h\x1b[?1002h\x1b[?1015h\x1b[?1006h")); err != nil {
		return err
	}
	t.mouse = true
	return nil
}

func (t *rtuiRealTerminal) disableMouse() error {
	if !t.mouse {
		return nil
	}
	err := t.write([]byte("\x1b[?1006l\x1b[?1015l\x1b[?1002l\x1b[?1000l"))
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
	wait := uint32(windows.INFINITE)
	if timeoutMs >= 0 {
		wait = uint32(timeoutMs)
	}
	event, err := windows.WaitForSingleObject(t.platform.inHandle, wait)
	if err != nil {
		return nil, false, err
	}
	if event == uint32(windows.WAIT_TIMEOUT) {
		return nil, false, nil
	}
	buf := make([]byte, 512)
	var n uint32
	if err := windows.ReadFile(t.platform.inHandle, buf, &n, nil); err != nil {
		return nil, false, err
	}
	if n == 0 {
		return nil, false, nil
	}
	return append([]byte(nil), buf[:n]...), true, nil
}
