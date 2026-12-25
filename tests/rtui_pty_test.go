package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

type ptyScreen struct {
	rows, cols int
	cells      [][]string
	row, col   int
	pending    []byte
	history    strings.Builder
}

func newPTYScreen(rows, cols int) *ptyScreen {
	s := &ptyScreen{rows: rows, cols: cols, cells: make([][]string, rows)}
	for y := 0; y < rows; y++ {
		s.cells[y] = make([]string, cols)
		for x := 0; x < cols; x++ {
			s.cells[y][x] = " "
		}
	}
	return s
}

func (s *ptyScreen) clear() {
	for y := 0; y < s.rows; y++ {
		for x := 0; x < s.cols; x++ {
			s.cells[y][x] = " "
		}
	}
}

func (s *ptyScreen) text() string {
	var b strings.Builder
	for y := 0; y < s.rows; y++ {
		for x := 0; x < s.cols; x++ {
			if g := s.cells[y][x]; g != "" {
				b.WriteString(g)
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func (s *ptyScreen) putRune(r rune) {
	if s.row < 0 || s.row >= s.rows {
		return
	}
	w := rtuiRuneWidth(r)
	if w == 0 {
		if s.col > 0 {
			x := s.col - 1
			if x >= s.cols {
				x = s.cols - 1
			}
			for x >= 0 && s.cells[s.row][x] == "" {
				x--
			}
			if x >= 0 {
				s.cells[s.row][x] += string(r)
			}
		}
		return
	}
	if s.col < 0 {
		s.col = 0
	}
	if s.col >= s.cols {
		return
	}
	s.cells[s.row][s.col] = string(r)
	if w == 2 && s.col+1 < s.cols {
		s.cells[s.row][s.col+1] = ""
	}
	s.col += w
}

func csiParams(params string) []int {
	params = strings.TrimLeft(params, "?><!")
	if params == "" {
		return nil
	}
	parts := strings.Split(params, ";")
	out := make([]int, len(parts))
	for i, p := range parts {
		if p == "" {
			continue
		}
		if n, err := strconv.Atoi(p); err == nil {
			out[i] = n
		}
	}
	return out
}

func (s *ptyScreen) handleCSI(params string, final byte) {
	nums := csiParams(params)
	arg := func(i, def int) int {
		if i < len(nums) && nums[i] > 0 {
			return nums[i]
		}
		return def
	}
	switch final {
	case 'H', 'f':
		s.row = arg(0, 1) - 1
		s.col = arg(1, 1) - 1
		if s.row < 0 {
			s.row = 0
		}
		if s.row >= s.rows {
			s.row = s.rows - 1
		}
		if s.col < 0 {
			s.col = 0
		}
		if s.col >= s.cols {
			s.col = s.cols - 1
		}
	case 'J':
		if len(nums) == 0 || nums[0] == 2 || nums[0] == 3 {
			s.clear()
		}
	case 'K':
		if s.row >= 0 && s.row < s.rows {
			for x := s.col; x < s.cols; x++ {
				if x >= 0 {
					s.cells[s.row][x] = " "
				}
			}
		}
	case 'A':
		s.row -= arg(0, 1)
		if s.row < 0 {
			s.row = 0
		}
	case 'B':
		s.row += arg(0, 1)
		if s.row >= s.rows {
			s.row = s.rows - 1
		}
	case 'C':
		s.col += arg(0, 1)
		if s.col >= s.cols {
			s.col = s.cols - 1
		}
	case 'D':
		s.col -= arg(0, 1)
		if s.col < 0 {
			s.col = 0
		}
	case 'G':
		s.col = arg(0, 1) - 1
		if s.col < 0 {
			s.col = 0
		}
		if s.col >= s.cols {
			s.col = s.cols - 1
		}
	}
}

func (s *ptyScreen) feed(data string) {
	if data == "" {
		return
	}
	buf := append(s.pending, []byte(data)...)
	s.pending = nil
	for i := 0; i < len(buf); {
		b := buf[i]
		if b == 0x1b {
			if i+1 >= len(buf) {
				s.pending = append([]byte(nil), buf[i:]...)
				break
			}
			if buf[i+1] == '[' {
				j := i + 2
				for j < len(buf) && !(buf[j] >= 0x40 && buf[j] <= 0x7e) {
					j++
				}
				if j >= len(buf) {
					s.pending = append([]byte(nil), buf[i:]...)
					break
				}
				s.handleCSI(string(buf[i+2:j]), buf[j])
				i = j + 1
				continue
			}
			i += 2
			continue
		}
		if b == '\r' {
			s.col = 0
			i++
			continue
		}
		if b == '\n' {
			s.row++
			if s.row >= s.rows {
				s.row = s.rows - 1
			}
			i++
			continue
		}
		if b == '\b' {
			if s.col > 0 {
				s.col--
			}
			i++
			continue
		}
		if b < 0x20 || b == 0x7f {
			i++
			continue
		}
		r, size := utf8.DecodeRune(buf[i:])
		if r == utf8.RuneError && size == 1 {
			if !utf8.FullRune(buf[i:]) {
				s.pending = append([]byte(nil), buf[i:]...)
				break
			}
			i++
			continue
		}
		s.putRune(r)
		i += size
	}
	s.history.WriteString(s.text())
	s.history.WriteByte('\n')
}

func TestRTUIRealTerminalPTY(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("PTY integration test is Linux-only in Stage 1")
	}
	scriptBin, err := exec.LookPath("script")
	if err != nil {
		t.Skip("script(1) not available")
	}
	if _, err := os.Stat("go.mod"); err != nil {
		t.Skip("PTY end-to-end test requires repository root")
	}
	workDir := t.TempDir()
	exe := filepath.Join(workDir, "za-rtui-pty")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build za test binary: %v\n%s", err, out)
	}

	normalScript := filepath.Join(workDir, "normal.za")
	if err := os.WriteFile(normalScript, []byte(
		"rt::open()\n"+
			"l = rt::create(\"label\")\n"+
			"rt::set(l, map(.text \"PTY界\", .x 1, .y 1, .width 8, .height 1))\n"+
			"rt::add(0, l)\n"+
			"rt::render()\n"+
			"rt::close()\n"+
			"println \"RESTORED\"\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	runScript := func(scriptPath string) (string, error) {
		logPath := filepath.Join(workDir, filepath.Base(scriptPath)+".log")
		cmd := exec.Command(scriptBin, "-qec", "stty rows 8 cols 20; \""+exe+"\" \""+scriptPath+"\"", logPath)
		cmd.Dir = workDir
		out, err := cmd.CombinedOutput()
		logData, _ := os.ReadFile(logPath)
		return string(out) + string(logData), err
	}
	out, err := runScript(normalScript)
	if err != nil {
		t.Fatalf("normal PTY run failed: %v\n%s", err, out)
	}
	for _, want := range []string{"\x1b[?1049h", "\x1b[?1000h", "\x1b[?1006h", "PTY界", "\x1b[?25l", "\x1b[?25h", "\x1b[?1000l", "\x1b[?1049l", "RESTORED"} {
		if !strings.Contains(out, want) {
			t.Fatalf("normal PTY output missing %q\n%q", want, out)
		}
	}

	throwScript := filepath.Join(workDir, "throw.za")
	if err := os.WriteFile(throwScript, []byte(
		"rt::open()\n"+
			"rt::put(1, 1, \"ERR\")\n"+
			"rt::render()\n"+
			"throw \"boom\"\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = runScript(throwScript)
	if err == nil {
		t.Fatalf("throw PTY run unexpectedly succeeded: %s", out)
	}
	for _, want := range []string{"\x1b[?1049h", "\x1b[?1000h", "\x1b[?1006h", "\x1b[?25l", "\x1b[?25h", "\x1b[?1000l", "\x1b[?1049l"} {
		if !bytes.Contains([]byte(out), []byte(want)) {
			t.Fatalf("throw PTY output missing restore sequence %q\n%q", want, out)
		}
	}

	// Manual RTUI FPS/throughput benchmark example smoke test.
	fpsScript, err := filepath.Abs(filepath.Join("eg", "rt", "fps", "fps.za"))
	if err != nil {
		t.Fatal(err)
	}
	fpsLog := filepath.Join(workDir, "fps.log")
	fpsCmd := exec.Command(scriptBin, "-qec", "stty rows 20 cols 50; \""+exe+"\" \""+fpsScript+"\" both 0.15 20 4", fpsLog)
	fpsCmd.Dir = workDir
	fpsOut, err := fpsCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fps benchmark PTY run failed: %v\n%s", err, fpsOut)
	}
	fpsLogData, _ := os.ReadFile(fpsLog)
	fpsText := string(fpsOut) + string(fpsLogData)
	for _, want := range []string{
		"\x1b[?1049l", "\x1b[?25h", "\x1b[?1000l", "\x1b[?1006l",
		"RTUI FPS benchmark", "payload: 20x4 = 80 printable ASCII characters/frame",
		"manual:", "widgets:", "fps |", "chars/s",
	} {
		if !strings.Contains(fpsText, want) {
			t.Fatalf("fps benchmark PTY output missing %q", want)
		}
	}

	// Interactive filebrowser edit-box flow under a real PTY: open editor,
	// save, cancel, long-file scrolling, and terminal/mouse restoration.
	fbScript, err := filepath.Abs(filepath.Join("eg", "rt", "filebrowser", "filebrowser.za"))
	if err != nil {
		t.Fatal(err)
	}
	fbDir := filepath.Join(workDir, "filebrowser-dir")
	if err := os.MkdirAll(fbDir, 0o755); err != nil {
		t.Fatal(err)
	}
	notePath := filepath.Join(fbDir, "a.txt")
	if err := os.WriteFile(notePath, []byte("first\nsecond\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	longPath := filepath.Join(fbDir, "long.txt")
	var longContent strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&longContent, "line%02d\n", i)
	}
	if err := os.WriteFile(longPath, []byte(longContent.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	fbLog := filepath.Join(workDir, "filebrowser.log")
	resizeMarker := filepath.Join(workDir, "resize-marker")
	fbShell := "stty rows 24 cols 90; ( while [ ! -f \"" + resizeMarker + "\" ]; do sleep 0.02; done; stty rows 18 cols 70 < /dev/tty ) >/dev/null 2>&1 & \"" + exe + "\" \"" + fbScript + "\" \"" + fbDir + "\""
	fbCmd := exec.Command(scriptBin, "-qec", fbShell, fbLog)
	fbCmd.Dir = workDir
	fbCmd.Env = append(os.Environ(), "TERM=xterm-256color")
	fbStdin, err := fbCmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	fbStdout, err := fbCmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := fbCmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if fbCmd.Process != nil {
			_ = fbCmd.Process.Kill()
		}
	}()
	var fbMu sync.Mutex
	var fbOut bytes.Buffer
	go func() {
		buf := make([]byte, 4096)
		for {
			n, rerr := fbStdout.Read(buf)
			if n > 0 {
				fbMu.Lock()
				fbOut.Write(buf[:n])
				fbMu.Unlock()
			}
			if rerr != nil {
				return
			}
		}
	}()
	dsrCount := 0
	fbScreen := newPTYScreen(30, 100)
	fbFed := 0
	waitFB := func(offset int, want string) int {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			fbMu.Lock()
			text := fbOut.String()
			fbMu.Unlock()
			if len(text) > fbFed {
				fbScreen.feed(text[fbFed:])
				fbFed = len(text)
			}
			if c := strings.Count(text, "\x1b[6n"); c > dsrCount {
				dsrCount = c
				_, _ = fbStdin.Write([]byte("\x1b[1;1R"))
			}
			if len(text) > offset && strings.Contains(fbScreen.text(), want) {
				return len(text)
			}
			time.Sleep(10 * time.Millisecond)
		}
		fbMu.Lock()
		text := fbOut.String()
		fbMu.Unlock()
		t.Fatalf("filebrowser PTY timed out waiting for %q after offset %d\n%q", want, offset, text)
		return offset
	}
	waitFile := func(path, want string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if data, rerr := os.ReadFile(path); rerr == nil && string(data) == want {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		data, _ := os.ReadFile(path)
		t.Fatalf("file %s content = %q, want %q", path, string(data), want)
	}
	off := waitFB(0, "Directory:")
	_, _ = fbStdin.Write([]byte("\x1b[B"))
	off = waitFB(off, "Size: 13 B")
	_, _ = fbStdin.Write([]byte("\x1b[<0;85;2M\x1b[<0;85;2m"))
	off = waitFB(off, "Cancel (Esc)")
	if scr := fbScreen.text(); !strings.Contains(scr, "Edit: ") || !strings.Contains(scr, "Save (Ctrl-S)") {
		t.Fatalf("filebrowser edit screen missing expected controls: %q", scr)
	}
	_, _ = fbStdin.Write([]byte("X\x13"))
	waitFile(notePath, "first\nsecond\nX")
	off = waitFB(off, "Directory:")
	// Cancel with Escape after editing.
	_, _ = fbStdin.Write([]byte("\x1b[<0;85;2M\x1b[<0;85;2m"))
	off = waitFB(off, "Edit: ")
	_, _ = fbStdin.Write([]byte("Y\x1b"))
	waitFile(notePath, "first\nsecond\nX")
	off = waitFB(off, "edit cancelled")
	if !strings.Contains(fbScreen.text(), "Directory:") {
		t.Fatalf("filebrowser cancel screen missing directory view: %q", fbScreen.text())
	}
	// Select long.txt, open the edit box, and confirm it scrolls to the cursor
	// at the end of the file rather than showing the first lines.
	_, _ = fbStdin.Write([]byte("\x1b[B"))
	off = waitFB(off, "Size: 280 B")
	_, _ = fbStdin.Write([]byte("\x1b[<0;85;2M\x1b[<0;85;2m"))
	off = waitFB(off, "line39")
	if !strings.Contains(fbScreen.text(), "Edit: ") {
		t.Fatalf("filebrowser long-file edit screen missing title: %q", fbScreen.text())
	}
	// Resize the PTY while the edit box has focus; the edit view must relayout
	// and remain usable for the save below.
	if err := os.WriteFile(resizeMarker, []byte("resize"), 0o644); err != nil {
		t.Fatal(err)
	}
	off = waitFB(off, "Edit: ")
	_, _ = fbStdin.Write([]byte("END\x13"))
	waitFile(longPath, longContent.String()+"END")
	off = waitFB(off, "Directory:")
	_ = off
	_, _ = fbStdin.Write([]byte("\x03"))
	_ = fbStdin.Close()
	if err := fbCmd.Wait(); err != nil {
		t.Fatalf("filebrowser interactive PTY failed: %v", err)
	}
	logData, _ := os.ReadFile(fbLog)
	for _, want := range []string{"\x1b[?1049h", "\x1b[?1000h", "\x1b[?1006h", "\x1b[?25l", "\x1b[?25h", "\x1b[?1000l", "\x1b[?1006l", "\x1b[?1049l"} {
		if !bytes.Contains(logData, []byte(want)) {
			t.Fatalf("filebrowser PTY log missing %q\n%q", want, string(logData))
		}
	}
	seen := string(logData) + "\n" + fbScreen.history.String()
	for _, want := range []string{"Directory:", "Edit: ", "first", "Save (Ctrl-S)"} {
		if !strings.Contains(seen, want) {
			t.Fatalf("filebrowser PTY screen history missing %q", want)
		}
	}
}

func TestRTUIMinesweeperPTY(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("PTY integration test is Linux-only")
	}
	scriptBin, err := exec.LookPath("script")
	if err != nil {
		t.Skip("script(1) not available")
	}
	if _, err := os.Stat("go.mod"); err != nil {
		t.Skip("PTY end-to-end test requires repository root")
	}
	gameScript, err := filepath.Abs(filepath.Join("eg", "rt", "minesweeper", "minesweeper.za"))
	if err != nil {
		t.Fatal(err)
	}
	workDir := t.TempDir()
	exe := filepath.Join(workDir, "za-minesweeper-pty")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build za test binary: %v\n%s", err, out)
	}
	logPath := filepath.Join(workDir, "minesweeper.log")
	shellCmd := "stty rows 20 cols 52; \"" + exe + "\" \"" + gameScript + "\""
	cmd := exec.Command(scriptBin, "-qec", shellCmd, logPath)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}()
	var mu sync.Mutex
	var out bytes.Buffer
	go func() {
		buf := make([]byte, 4096)
		for {
			n, rerr := stdout.Read(buf)
			if n > 0 {
				mu.Lock()
				out.Write(buf[:n])
				mu.Unlock()
			}
			if rerr != nil {
				return
			}
		}
	}()
	screen := newPTYScreen(30, 100)
	fed := 0
	dsrCount := 0
	waitGame := func(offset int, want string) int {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			text := out.String()
			mu.Unlock()
			if len(text) > fed {
				screen.feed(text[fed:])
				fed = len(text)
			}
			if c := strings.Count(text, "\x1b[6n"); c > dsrCount {
				dsrCount = c
				_, _ = stdin.Write([]byte("\x1b[1;1R"))
			}
			if len(text) > offset && strings.Contains(screen.text(), want) {
				return len(text)
			}
			time.Sleep(10 * time.Millisecond)
		}
		mu.Lock()
		text := out.String()
		mu.Unlock()
		t.Fatalf("minesweeper PTY timed out waiting for %q after offset %d\nscreen:\n%s\ntext:\n%q", want, offset, screen.text(), text)
		return offset
	}

	off := waitGame(0, "MINESWEEPER")
	if scr := screen.text(); !strings.Contains(scr, "Beginner") || !strings.Contains(scr, "Intermediate") ||
		!strings.Contains(scr, "Expert") || !strings.Contains(scr, "Quit") {
		t.Fatalf("minesweeper menu missing difficulty options: %q", scr)
	}
	// Selecting Expert in a 52x20 terminal must report a clear size error.
	_, _ = stdin.Write([]byte("\x1b[B\x1b[B\r"))
	off = waitGame(off, "needs terminal")
	if scr := screen.text(); !strings.Contains(scr, "MINESWEEPER") {
		t.Fatalf("minesweeper menu should remain after too-small difficulty: %q", scr)
	}
	// Move back to Beginner and start the game.
	_, _ = stdin.Write([]byte("\x1b[A\x1b[A\r"))
	off = waitGame(off, "Moves 0")
	if scr := screen.text(); !strings.Contains(scr, "■") || !strings.Contains(scr, "R5 C5") {
		t.Fatalf("minesweeper board did not start: %q", scr)
	}
	// Keyboard flag/unflag at the initial center cell.
	_, _ = stdin.Write([]byte("f"))
	off = waitGame(off, "Flags 1/10")
	if scr := screen.text(); !strings.Contains(scr, "⚑") {
		t.Fatalf("minesweeper keyboard flag missing Unicode flag glyph: %q", scr)
	}
	// Right-click the center tile (board x=18, y=6 for 52x20; center tile x=26, y=10).
	_, _ = stdin.Write([]byte("\x1b[<2;26;10M"))
	off = waitGame(off, "Flags 0/10")
	if scr := screen.text(); strings.Contains(scr, "⚑") {
		t.Fatalf("minesweeper right-click unflag failed: %q", scr)
	}
	// Left-click reveals the center cell; first reveal is guaranteed safe.
	_, _ = stdin.Write([]byte("\x1b[<0;26;10M"))
	off = waitGame(off, "Moves 3")
	_, _ = stdin.Write([]byte("\x1b[C"))
	off = waitGame(off, "R5 C6")
	_, _ = stdin.Write([]byte("r"))
	off = waitGame(off, "Moves 0")
	if scr := screen.text(); strings.Contains(scr, "⚑") || !strings.Contains(scr, "R5 C5") {
		t.Fatalf("minesweeper restart did not reset board/cursor: %q", scr)
	}
	_, _ = stdin.Write([]byte("m"))
	off = waitGame(off, "Select a board size")
	if scr := screen.text(); strings.Contains(scr, "■") {
		t.Fatalf("minesweeper board still visible after returning to menu: %q", scr)
	}
	_ = off
	_, _ = stdin.Write([]byte("q"))
	_ = stdin.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("minesweeper PTY failed: %v", err)
	}
	logData, _ := os.ReadFile(logPath)
	for _, want := range []string{
		"\x1b[?1049h", "\x1b[?1000h", "\x1b[?1006h", "\x1b[?25l",
		"\x1b[?25h", "\x1b[?1000l", "\x1b[?1006l", "\x1b[?1049l",
	} {
		if !bytes.Contains(logData, []byte(want)) {
			t.Fatalf("minesweeper PTY log missing restore sequence %q", want)
		}
	}
}

