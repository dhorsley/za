package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRTUIInputParser(t *testing.T) {
	cases := []struct {
		name  string
		input string
		kind  string
		key   string
		ch    string
		row   int
		col   int
		act   string
	}{
		{"char", "a", "key", "char", "a", 0, 0, ""},
		{"enter", "\r", "key", "enter", "", 0, 0, ""},
		{"tab", "\t", "key", "tab", "", 0, 0, ""},
		{"shift-tab", "\x1b[Z", "key", "shift_tab", "", 0, 0, ""},
		{"up", "\x1b[A", "key", "up", "", 0, 0, ""},
		{"shift-up", "\x1b[1;2A", "key", "up", "", 0, 0, ""},
		{"home", "\x1b[H", "key", "home", "", 0, 0, ""},
		{"pgdn", "\x1b[6~", "key", "page_down", "", 0, 0, ""},
		{"mouse-press", "\x1b[<0;12;5M", "mouse", "", "", 5, 12, "press"},
		{"mouse-release", "\x1b[<0;12;5m", "mouse", "", "", 5, 12, "release"},
		{"mouse-wheel", "\x1b[<64;3;4M", "mouse", "", "", 4, 3, "wheel_up"},
	}
	for _, tc := range cases {
		ev, consumed, needMore := rtuiParseOneInput([]byte(tc.input), false)
		if needMore || consumed != len(tc.input) {
			t.Fatalf("%s: consumed=%d needMore=%v", tc.name, consumed, needMore)
		}
		if ev == nil {
			t.Fatalf("%s: nil event", tc.name)
		}
		if tc.kind == "key" {
			if ev["type"] != "key" || ev["key"] != tc.key {
				t.Fatalf("%s: event = %#v", tc.name, ev)
			}
			if tc.ch != "" && ev["ch"] != tc.ch {
				t.Fatalf("%s: ch = %#v", tc.name, ev["ch"])
			}
		} else {
			if ev["type"] != "mouse" || ev["action"] != tc.act || ev["row"] != tc.row || ev["col"] != tc.col {
				t.Fatalf("%s: event = %#v", tc.name, ev)
			}
		}
	}
	// Alt/Meta combined with digits and punctuation arrives as ESC + byte.
	for _, seq := range []string{"\x1b1", "\x1b2", "\x1b\x3f"} {
		ev, consumed, needMore := rtuiParseOneInput([]byte(seq), false)
		if needMore || consumed != len(seq) || ev == nil || ev["type"] != "key" || ev["key"] != "char" || ev["ch"] != seq[1:] || ev["alt"] != true {
			t.Fatalf("alt sequence %q: ev=%#v consumed=%d needMore=%v", seq, ev, consumed, needMore)
		}
	}
	// Fragmented escape waits, then flushes to escape on grace expiry.
	if ev, consumed, needMore := rtuiParseOneInput([]byte{0x1b}, false); ev != nil || consumed != 0 || !needMore {
		t.Fatalf("partial ESC = %#v %d %v", ev, consumed, needMore)
	}
	if ev, consumed, needMore := rtuiParseOneInput([]byte{0x1b}, true); ev == nil || ev["key"] != "escape" || consumed != 1 || needMore {
		t.Fatalf("flushed ESC = %#v %d %v", ev, consumed, needMore)
	}
	// Bracketed paste.
	paste := "\x1b[200~hello\x1b[201~"
	ev, consumed, needMore := rtuiParseOneInput([]byte(paste), false)
	if ev == nil || ev["type"] != "paste" || ev["text"] != "hello" || consumed != len(paste) || needMore {
		t.Fatalf("paste = %#v %d %v", ev, consumed, needMore)
	}
}

