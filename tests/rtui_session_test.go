package main

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeRTUITerminal struct {
	width, height int
	writes        []string
	events        []string
	inputCh       chan []byte
	inputStarted  chan struct{}

	raw          bool
	alt          bool
	mouse        bool
	cursorHidden bool

	failRaw   bool
	failAlt   bool
	failHide  bool
	failMouse bool
	sizeErr   error
}

func newFakeRTUITerminal(w, h int) *fakeRTUITerminal {
	return &fakeRTUITerminal{width: w, height: h, inputCh: make(chan []byte, 64)}
}

func (f *fakeRTUITerminal) feedInput(s string) {
	if f.inputCh == nil {
		f.inputCh = make(chan []byte, 64)
	}
	f.inputCh <- []byte(s)
}

func (f *fakeRTUITerminal) readInput(timeoutMs int) ([]byte, bool, error) {
	if f.inputStarted != nil {
		select {
		case f.inputStarted <- struct{}{}:
		default:
		}
	}
	if f.inputCh == nil {
		return nil, false, nil
	}
	if timeoutMs == 0 {
		select {
		case data := <-f.inputCh:
			return data, true, nil
		default:
			return nil, false, nil
		}
	}
	if timeoutMs < 0 {
		data := <-f.inputCh
		return data, true, nil
	}
	timer := time.NewTimer(time.Duration(timeoutMs) * time.Millisecond)
	defer timer.Stop()
	select {
	case data := <-f.inputCh:
		return data, true, nil
	case <-timer.C:
		return nil, false, nil
	}
}

func (f *fakeRTUITerminal) size() (int, int, error) {
	f.events = append(f.events, "size")
	if f.sizeErr != nil {
		return 0, 0, f.sizeErr
	}
	return f.width, f.height, nil
}

func (f *fakeRTUITerminal) write(p []byte) error {
	f.writes = append(f.writes, string(append([]byte(nil), p...)))
	return nil
}

func (f *fakeRTUITerminal) enterRaw() error {
	f.events = append(f.events, "enterRaw")
	if f.failRaw {
		return errors.New("raw failed")
	}
	f.raw = true
	return nil
}

func (f *fakeRTUITerminal) leaveRaw() error {
	f.events = append(f.events, "leaveRaw")
	f.raw = false
	return nil
}

func (f *fakeRTUITerminal) enterAlt() error {
	f.events = append(f.events, "enterAlt")
	if f.failAlt {
		return errors.New("alt failed")
	}
	f.alt = true
	return nil
}

func (f *fakeRTUITerminal) leaveAlt() error {
	f.events = append(f.events, "leaveAlt")
	f.alt = false
	return nil
}

func (f *fakeRTUITerminal) enableMouse() error {
	f.events = append(f.events, "enableMouse")
	if f.failMouse {
		return errors.New("mouse failed")
	}
	f.mouse = true
	return nil
}

func (f *fakeRTUITerminal) disableMouse() error {
	f.events = append(f.events, "disableMouse")
	f.mouse = false
	return nil
}

func (f *fakeRTUITerminal) hideCursor() error {
	f.events = append(f.events, "hideCursor")
	if f.failHide {
		return errors.New("hide failed")
	}
	f.cursorHidden = true
	return nil
}

func (f *fakeRTUITerminal) showCursor() error {
	f.events = append(f.events, "showCursor")
	f.cursorHidden = false
	return nil
}

func resetRTUITestState() {
	rtuiRestoreAtExit()
}

