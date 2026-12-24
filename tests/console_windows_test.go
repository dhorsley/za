//go:build windows
// +build windows

package main

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestGetRowCol_NoPanic(t *testing.T) {
	// Calling GetRowCol on fd=0 (stdin) again may return an error on non-Windows or if unavailable,
	// but it must not panic.
	col, row, err := GetRowCol(0)
	if err != nil {
		t.Logf("GetRowCol(0) returned error: %v", err)
	}
	// If no error, col and row should be >= 0
	if err == nil && (col < 0 || row < 0) {
		t.Fatalf("GetRowCol(0) returned invalid cursor position: (%d, %d)", col, row)
	}
}

func TestRTUIWindowsConsoleInputRecordLayout(t *testing.T) {
	var rec rtuiConsoleInputRecord
	if got := unsafe.Sizeof(rec); got != 20 {
		t.Fatalf("rtuiConsoleInputRecord size = %d, want 20", got)
	}
	if got := unsafe.Sizeof(rec.Event); got != 16 {
		t.Fatalf("rtuiWindowsKeyEventRecord size = %d, want 16", got)
	}
	if got := unsafe.Offsetof(rec.Event); got != 4 {
		t.Fatalf("rtuiConsoleInputRecord.Event offset = %d, want 4", got)
	}
}

func rtuiWindowsTestKeyRecord(down bool, vk, ch uint16, state uint32) rtuiConsoleInputRecord {
	rec := rtuiConsoleInputRecord{EventType: windows.KEY_EVENT}
	if down {
		rec.Event.KeyDown = 1
	}
	rec.Event.VirtualKeyCode = vk
	rec.Event.UnicodeChar = ch
	rec.Event.ControlKeyState = state
	return rec
}

func TestRTUIWindowsInputRecordAction(t *testing.T) {
	cases := []struct {
		name string
		rec  rtuiConsoleInputRecord
		want rtuiWindowsInputAction
	}{
		{"printable key down", rtuiWindowsTestKeyRecord(true, 'A', 'a', 0), rtuiWindowsInputKey},
		{"key release", rtuiWindowsTestKeyRecord(false, 'A', 'a', 0), rtuiWindowsInputDrop},
		{"shift alone", rtuiWindowsTestKeyRecord(true, windows.VK_SHIFT, 0, 0), rtuiWindowsInputDrop},
		{"control alone", rtuiWindowsTestKeyRecord(true, windows.VK_CONTROL, 0, 0), rtuiWindowsInputDrop},
		{"alt alone", rtuiWindowsTestKeyRecord(true, windows.VK_MENU, 0, 0), rtuiWindowsInputDrop},
		{"caps lock alone", rtuiWindowsTestKeyRecord(true, windows.VK_CAPITAL, 0, 0), rtuiWindowsInputDrop},
		{"left arrow", rtuiWindowsTestKeyRecord(true, windows.VK_LEFT, 0, 0), rtuiWindowsInputKey},
		{"function key", rtuiWindowsTestKeyRecord(true, windows.VK_F5, 0, 0), rtuiWindowsInputKey},
		{"alt letter with no char", rtuiWindowsTestKeyRecord(true, 'A', 0, windows.LEFT_ALT_PRESSED), rtuiWindowsInputKey},
		{"dead key alone", rtuiWindowsTestKeyRecord(true, 0xDE, 0, 0), rtuiWindowsInputDrop},
		{"focus event", rtuiConsoleInputRecord{EventType: windows.FOCUS_EVENT}, rtuiWindowsInputDrop},
		{"menu event", rtuiConsoleInputRecord{EventType: windows.MENU_EVENT}, rtuiWindowsInputDrop},
		{"mouse event", rtuiConsoleInputRecord{EventType: windows.MOUSE_EVENT}, rtuiWindowsInputDrop},
		{"window size event", rtuiConsoleInputRecord{EventType: windows.WINDOW_BUFFER_SIZE_EVENT}, rtuiWindowsInputDrop},
	}
	for _, tc := range cases {
		if got := rtuiWindowsInputRecordAction(tc.rec); got != tc.want {
			t.Errorf("%s: action = %v, want %v", tc.name, got, tc.want)
		}
	}
}