func TestRTUIInteractiveWidgetsFocusAndInput(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	button, _ := rtuiSessionCreateWidget("button")
	rtuiSessionSetWidget(button, map[string]any{"x": 2, "y": 2, "width": 8, "height": 1, "text": "OK"})
	rtuiSessionAddWidget(0, button)
	checkbox, _ := rtuiSessionCreateWidget("checkbox")
	rtuiSessionSetWidget(checkbox, map[string]any{"x": 2, "y": 3, "width": 14, "height": 1, "text": "Accept"})
	rtuiSessionAddWidget(0, checkbox)
	radio, _ := rtuiSessionCreateWidget("radio")
	rtuiSessionSetWidget(radio, map[string]any{"x": 2, "y": 4, "width": 12, "height": 3, "items": []any{"A", "B", "C"}})
	rtuiSessionAddWidget(0, radio)
	selectList, _ := rtuiSessionCreateWidget("select")
	rtuiSessionSetWidget(selectList, map[string]any{"x": 15, "y": 2, "width": 12, "height": 3, "items": []any{"one", "two", "three"}})
	rtuiSessionAddWidget(0, selectList)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if id, err := rtuiSessionFocused(); err != nil || id != button {
		t.Fatalf("initial focus = %d, %v; want %d", id, err, button)
	}

	fake.feedInput("\t")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "focus" || ev["widget"] != checkbox || ev["old_widget"] != button {
		t.Fatalf("tab event = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[Z")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "focus" || ev["widget"] != button {
		t.Fatalf("shift-tab event = %#v, %v", ev, err)
	}
	fake.feedInput(" ")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "activate" || ev["widget"] != button {
		t.Fatalf("button space event = %#v, %v", ev, err)
	}

	fake.feedInput("\t")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "focus" || ev["widget"] != checkbox {
		t.Fatalf("focus checkbox = %#v", ev)
	}
	fake.feedInput(" ")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["widget"] != checkbox || ev["checked"] != true {
		t.Fatalf("checkbox change = %#v, %v", ev, err)
	}
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.writes[len(fake.writes)-1], "[x]") {
		t.Fatalf("checkbox render missing checked glyph: %q", fake.writes[len(fake.writes)-1])
	}

	// Explicit focus reports ineligible widgets without error.
	if ok, err := rtuiSessionFocus(radio); err != nil || !ok {
		t.Fatalf("focus radio = %v, %v", ok, err)
	}
	ev, _ = rtuiSessionPoll(0)
	if ev == nil || ev["type"] != "focus" || ev["widget"] != radio {
		t.Fatalf("focus event = %#v", ev)
	}
	fake.feedInput("\x1b[B")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["widget"] != radio || ev["index"] != 1 || ev["value"] != "B" {
		t.Fatalf("radio down = %#v, %v", ev, err)
	}
	fake.feedInput("\r")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "activate" || ev["widget"] != radio || ev["index"] != 1 {
		t.Fatalf("radio enter = %#v, %v", ev, err)
	}

	// Mouse click selects the second row of the select list and focuses it.
	// selectList rect is x=15,y=2 => 0-based x=14,y=1; second item is row index 1 -> 1-based row 3.
	if ok, err := rtuiSessionFocus(selectList); err != nil || !ok {
		t.Fatalf("focus select = %v, %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0) // drain focus event
	fake.feedInput("\x1b[<0;15;3M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["widget"] != selectList || ev["index"] != 1 || ev["value"] != "two" {
		t.Fatalf("select mouse = %#v, %v", ev, err)
	}
	// The mouse focus event for select was already focused, so no extra queued event.
	fake.feedInput("\x1b[6~")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["widget"] != selectList || ev["index"] != 2 || ev["value"] != "three" {
		t.Fatalf("select page_down = %#v, %v", ev, err)
	}

	// Tab skips disabled widgets.
	if err := rtuiSessionSetWidget(checkbox, map[string]any{"enabled": false}); err != nil {
		t.Fatal(err)
	}
	if ok, err := rtuiSessionFocus(button); err != nil || !ok {
		t.Fatalf("focus button = %v, %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\t")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "focus" || ev["widget"] != radio {
		t.Fatalf("tab skip disabled = %#v, %v", ev, err)
	}
	if ok, err := rtuiSessionFocus(checkbox); err != nil || ok {
		t.Fatalf("focus disabled checkbox = %v, %v", ok, err)
	}
}

func TestRTUIPollEventsTimeoutPostAndCancel(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(20, 5)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}

	if ev, err := rtuiSessionPoll(0); err != nil || ev != nil {
		t.Fatalf("empty poll = %#v, %v", ev, err)
	}
	if err := rtuiSessionPostEvent(map[string]any{"type": "custom", "value": 7}, 0); err != nil {
		t.Fatal(err)
	}
	ev, err := rtuiSessionPoll(0)
	if err != nil || ev == nil || ev["type"] != "custom" || ev["value"] != 7 {
		t.Fatalf("posted event = %#v, %v", ev, err)
	}
	if err := rtuiSessionPostEvent(map[string]any{"value": 1}, 0); err == nil {
		t.Fatal("event without type should fail")
	}

	// Fragmented input flush after escape grace.
	fake.feedInput("\x1b")
	ev, err = rtuiSessionPoll(120)
	if err != nil || ev == nil || ev["type"] != "key" || ev["key"] != "escape" {
		t.Fatalf("flush escape = %#v, %v", ev, err)
	}

	// Close while a poll is blocked must release it.
	pollDone := make(chan map[string]any, 1)
	go func() {
		ev, _ := rtuiSessionPoll(5000)
		pollDone <- ev
	}()
	time.Sleep(25 * time.Millisecond)
	if err := rtuiCloseSession(); err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-pollDone:
		if ev != nil {
			t.Fatalf("poll after close returned %#v", ev)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("poll did not unblock on close")
	}

	// Reopen for cancellation test.
	fake = newFakeRTUITerminal(20, 5)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	state := newTaskCancelState(context.Background())
	cancelDone := make(chan struct {
		ev  map[string]any
		err error
	}, 1)
	go func() {
		gid := getGoroutineID()
		taskGoroutineStates.Store(gid, state)
		defer taskGoroutineStates.Delete(gid)
		ev, err := rtuiSessionPoll(5000)
		cancelDone <- struct {
			ev  map[string]any
			err error
		}{ev, err}
	}()
	time.Sleep(25 * time.Millisecond)
	state.Request()
	select {
	case res := <-cancelDone:
		if res.ev != nil || res.err != nil {
			t.Fatalf("poll cancellation result = %#v, %v", res.ev, res.err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("poll did not unblock on task cancel")
	}
	state.Close()
	if err := rtuiCloseSession(); err != nil {
		t.Fatal(err)
	}
}

func TestRTUIQueuedUpdatesCoalesceDestroyAndBackpressure(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	label, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(label, map[string]any{"x": 1, "y": 1, "width": 20, "height": 1, "text": "init"})
	rtuiSessionAddWidget(0, label)
	victim, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(victim, map[string]any{"x": 1, "y": 2, "width": 20, "height": 1, "text": "victim"})
	rtuiSessionAddWidget(0, victim)

	if err := rtuiSessionSubmit(label, map[string]any{"text": "queued"}, 0); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSubmit(victim, map[string]any{"text": "gone"}, 0); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSubmit(label, map[string]any{"fg": int(rtuiColorIndexed(2))}, 0); err != nil {
		t.Fatal(err)
	}
	// Updates for the same widget coalesce into one queued entry.
	s := rtuiActiveSession()
	s.queueMu.Lock()
	if len(s.updates) != 2 {
		s.queueMu.Unlock()
		t.Fatalf("coalesced updates = %d, want 2", len(s.updates))
	}
	s.queueMu.Unlock()
	if err := rtuiSessionRemoveWidget(victim); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	got, err := rtuiSessionGetWidget(label)
	if err != nil || got["text"] != "queued" || got["fg"] != int(rtuiColorIndexed(2)) {
		t.Fatalf("queued label = %#v, %v", got, err)
	}
	if _, err := rtuiSessionGetWidget(victim); err == nil {
		t.Fatal("destroyed widget reappeared")
	}
	if !strings.Contains(strings.Join(fake.writes, ""), "queued") {
		t.Fatalf("render missing queued text: %q", strings.Join(fake.writes, ""))
	}

	// Invalid submissions fail without enqueueing.
	if err := rtuiSessionSubmit(label, map[string]any{"bogus": 1}, 0); err == nil {
		t.Fatal("invalid queued option should fail")
	}
	if err := rtuiSessionSubmit(9999, map[string]any{"text": "x"}, 0); err == nil {
		t.Fatal("unknown handle submission should fail")
	}

	// Fill the bounded event queue, then verify backpressure blocks until poll drains.
	for i := 0; i < rtuiMaxQueuedEvents; i++ {
		if err := rtuiSessionPostEvent(map[string]any{"type": "burst", "n": i}, 0); err != nil {
			t.Fatalf("post burst %d: %v", i, err)
		}
	}
	if err := rtuiSessionPostEvent(map[string]any{"type": "overflow"}, 0); err == nil {
		t.Fatal("full event queue should reject nonblocking post")
	}
	postResult := make(chan error, 1)
	go func() {
		postResult <- rtuiSessionPostEvent(map[string]any{"type": "overflow_waited"}, 2000)
	}()
	time.Sleep(20 * time.Millisecond)
	select {
	case err := <-postResult:
		t.Fatalf("post did not block while queue full: %v", err)
	default:
	}
	if ev, err := rtuiSessionPoll(0); err != nil || ev == nil || ev["type"] != "burst" {
		t.Fatalf("drain burst = %#v, %v", ev, err)
	}
	select {
	case err := <-postResult:
		if err != nil {
			t.Fatalf("blocked post after drain: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("blocked post did not wake after drain")
	}
	// Drain remaining burst events plus the waited event.
	for i := 0; i < rtuiMaxQueuedEvents; i++ {
		if _, err := rtuiSessionPoll(0); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRTUIQueuedUpdatesConcurrentAndShutdown(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}

	label, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(label, map[string]any{"x": 1, "y": 1, "width": 20, "height": 1, "text": "start"})
	rtuiSessionAddWidget(0, label)

	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				if err := rtuiSessionSubmit(label, map[string]any{"value": base + i}, 0); err != nil {
					// Queue coalesces per handle, but transient full queue is acceptable.
					continue
				}
			}
		}(w * 1000)
	}
	wg.Wait()
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if _, err := rtuiSessionGetWidget(label); err != nil {
		t.Fatal(err)
	}

	// Fill update queue with distinct widgets, then block a producer and close.
	handles := make([]int, rtuiMaxQueuedUpdates+1)
	for i := range handles {
		h, err := rtuiSessionCreateWidget("label")
		if err != nil {
			t.Fatal(err)
		}
		if err := rtuiSessionAddWidget(0, h); err != nil {
			t.Fatal(err)
		}
		handles[i] = h
	}
	for i := 0; i < rtuiMaxQueuedUpdates; i++ {
		if err := rtuiSessionSubmit(handles[i], map[string]any{"text": "u"}, 0); err != nil {
			t.Fatalf("fill update %d: %v", i, err)
		}
	}
	blockedDone := make(chan error, 1)
	go func() {
		blockedDone <- rtuiSessionSubmit(handles[rtuiMaxQueuedUpdates], map[string]any{"text": "blocked"}, -1)
	}()
	time.Sleep(20 * time.Millisecond)
	select {
	case err := <-blockedDone:
		t.Fatalf("update producer did not block: %v", err)
	default:
	}
	if err := rtuiCloseSession(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-blockedDone:
		if err == nil {
			t.Fatal("blocked producer should fail after close")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("blocked producer did not unblock on close")
	}
}

func TestRTUIPublicAPIAndAsyncRacePTY(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("PTY integration test is Linux-only")
	}
	if _, err := os.Stat("go.mod"); err != nil {
		t.Skip("PTY end-to-end test requires repository root")
	}
	scriptBin, err := exec.LookPath("script")
	if err != nil {
		t.Skip("script(1) not available")
	}
	workDir := t.TempDir()
	exe := filepath.Join(workDir, "za-rtui-stage34-race")
	if out, err := exec.Command("go", "build", "-race", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build race binary: %v\n%s", err, out)
	}
	zaScript := filepath.Join(workDir, "stage34.za")
	scriptText := "rt::open()\n" +
		"btn = rt::create(\"button\")\n" +
		"rt::set(btn, map(.x 1, .y 1, .width 8, .height 1, .text \"Go\"))\n" +
		"rt::add(0, btn)\n" +
		"cb = rt::create(\"checkbox\")\n" +
		"rt::set(cb, map(.x 1, .y 2, .width 14, .height 1, .text \"Ready\"))\n" +
		"rt::add(0, cb)\n" +
		"p = rt::create(\"progress\")\n" +
		"rt::set(p, map(.x 1, .y 3, .width 20, .height 1, .min 0, .max 1000, .value 0))\n" +
		"rt::add(0, p)\n" +
		"inp = rt::create(\"input\")\n" +
		"rt::set(inp, map(.x 1, .y 4, .width 20, .height 1, .text \"ab\"))\n" +
		"rt::add(0, inp)\n" +
		"tbl = rt::create(\"table\")\n" +
		"rt::set(tbl, map(.x 1, .y 5, .width 28, .height 3, .headers [\"H1\", \"H2\"], .rows [[\"a\", \"b\"], [\"c\", \"d\"]]))\n" +
		"rt::add(0, tbl)\n" +
		"rt::append(tbl, [\"e\", \"f\"])\n" +
		"logv = rt::create(\"log_view\")\n" +
		"rt::set(logv, map(.x 1, .y 8, .width 28, .height 2, .items [\"l1\", \"l2\"]))\n" +
		"rt::add(0, logv)\n" +
		"rt::append(logv, \"l3\")\n" +
		"rt::render()\n" +
		"sok = rt::suspend()\n" +
		"rok = rt::resume()\n" +
		"foc = rt::focus(cb)\n" +
		"fev = rt::poll(0)\n" +
		"rt::post(map(.type \"app\", .value 7))\n" +
		"aev = rt::poll(0)\n" +
		"rt::submit(cb, map(.checked true))\n" +
		"rt::render()\n" +
		"got = rt::get(cb)\n" +
		"def producer(n)\n" +
		"    for i = 1 to n\n" +
		"        rt::submit(p, map(.value i))\n" +
		"    endfor\n" +
		"    return n\n" +
		"end\n" +
		"h = map()\n" +
		"async h producer(200) \"a\"\n" +
		"async h producer(200) \"b\"\n" +
		"async_wait_startup(ref h)\n" +
		"count = 0\n" +
		"for i = 1 to 100\n" +
		"    rt::poll(1)\n" +
		"    rt::render()\n" +
		"    count = count + 1\n" +
		"endfor\n" +
		"r = await(ref h, true)\n" +
		"rt::close()\n" +
		"println \"STAGE34-OK sus=\", sok, rok, \" foc=\", foc, \" fev=\", fev[\"type\"], \" app=\", aev[\"value\"], \" checked=\", got[\"checked\"], \" count=\", count, \" a=\", r[\"a\"], \" b=\", r[\"b\"]\n"
	if err := os.WriteFile(zaScript, []byte(scriptText), 0o644); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(workDir, "stage34.log")
	cmd := exec.Command(scriptBin, "-qec", "stty rows 12 cols 50; \""+exe+"\" \""+zaScript+"\"", logPath)
	cmd.Dir = workDir
	out, err := cmd.CombinedOutput()
	logData, _ := os.ReadFile(logPath)
	combined := string(out) + string(logData)
	if err != nil {
		t.Fatalf("stage3/4 PTY run failed: %v\n%s", err, combined)
	}
	if strings.Contains(combined, "DATA RACE") {
		t.Fatalf("race detector reported data race:\n%s", combined)
	}
	want := "STAGE34-OK sus=truetrue foc=true fev=focus app=7 checked=true count=100 a=200 b=200"
	if !strings.Contains(combined, want) {
		t.Fatalf("stage3/4 output missing %q\n%s", want, combined)
	}
}

func TestRTUIPollResizeAndBlockedSubmitCancellation(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(10, 4)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	fake.width, fake.height = 16, 6
	ev, err := rtuiSessionPoll(0)
	if err != nil || ev == nil || ev["type"] != "resize" || ev["width"] != 16 || ev["height"] != 6 {
		t.Fatalf("resize event = %#v, %v", ev, err)
	}
	w, h, err := rtuiSessionSize()
	if err != nil || w != 16 || h != 6 {
		t.Fatalf("size after resize = %d,%d,%v", w, h, err)
	}

	// Fill the update queue with distinct widgets, then cancel a blocked submit.
	handles := make([]int, rtuiMaxQueuedUpdates+1)
	for i := range handles {
		id, err := rtuiSessionCreateWidget("label")
		if err != nil {
			t.Fatal(err)
		}
		if err := rtuiSessionAddWidget(0, id); err != nil {
			t.Fatal(err)
		}
		handles[i] = id
	}
	for i := 0; i < rtuiMaxQueuedUpdates; i++ {
		if err := rtuiSessionSubmit(handles[i], map[string]any{"text": "x"}, 0); err != nil {
			t.Fatalf("fill %d: %v", i, err)
		}
	}
	if err := rtuiSessionSubmit(handles[rtuiMaxQueuedUpdates], map[string]any{"text": "blocked"}, 0); err == nil {
		t.Fatal("expected full update queue rejection")
	}
	state := newTaskCancelState(context.Background())
	done := make(chan error, 1)
	go func() {
		gid := getGoroutineID()
		taskGoroutineStates.Store(gid, state)
		defer taskGoroutineStates.Delete(gid)
		done <- rtuiSessionSubmit(handles[rtuiMaxQueuedUpdates], map[string]any{"text": "blocked"}, -1)
	}()
	time.Sleep(20 * time.Millisecond)
	select {
	case err := <-done:
		t.Fatalf("submit did not block on full queue: %v", err)
	default:
	}
	state.Request()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "cancel") {
			t.Fatalf("cancelled submit error = %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("blocked submit did not unblock on cancellation")
	}
	state.Close()
	if err := rtuiCloseSession(); err != nil {
		t.Fatal(err)
	}
}

func TestRTUIAsyncWidgetUpdatesMatchSyncSemantics(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	dirA := t.TempDir()
	dirB := t.TempDir()
	if err := os.WriteFile(filepath.Join(dirA, "alpha.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirB, "beta.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	fs, _ := rtuiSessionCreateWidget("file_selector")
	if err := rtuiSessionSetWidget(fs, map[string]any{"x": 1, "y": 1, "width": 24, "height": 6, "path": dirA}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, fs); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSetWidget(fs, map[string]any{"selected": 1}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSubmit(fs, map[string]any{"path": dirB}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := rtuiSessionPoll(0); err != nil {
		t.Fatal(err)
	}
	got, err := rtuiSessionGetWidget(fs)
	if err != nil {
		t.Fatal(err)
	}
	if got["path"] != dirB {
		t.Fatalf("async path = %v, want %s", got["path"], dirB)
	}
	if got["selected"] != 0 {
		t.Fatalf("async path change selected = %v, want 0", got["selected"])
	}
	items, _ := got["items"].([]any)
	foundBeta := false
	for _, item := range items {
		if item == "beta.txt" {
			foundBeta = true
		}
		if item == "alpha.txt" {
			t.Fatalf("async file selector still lists old directory item: %#v", items)
		}
	}
	if !foundBeta {
		t.Fatalf("async file selector items = %#v, missing beta.txt", items)
	}

	// Modal focus release must behave identically through rt::submit().
	outside, _ := rtuiSessionCreateWidget("button")
	rtuiSessionSetWidget(outside, map[string]any{"x": 1, "y": 8, "width": 8, "height": 1, "text": "Out"})
	rtuiSessionAddWidget(0, outside)
	if _, err := rtuiSessionFocus(outside); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	modal, _ := rtuiSessionCreateWidget("modal")
	rtuiSessionSetWidget(modal, map[string]any{"x": 6, "y": 8, "width": 24, "height": 3, "title": "Dialog"})
	rtuiSessionAddWidget(0, modal)
	inside, _ := rtuiSessionCreateWidget("button")
	rtuiSessionSetWidget(inside, map[string]any{"text": "In"})
	rtuiSessionAddWidget(modal, inside)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if id, _ := rtuiSessionFocused(); id != inside {
		t.Fatalf("modal focus = %d, want %d", id, inside)
	}
	if err := rtuiSessionSubmit(modal, map[string]any{"hidden": true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := rtuiSessionPoll(0); err != nil {
		t.Fatal(err)
	}
	if id, _ := rtuiSessionFocused(); id != outside {
		t.Fatalf("focus after async modal hide = %d, want %d", id, outside)
	}
}

func TestRTUIAsyncUpdateFailureEmitsEvent(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	table, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 30, "height": 4,
		"rows": []any{[]any{"a"}, []any{"b"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, table); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSubmit(table, map[string]any{"selected": 1}, 0); err != nil {
		t.Fatal(err)
	}
	// Shrink the table before the queued update is drained so the accepted
	// selection becomes invalid at application time (one row remains).
	if err := rtuiSessionSetWidget(table, map[string]any{"rows": []any{[]any{"a"}}}); err != nil {
		t.Fatal(err)
	}
	ev, err := rtuiSessionPoll(0)
	if err != nil {
		t.Fatal(err)
	}
	if ev == nil || ev["type"] != "update_error" || ev["widget"] != table {
		t.Fatalf("expected update_error event for table %d, got %#v", table, ev)
	}
	if msg, _ := ev["error"].(string); !strings.Contains(msg, "selected") {
		t.Fatalf("update_error message = %q, want selected range error", msg)
	}

	// Stale updates for destroyed widgets remain silent.
	label, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(label, map[string]any{"x": 1, "y": 6, "width": 20, "height": 1, "text": "x"})
	rtuiSessionAddWidget(0, label)
	if err := rtuiSessionSubmit(label, map[string]any{"text": "gone"}, 0); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRemoveWidget(label); err != nil {
		t.Fatal(err)
	}
	ev, err = rtuiSessionPoll(0)
	if err != nil {
		t.Fatal(err)
	}
	if ev != nil {
		t.Fatalf("stale update for destroyed widget emitted event: %#v", ev)
	}
}

func TestRTUIPollRejectsConcurrentConsumer(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(20, 6)
	fake.inputStarted = make(chan struct{}, 1)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	type pollResult struct {
		ev  map[string]any
		err error
	}
	firstDone := make(chan pollResult, 1)
	go func() {
		ev, err := rtuiSessionPoll(-1)
		firstDone <- pollResult{ev: ev, err: err}
	}()
	select {
	case <-fake.inputStarted:
	case <-time.After(time.Second):
		t.Fatal("blocking poll did not enter input wait")
	}
	for _, timeout := range []int{0, 100} {
		start := time.Now()
		_, err := rtuiSessionPoll(timeout)
		if !errors.Is(err, errRTUIPollInProgress) {
			t.Fatalf("concurrent poll(%d) error = %v, want poll-in-progress", timeout, err)
		}
		if time.Since(start) > 100*time.Millisecond {
			t.Fatalf("concurrent poll(%d) blocked waiting for poll gate", timeout)
		}
	}
	select {
	case r := <-firstDone:
		t.Fatalf("first poll returned before input: %#v %v", r.ev, r.err)
	default:
	}
	fake.feedInput("a")
	select {
	case r := <-firstDone:
		if r.err != nil || r.ev == nil || r.ev["type"] != "key" || r.ev["key"] != "char" || r.ev["ch"] != "a" {
			t.Fatalf("first poll result = %#v, %v", r.ev, r.err)
		}
	case <-time.After(time.Second):
		t.Fatal("first poll did not return after input")
	}
	ev, err := rtuiSessionPoll(0)
	if err != nil || ev != nil {
		t.Fatalf("poll after first consumer released = %#v, %v; want nil, nil", ev, err)
	}
}

func TestRTUIFilterableMenu(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	menu, err := rtuiSessionCreateWidget("menu")
	if err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSetWidget(menu, map[string]any{
		"x": 2, "y": 2, "width": 24, "height": 6,
		"items":      []any{"alpha", "beta", "alphabet", "gamma"},
		"filterable": true, "filter_mode": "prefix",
		"filter_placeholder": "Type to filter...",
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, menu); err != nil {
		t.Fatal(err)
	}
	if ok, err := rtuiSessionFocus(menu); err != nil || !ok {
		t.Fatalf("focus menu = %v, %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)

	// Prefix filtering narrows incrementally and Enter returns filtered item.
	fake.feedInput("a")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["widget"] != menu || ev["query"] != "a" || ev["count"] != 2 {
		t.Fatalf("filter a = %#v, %v", ev, err)
	}
	fake.feedInput("l")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["query"] != "al" || ev["count"] != 2 {
		t.Fatalf("filter al = %#v, %v", ev, err)
	}
	// Down moves across filtered items: alpha -> alphabet (original index 2).
	fake.feedInput("\x1b[B")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 2 || ev["value"] != "alphabet" {
		t.Fatalf("filtered down = %#v, %v", ev, err)
	}
	fake.feedInput("\r")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "activate" || ev["index"] != 2 || ev["value"] != "alphabet" || ev["query"] != "al" {
		t.Fatalf("filtered activate = %#v, %v", ev, err)
	}
	// Backspace widens the filter again.
	fake.feedInput("\x7f")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["query"] != "a" || ev["count"] != 2 {
		t.Fatalf("filter backspace = %#v, %v", ev, err)
	}
	// Ctrl-U clears the filter.
	fake.feedInput("\x15")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["query"] != "" || ev["count"] != 4 {
		t.Fatalf("filter clear = %#v, %v", ev, err)
	}
	// Escape clears non-empty filter before the widget lets escape bubble.
	fake.feedInput("b")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "change" || ev["query"] != "b" {
		t.Fatalf("filter b = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b")
	ev, err = rtuiSessionPoll(150)
	if err != nil || ev == nil || ev["type"] != "change" || ev["query"] != "" {
		t.Fatalf("filter escape clear = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b")
	ev, err = rtuiSessionPoll(150)
	if err != nil || ev == nil || ev["type"] != "key" || ev["key"] != "escape" {
		t.Fatalf("filter second escape = %#v, %v", ev, err)
	}
	// Mode changes and option introspection.
	if err := rtuiSessionSetWidget(menu, map[string]any{"filter_mode": "fuzzy", "filter_text": "gm"}); err != nil {
		t.Fatal(err)
	}
	state, err := rtuiSessionGetWidget(menu)
	if err != nil {
		t.Fatal(err)
	}
	if state["filterable"] != true || state["filter_text"] != "gm" || state["filter_mode"] != "fuzzy" || state["filtered_count"] != 1 || state["selected"] != 3 {
		t.Fatalf("filter state = %#v", state)
	}
	fake.feedInput("\r")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "activate" || ev["value"] != "gamma" {
		t.Fatalf("fuzzy activate = %#v, %v", ev, err)
	}
	if err := rtuiSessionSetWidget(menu, map[string]any{"filter_mode": "contains", "filter_text": "mm"}); err != nil {
		t.Fatal(err)
	}
	state, _ = rtuiSessionGetWidget(menu)
	if state["filtered_count"] != 1 || state["selected"] != 3 {
		t.Fatalf("contains filter state = %#v", state)
	}
	if err := rtuiSessionSetWidget(menu, map[string]any{"filter_mode": "bogus"}); err == nil {
		t.Fatal("invalid filter_mode accepted")
	}
}