func TestRTUIMandelbrotPTY(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("PTY integration test is Linux-only")
	}
	scriptBin, err := exec.LookPath("script")
	if err != nil {
		t.Skip("script(1) not available")
	}
	if _, err := os.Stat("go.mod"); err != nil {
		t.Skip("PTY end-to-end test requires repository root")
	}
	mandelScript, err := filepath.Abs(filepath.Join("eg", "rt", "mandelbrot", "mandelbrot.za"))
	if err != nil {
		t.Fatal(err)
	}
	workDir := t.TempDir()
	exe := filepath.Join(workDir, "za-mandelbrot-pty")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build za test binary: %v\n%s", err, out)
	}
	logPath := filepath.Join(workDir, "mandelbrot.log")
	shellCmd := "stty rows 20 cols 50; \"" + exe + "\" \"" + mandelScript + "\" ascii"
	cmd := exec.Command(scriptBin, "-qec", shellCmd, logPath)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}()
	var mu sync.Mutex
	var out bytes.Buffer
	go func() {
		buf := make([]byte, 4096)
		for {
			n, rerr := stdout.Read(buf)
			if n > 0 {
				mu.Lock()
				out.Write(buf[:n])
				mu.Unlock()
			}
			if rerr != nil {
				return
			}
		}
	}()
	screen := newPTYScreen(30, 100)
	fed := 0
	dsrCount := 0
	waitMagic := func(offset int, want string) int {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			text := out.String()
			mu.Unlock()
			if len(text) > fed {
				screen.feed(text[fed:])
				fed = len(text)
			}
			if c := strings.Count(text, "\x1b[6n"); c > dsrCount {
				dsrCount = c
				_, _ = stdin.Write([]byte("\x1b[1;1R"))
			}
			if len(text) > offset && strings.Contains(screen.text(), want) {
				return len(text)
			}
			time.Sleep(10 * time.Millisecond)
		}
		mu.Lock()
		text := out.String()
		mu.Unlock()
		t.Fatalf("mandelbrot PTY timed out waiting for %q after offset %d\nscreen:\n%s\ntext:\n%q", want, offset, screen.text(), text)
		return offset
	}

	off := waitMagic(0, "Mandelbrot | ascii 50x18")
	if scr := screen.text(); !strings.Contains(scr, "| ZOOM") {
		t.Fatalf("mandelbrot status wrong: %q", scr)
	}
	_, _ = stdin.Write([]byte("m"))
	off = waitMagic(off, "Mandelbrot | ansi 50x18")
	if scr := screen.text(); !strings.Contains(scr, "▀") {
		t.Fatalf("mandelbrot ansi mode missing half-block output: %q", scr)
	}
	_, _ = stdin.Write([]byte(" "))
	off = waitMagic(off, "PAUSED")
	_, _ = stdin.Write([]byte(" "))
	off = waitMagic(off, "| ZOOM")
	_ = off
	_, _ = stdin.Write([]byte("q"))
	_ = stdin.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("mandelbrot PTY failed: %v", err)
	}
	logData, _ := os.ReadFile(logPath)
	for _, want := range []string{
		"\x1b[?1049h", "\x1b[?1000h", "\x1b[?1006h", "\x1b[?25l",
		"\x1b[?25h", "\x1b[?1000l", "\x1b[?1006l", "\x1b[?1049l",
	} {
		if !bytes.Contains(logData, []byte(want)) {
			t.Fatalf("mandelbrot PTY log missing restore sequence %q", want)
		}
	}
	if !bytes.Contains(logData, []byte("\x1b[38;")) && !bytes.Contains(logData, []byte("\x1b[48;")) {
		t.Fatal("mandelbrot PTY log missing colour output")
	}
}