func TestRTUISessionLifecycle(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()

	if err := rtuiSessionRender(); err == nil || !strings.Contains(err.Error(), "not open") {
		t.Fatalf("render without session error = %v", err)
	}

	fake := newFakeRTUITerminal(10, 4)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatalf("open: %v", err)
	}
	if !fake.raw || !fake.alt || !fake.cursorHidden {
		t.Fatalf("terminal state after open: raw=%v alt=%v cursorHidden=%v", fake.raw, fake.alt, fake.cursorHidden)
	}
	if err := rtuiOpenWithTerminal(newFakeRTUITerminal(5, 5)); !errors.Is(err, errRTUIAlreadyOpen) {
		t.Fatalf("second open error = %v, want already open", err)
	}

	w, h, err := rtuiSessionSize()
	if err != nil || w != 10 || h != 4 {
		t.Fatalf("size = %d,%d,%v", w, h, err)
	}
	n, err := rtuiSessionPut(1, 1, "hello")
	if err != nil || n != 5 {
		t.Fatalf("put = %d,%v", n, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatalf("render: %v", err)
	}
	joined := strings.Join(fake.writes, "")
	if !strings.Contains(joined, "hello") {
		t.Fatalf("render output missing text: %q", joined)
	}
	if !fake.mouse {
		t.Fatal("mouse reporting should be enabled while the RTUI session owns the terminal")
	}

	if err := rtuiCloseSession(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if fake.raw || fake.alt || fake.cursorHidden || fake.mouse {
		t.Fatalf("terminal not restored: raw=%v alt=%v cursorHidden=%v mouse=%v", fake.raw, fake.alt, fake.cursorHidden, fake.mouse)
	}
	if err := rtuiCloseSession(); err != nil {
		t.Fatalf("second close should be idempotent: %v", err)
	}
	if rtuiSessionActive() {
		t.Fatal("session still active after close")
	}
}

func TestRTUISessionOpenFailuresRollback(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()

	fake := newFakeRTUITerminal(20, 5)
	fake.failRaw = true
	if err := rtuiOpenWithTerminal(fake); err == nil {
		t.Fatal("expected raw failure")
	}
	if fake.raw || fake.alt || rtuiSessionActive() {
		t.Fatal("state left behind after raw failure")
	}

	fake = newFakeRTUITerminal(20, 5)
	fake.failAlt = true
	if err := rtuiOpenWithTerminal(fake); err == nil {
		t.Fatal("expected alternate-screen failure")
	}
	if fake.raw || fake.alt || rtuiSessionActive() {
		t.Fatal("state left behind after alt failure")
	}

	fake = newFakeRTUITerminal(20, 5)
	fake.failHide = true
	if err := rtuiOpenWithTerminal(fake); err == nil {
		t.Fatal("expected cursor-hide failure")
	}
	if fake.raw || fake.alt || fake.cursorHidden || rtuiSessionActive() {
		t.Fatal("state left behind after hide failure")
	}

	fake = newFakeRTUITerminal(20, 5)
	fake.failMouse = true
	if err := rtuiOpenWithTerminal(fake); err == nil {
		t.Fatal("expected mouse-enable failure")
	}
	if fake.raw || fake.alt || fake.cursorHidden || fake.mouse || rtuiSessionActive() {
		t.Fatal("state left behind after mouse failure")
	}

	fake = newFakeRTUITerminal(0, 0)
	if err := rtuiOpenWithTerminal(fake); err == nil {
		t.Fatal("expected invalid size failure")
	}
	if rtuiSessionActive() {
		t.Fatal("invalid size left session active")
	}
}

func TestRTUISessionResizeAndEmergencyRestore(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()

	fake := newFakeRTUITerminal(5, 2)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := rtuiSessionPut(1, 1, "a"); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	fake.width, fake.height = 9, 3
	if w, h, err := rtuiSessionSize(); err != nil || w != 9 || h != 3 {
		t.Fatalf("resized size = %d,%d,%v", w, h, err)
	}
	if _, err := rtuiSessionPut(1, 1, "b"); err != nil {
		t.Fatal(err)
	}
	before := len(fake.writes)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if len(fake.writes) <= before {
		t.Fatal("expected render after resize")
	}
	if !strings.Contains(fake.writes[len(fake.writes)-1], "\x1b[2J") {
		t.Fatalf("resize render was not full redraw: %q", fake.writes[len(fake.writes)-1])
	}

	rtuiRestoreAtExit()
	if fake.raw || fake.alt || fake.cursorHidden || rtuiSessionActive() {
		t.Fatal("emergency restore did not restore terminal")
	}
	rtuiRestoreAtExit()
}

func TestRTUISessionClearInvalidateAndNoSessionErrors(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()

	if _, err := rtuiSessionPut(1, 1, "x"); err == nil {
		t.Fatal("put without session should fail")
	}
	if err := rtuiSessionClear(); err == nil {
		t.Fatal("clear without session should fail")
	}
	if err := rtuiSessionInvalidate(); err == nil {
		t.Fatal("invalidate without session should fail")
	}
	var w, h int
	if _, _, err := rtuiSessionSize(); err == nil {
		t.Fatal("size without session should fail")
	}

	fake := newFakeRTUITerminal(4, 1)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	if _, err := rtuiSessionPut(1, 1, "abcd"); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionClear(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.writes[len(fake.writes)-1], "    ") {
		t.Fatalf("clear did not blank cells: %q", fake.writes[len(fake.writes)-1])
	}
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	before := len(fake.writes)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if len(fake.writes) != before+1 || !strings.Contains(fake.writes[len(fake.writes)-1], "\x1b[2J") {
		t.Fatal("invalidate did not force full redraw")
	}
	w, h, err := rtuiSessionSize()
	if err != nil || w != 4 || h != 1 {
		t.Fatalf("size = %d,%d,%v", w, h, err)
	}
}

func TestRTUIStdlibRegistration(t *testing.T) {
	buildStandardLib()
	cat := activeStdCategory("rt")
	if cat == nil {
		t.Fatal("rt category not registered")
	}
	names := []string{
		"open", "close", "size", "clear", "put", "render", "invalidate",
		"color_rgb", "color_index", "theme_default", "theme_set", "theme_get",
		"create", "set", "get", "add", "remove", "poll", "focus", "focused", "post", "submit", "append",
		"theme_from_tui", "suspend", "resume", "from_md", "ansi_art", "ansi_art_file",
		"clipboard_set", "clipboard_get", "set_title", "notify", "synchronized_output",
		"bind_key", "unbind_key",
	}
	for _, name := range names {
		if cat.functions[name] == nil {
			t.Fatalf("missing namespace-local function rt::%s", name)
		}
		if fn, ok := lookupActiveStdCategoryFunction("rt::" + name); !ok || fn == nil {
			t.Fatalf("qualified function rt::%s did not resolve", name)
		}
		if name != "remove" && name != "append" && name != "resume" && stdlib[name] != nil {
			t.Fatalf("rt::%s must not occupy flat stdlib name %q", name, name)
		}
	}
	// rt::remove and rt::append are namespace-local; existing list functions stay untouched.
	if stdlib["remove"] == nil || stdlib["append"] == nil || stdlib["resume"] == nil {
		t.Fatal("existing flat remove()/append()/resume() was removed")
	}
	if _, ok := lookupActiveStdCategoryFunction("list::remove"); !ok {
		t.Fatal("existing list::remove() was removed")
	}
	if _, ok := lookupActiveStdCategoryFunction("list::append"); !ok {
		t.Fatal("existing list::append() was removed")
	}
	for _, old := range []string{
		"rtui_open", "rtui_close", "rtui_size", "rtui_clear", "rtui_put",
		"rtui_render", "rtui_invalidate", "rtui_color_rgb", "rtui_color_index",
		"rtui_theme_default", "rtui_theme_set", "rtui_theme_get", "rtui_create",
		"rtui_set", "rtui_get", "rtui_add", "rtui_remove",
	} {
		if stdlib[old] != nil {
			t.Fatalf("legacy prefixed stdlib function %q must not exist", old)
		}
	}
	for _, spec := range stdCategoryAliasSpecs {
		if spec.category == "rt" {
			t.Fatalf("RTUI functions must be namespace-local, not category aliases: %+v", spec)
		}
	}
}

func TestRTUIWidgetSetPreservesDifferentialOutput(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	label, _ := rtuiSessionCreateWidget("label")
	if err := rtuiSessionSetWidget(label, map[string]any{"x": 1, "y": 1, "width": 20, "height": 1, "text": "alpha"}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, label); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	firstEnd := len(fake.writes)
	firstBytes := 0
	for _, w := range fake.writes[:firstEnd] {
		firstBytes += len(w)
	}
	if firstBytes == 0 {
		t.Fatal("initial render wrote no bytes")
	}

	if err := rtuiSessionSetWidget(label, map[string]any{"text": "bravo"}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	diff := strings.Join(fake.writes[firstEnd:], "")
	if len(diff) == 0 {
		t.Fatal("widget update produced no terminal output")
	}
	if len(diff) >= firstBytes {
		t.Fatalf("widget update output=%d bytes, initial=%d bytes; expected differential output", len(diff), firstBytes)
	}
	if strings.Contains(diff, "\x1b[2J") {
		t.Fatalf("ordinary widget update forced a full clear: %q", diff)
	}
}

type blockingLifecycleTerminal struct {
	mu            sync.Mutex
	events        []string
	width, height int
	leaveRawStart chan struct{}
	allowLeaveRaw chan struct{}
}

func newBlockingLifecycleTerminal(w, h int, block bool) *blockingLifecycleTerminal {
	t := &blockingLifecycleTerminal{width: w, height: h, leaveRawStart: make(chan struct{}, 1)}
	if block {
		t.allowLeaveRaw = make(chan struct{})
	}
	return t
}

func (t *blockingLifecycleTerminal) record(s string) {
	t.mu.Lock()
	t.events = append(t.events, s)
	t.mu.Unlock()
}

func (t *blockingLifecycleTerminal) snapshot() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]string, len(t.events))
	copy(out, t.events)
	return out
}