func TestRTUIMonPTY(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("PTY integration test is Linux-only")
	}
	scriptBin, err := exec.LookPath("script")
	if err != nil {
		t.Skip("script(1) not available")
	}
	if _, err := os.Stat("go.mod"); err != nil {
		t.Skip("PTY end-to-end test requires repository root")
	}
	monScript, err := filepath.Abs(filepath.Join("eg", "rt", "mon", "mon.za"))
	if err != nil {
		t.Fatal(err)
	}
	workDir := t.TempDir()
	exe := filepath.Join(workDir, "za-mon-pty")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build za mon PTY binary: %v\n%s", err, out)
	}
	logPath := filepath.Join(workDir, "mon.log")
	resizeMarker := filepath.Join(workDir, "resize-marker")
	shellCmd := "stty rows 30 cols 100; ( while [ ! -f \"" + resizeMarker + "\" ]; do sleep 0.02; done; stty rows 24 cols 80 < /dev/tty ) >/dev/null 2>&1 & \"" + exe + "\" \"" + monScript + "\""
	cmd := exec.Command(scriptBin, "-qec", shellCmd, logPath)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}()
	var mu sync.Mutex
	var out bytes.Buffer
	go func() {
		buf := make([]byte, 4096)
		for {
			n, rerr := stdout.Read(buf)
			if n > 0 {
				mu.Lock()
				out.Write(buf[:n])
				mu.Unlock()
			}
			if rerr != nil {
				return
			}
		}
	}()
	dsrCount := 0
	monScreen := newPTYScreen(30, 100)
	monFed := 0
	pump := func() string {
		mu.Lock()
		text := out.String()
		mu.Unlock()
		if len(text) > monFed {
			monScreen.feed(text[monFed:])
			monFed = len(text)
		}
		if c := strings.Count(text, "\x1b[6n"); c > dsrCount {
			dsrCount = c
			_, _ = stdin.Write([]byte("\x1b[1;1R"))
		}
		return text
	}
	waitFor := func(offset int, want string) int {
		t.Helper()
		deadline := time.Now().Add(6 * time.Second)
		for time.Now().Before(deadline) {
			text := pump()
			if len(text) > offset && strings.Contains(monScreen.text(), want) {
				return len(text)
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("mon PTY timed out waiting for %q after offset %d\n%q", want, offset, monScreen.text())
		return offset
	}
	waitGone := func(offset int, want string) int {
		t.Helper()
		deadline := time.Now().Add(6 * time.Second)
		for time.Now().Before(deadline) {
			text := pump()
			if len(text) > offset && !strings.Contains(monScreen.text(), want) {
				return len(text)
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("mon PTY timed out waiting for %q to disappear\n%q", want, monScreen.text())
		return offset
	}

	off := waitFor(0, "Za Monitor")
	off = waitFor(off, "View")
	off = waitFor(off, "F10 menu")
	off = waitFor(off, "slip")
	off = waitFor(off, "avg")
	off = waitFor(off, "1 Overview")
	off = waitFor(off, "Processes")
	off = waitFor(off, "Mem")
	off = waitFor(off, "Net")

	// Menubar opens View menu and closes on Escape.
	_, _ = stdin.Write([]byte("\x1bv"))
	off = waitFor(off, "Memory")
	_, _ = stdin.Write([]byte("\x1b"))
	off = waitGone(off, "Memory")

	// F10 opens and closes the selected menu without an Alt mnemonic.
	_, _ = stdin.Write([]byte("\x1b[21~"))
	off = waitFor(off, "Memory")
	_, _ = stdin.Write([]byte("\x1b[21~"))
	off = waitGone(off, "Memory")

	// Pause and resume.
	_, _ = stdin.Write([]byte("p"))
	off = waitFor(off, "PAUSED")
	_, _ = stdin.Write([]byte("p"))
	off = waitGone(off, "PAUSED")

	// Set timeout through the retained input prompt.
	_, _ = stdin.Write([]byte("t"))
	off = waitFor(off, "Timeout (ms)")
	_, _ = stdin.Write([]byte("\x152000\r"))
	off = waitFor(off, "2000ms")

	// Toggle CPU display controls and restore them.
	_, _ = stdin.Write([]byte("D"))
	time.Sleep(250 * time.Millisecond)
	off = waitFor(off, "CPU")
	_, _ = stdin.Write([]byte("D"))
	time.Sleep(250 * time.Millisecond)
	off = waitFor(off, "CPU")
	_, _ = stdin.Write([]byte("B"))
	off = waitGone(off, "C0")
	_, _ = stdin.Write([]byte("B"))
	off = waitFor(off, "C0")
	_, _ = stdin.Write([]byte("T"))
	time.Sleep(200 * time.Millisecond)
	_, _ = stdin.Write([]byte("T"))
	off = waitFor(off, "CPU")

	// Detail views.
	_, _ = stdin.Write([]byte("2"))
	off = waitFor(off, "CPU Details")
	_, _ = stdin.Write([]byte("3"))
	off = waitFor(off, "Memory Details")
	off = waitFor(off, "Slab Top 5")
	_, _ = stdin.Write([]byte("4"))
	off = waitFor(off, "USE%")
	_, _ = stdin.Write([]byte("5"))
	off = waitFor(off, "scale log")
	_, _ = stdin.Write([]byte("g"))
	off = waitFor(off, "scale linear")
	_, _ = stdin.Write([]byte("g"))
	off = waitFor(off, "scale log")
	_, _ = stdin.Write([]byte("6"))
	off = waitFor(off, "Regex filter")
	_, _ = stdin.Write([]byte("7"))
	off = waitFor(off, "Hostname")
	off = waitFor(off, "Filesystem diagnostics")
	_, _ = stdin.Write([]byte("1"))
	off = waitFor(off, "CPU")

	// Process sorting and detail modal.
	_, _ = stdin.Write([]byte("6"))
	off = waitFor(off, "Processes  sort user")
	_, _ = stdin.Write([]byte("s"))
	off = waitFor(off, "Processes  sort sys")
	_, _ = stdin.Write([]byte("S"))
	off = waitFor(off, "Processes  sort sys ↑")
	_, _ = stdin.Write([]byte("e"))
	off = waitFor(off, "Process Details")
	off = waitFor(off, "Command:")
	_, _ = stdin.Write([]byte("\t\r"))
	off = waitFor(off, "Confirm SIGINT")
	off = waitFor(off, "Send SIGINT")
	_, _ = stdin.Write([]byte("\x1b"))
	off = waitGone(off, "Confirm SIGINT")

	// F5 toggles the process tree view; branches are expanded by default.
	_, _ = stdin.Write([]byte("\x1b[15~"))
	off = waitFor(off, "Processes  tree")
	off = waitFor(off, "├─")
	_, _ = stdin.Write([]byte("\x1b[15~"))
	off = waitFor(off, "Processes  sort")

	// Filter processes with a regular expression and apply with Enter.
	_, _ = stdin.Write([]byte("f"))
	_, _ = stdin.Write([]byte("bash\r"))
	off = waitFor(off, "f:bash")
	_, _ = stdin.Write([]byte("F"))
	off = waitGone(off, "f:bash")

	// Interface prompt opens and closes on Escape.
	_, _ = stdin.Write([]byte("i"))
	off = waitFor(off, "Network interface")
	_, _ = stdin.Write([]byte("\x1b"))
	off = waitGone(off, "Network interface:")

	// Help overlay opens and closes on any key.
	_, _ = stdin.Write([]byte("h"))
	off = waitFor(off, "Key controls")
	_, _ = stdin.Write([]byte("x"))
	off = waitGone(off, "Key controls")

	// Resize redraws at the smaller dimensions.
	if err := os.WriteFile(resizeMarker, []byte("resize"), 0o644); err != nil {
		t.Fatal(err)
	}
	off = waitFor(off, "Za Monitor")
	_ = off

	_, _ = stdin.Write([]byte("q"))
	_ = stdin.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("mon PTY failed: %v", err)
	}
	logData, _ := os.ReadFile(logPath)
	for _, want := range []string{
		"\x1b[?1049h", "\x1b[?1000h", "\x1b[?1006h", "\x1b[?25l",
		"\x1b[?25h", "\x1b[?1000l", "\x1b[?1006l", "\x1b[?1049l",
	} {
		if !bytes.Contains(logData, []byte(want)) {
			t.Fatalf("mon PTY log missing %q", want)
		}
	}
	seen := string(logData) + "\n" + monScreen.history.String()
	for _, want := range []string{
		"Za Monitor", "CPU", "Mem", "Disk", "Net", "Processes",
		"Key controls", "PAUSED", "2000ms", "f:bash",
		"CPU Details", "Memory Details", "Slab Top 5", "USE%",
		"scale log", "scale linear", "Regex filter", "Hostname",
		"Filesystem diagnostics", "Network interface",
		"■ usr", "■ sys", "┈", "Process Details", "Command:",
		"Confirm SIGINT", "Send SIGINT",
		"Processes  sort sys", "Processes  tree", "Memory", "⣀", "CPU%▼",
	} {
		if !strings.Contains(seen, want) {
			t.Fatalf("mon PTY screen history missing %q", want)
		}
	}
}

func TestRTUIThemeGalleryPTY(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("PTY integration test is Linux-only")
	}
	scriptBin, err := exec.LookPath("script")
	if err != nil {
		t.Skip("script(1) not available")
	}
	if _, err := os.Stat("go.mod"); err != nil {
		t.Skip("PTY end-to-end test requires repository root")
	}
	galleryScript, err := filepath.Abs(filepath.Join("eg", "rt", "themegallery", "themegallery.za"))
	if err != nil {
		t.Fatal(err)
	}
	workDir := t.TempDir()
	exe := filepath.Join(workDir, "za-theme-pty")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build za test binary: %v\n%s", err, out)
	}
	logPath := filepath.Join(workDir, "themegallery.log")
	resizeMarker := filepath.Join(workDir, "resize-marker")
	shellCmd := "stty rows 30 cols 100; ( while [ ! -f \"" + resizeMarker + "\" ]; do sleep 0.02; done; stty rows 24 cols 90 < /dev/tty ) >/dev/null 2>&1 & \"" + exe + "\" \"" + galleryScript + "\""
	cmd := exec.Command(scriptBin, "-qec", shellCmd, logPath)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}()
	var mu sync.Mutex
	var out bytes.Buffer
	go func() {
		buf := make([]byte, 4096)
		for {
			n, rerr := stdout.Read(buf)
			if n > 0 {
				mu.Lock()
				out.Write(buf[:n])
				mu.Unlock()
			}
			if rerr != nil {
				return
			}
		}
	}()
	dsrCount := 0
	galleryScreen := newPTYScreen(30, 100)
	galleryFed := 0
	waitFor := func(offset int, want string) int {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			text := out.String()
			mu.Unlock()
			if len(text) > galleryFed {
				galleryScreen.feed(text[galleryFed:])
				galleryFed = len(text)
			}
			if c := strings.Count(text, "\x1b[6n"); c > dsrCount {
				dsrCount = c
				_, _ = stdin.Write([]byte("\x1b[1;1R"))
			}
			if len(text) > offset && strings.Contains(galleryScreen.text(), want) {
				return len(text)
			}
			time.Sleep(10 * time.Millisecond)
		}
		mu.Lock()
		text := out.String()
		mu.Unlock()
		t.Fatalf("themegallery PTY timed out waiting for %q after offset %d\n%q", want, offset, text)
		return offset
	}

	off := waitFor(0, "RTUI Theme Gallery")
	_, _ = stdin.Write([]byte("n"))
	off = waitFor(off, "theme: Midnight")
	_, _ = stdin.Write([]byte("n"))
	off = waitFor(off, "theme: Paper")
	_, _ = stdin.Write([]byte("n"))
	off = waitFor(off, "theme: Amber CRT")
	_, _ = stdin.Write([]byte("n"))
	off = waitFor(off, "theme: Mono Slate")
	_, _ = stdin.Write([]byte("n"))
	off = waitFor(off, "theme: Legacy TUI")
	_, _ = stdin.Write([]byte("p"))
	off = waitFor(off, "theme: Mono Slate")
	_, _ = stdin.Write([]byte("d"))
	off = waitFor(off, "theme: Default")

	// Exercise the menubar: Alt+F opens File globally, switch to Themes, open
	// the Presets submenu, choose Midnight, then restore Default from the app key.
	_, _ = stdin.Write([]byte("\x1bf"))
	off = waitFor(off, "ault Theme")
	_, _ = stdin.Write([]byte("\x1b[C"))
	off = waitFor(off, "isabled Sample")
	_, _ = stdin.Write([]byte("\x1b[C"))
	off = waitFor(off, "egacy TUI")
	_, _ = stdin.Write([]byte("\x1b[B"))
	_, _ = stdin.Write([]byte("\r"))
	off = waitFor(off, "theme: Midnight")
	_, _ = stdin.Write([]byte("d"))
	off = waitFor(off, "theme: Default")

	_, _ = stdin.Write([]byte("m"))
	off = waitFor(off, "Theme Dialog")
	_, _ = stdin.Write([]byte("n"))
	off = waitFor(off, "theme: Midnight")
	if err := os.WriteFile(resizeMarker, []byte("resize"), 0o644); err != nil {
		t.Fatal(err)
	}
	off = waitFor(off, "Theme Dialog")
	_, _ = stdin.Write([]byte("\x1b"))
	off = waitFor(off, "RTUI Theme Gallery")
	_, _ = stdin.Write([]byte("e"))
	off = waitFor(off, "Paste or type UTF-8 below:")
	pasteText := "PASTE界🚀e\u0301\n次行🇺🇸"
	_, _ = stdin.Write([]byte("\x1b[200~" + pasteText + "\x1b[201~"))
	off = waitFor(off, "次行🇺🇸")
	if !strings.Contains(galleryScreen.text(), "PASTE界🚀") {
		t.Fatalf("themegallery paste screen missing first line: %q", galleryScreen.text())
	}
	_, _ = stdin.Write([]byte("\x03"))
	_ = stdin.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("themegallery PTY failed: %v", err)
	}
	_ = off
	logData, _ := os.ReadFile(logPath)
	for _, want := range []string{
		"\x1b[?1049h", "\x1b[?1000h", "\x1b[?1006h", "\x1b[?25l",
		"\x1b[?25h", "\x1b[?1000l", "\x1b[?1006l", "\x1b[?1049l",
	} {
		if !bytes.Contains(logData, []byte(want)) {
			t.Fatalf("themegallery PTY log missing %q", want)
		}
	}
	seen := string(logData) + "\n" + galleryScreen.history.String()
	for _, want := range []string{
		"RTUI Theme Gallery", "主题画廊", "Semantic Roles", "Unicode & Charts",
		"UTF-8: café Привет 日本語 한글", "Combining: e\u0301 a\u0308 n\u0303 · ＡＢ",
		"Theme Dialog", "mode: truecolor", "mode: 256", "mode: 16", "mode: mono",
		"Paste or type UTF-8 below:", "Emoji: 🐨 🍎 🚀 ✨ 🏴󠁧󠁢󠁥󠁮󠁧󠁿",
		"PASTE界🚀", "次行🇺🇸",
		"ault Theme", "isabled Sample",
	} {
		if !strings.Contains(seen, want) {
			t.Fatalf("themegallery PTY screen history missing %q", want)
		}
	}
}