func (t *blockingLifecycleTerminal) size() (int, int, error) { return t.width, t.height, nil }
func (t *blockingLifecycleTerminal) write(p []byte) error    { t.record("write"); return nil }
func (t *blockingLifecycleTerminal) enterRaw() error         { t.record("enterRaw"); return nil }
func (t *blockingLifecycleTerminal) enterAlt() error         { t.record("enterAlt"); return nil }
func (t *blockingLifecycleTerminal) leaveAlt() error         { t.record("leaveAlt"); return nil }
func (t *blockingLifecycleTerminal) enableMouse() error      { t.record("enableMouse"); return nil }
func (t *blockingLifecycleTerminal) disableMouse() error     { t.record("disableMouse"); return nil }
func (t *blockingLifecycleTerminal) hideCursor() error       { t.record("hideCursor"); return nil }
func (t *blockingLifecycleTerminal) showCursor() error       { t.record("showCursor"); return nil }
func (t *blockingLifecycleTerminal) leaveRaw() error {
	t.record("leaveRaw-start")
	select {
	case t.leaveRawStart <- struct{}{}:
	default:
	}
	if t.allowLeaveRaw != nil {
		<-t.allowLeaveRaw
	}
	t.record("leaveRaw-done")
	return nil
}

func TestRTUISessionCloseBlocksReopenUntilRestored(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	term1 := newBlockingLifecycleTerminal(10, 4, true)
	if err := rtuiOpenWithTerminal(term1); err != nil {
		t.Fatalf("open term1: %v", err)
	}
	closeDone := make(chan error, 1)
	go func() { closeDone <- rtuiCloseSession() }()
	select {
	case <-term1.leaveRawStart:
	case <-time.After(time.Second):
		t.Fatal("close did not reach terminal restoration")
	}

	term2 := newBlockingLifecycleTerminal(12, 5, false)
	openStarted := make(chan struct{})
	openDone := make(chan error, 1)
	go func() {
		close(openStarted)
		openDone <- rtuiOpenWithTerminal(term2)
	}()
	<-openStarted
	select {
	case err := <-openDone:
		t.Fatalf("second open completed before first terminal restoration finished: %v", err)
	case <-time.After(75 * time.Millisecond):
	}
	if ev := term2.snapshot(); len(ev) != 0 {
		t.Fatalf("second terminal was touched while first session was restoring: %v", ev)
	}

	close(term1.allowLeaveRaw)
	if err := <-closeDone; err != nil {
		t.Fatalf("close term1: %v", err)
	}
	select {
	case err := <-openDone:
		if err != nil {
			t.Fatalf("open term2: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("second open did not proceed after first close completed")
	}
	ev1 := term1.snapshot()
	if len(ev1) == 0 || ev1[len(ev1)-1] != "leaveRaw-done" {
		t.Fatalf("first terminal restoration did not finish before ownership transfer: %v", ev1)
	}
	if ev2 := term2.snapshot(); len(ev2) == 0 || ev2[0] != "enterRaw" {
		t.Fatalf("second terminal did not start after restoration: %v", ev2)
	}
	if err := rtuiCloseSession(); err != nil {
		t.Fatalf("close term2: %v", err)
	}
}
