package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRTUIGridAndDockLayouts(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	grid, _ := rtuiSessionCreateWidget("grid")
	rtuiSessionSetWidget(grid, map[string]any{"x": 1, "y": 1, "width": 20, "height": 4, "columns": 2, "spacing": 1})
	rtuiSessionAddWidget(0, grid)
	var kids []int
	for i := 0; i < 4; i++ {
		id, _ := rtuiSessionCreateWidget("label")
		rtuiSessionSetWidget(id, map[string]any{"text": string(rune('A' + i))})
		rtuiSessionAddWidget(grid, id)
		kids = append(kids, id)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		id         int
		x, y, w, h int
	}{
		{kids[0], 1, 1, 10, 2},
		{kids[1], 12, 1, 9, 2},
		{kids[2], 1, 4, 10, 1},
		{kids[3], 12, 4, 9, 1},
	}
	for _, c := range checks {
		got, _ := rtuiSessionGetWidget(c.id)
		if got["allocated_x"] != c.x || got["allocated_y"] != c.y || got["allocated_width"] != c.w || got["allocated_height"] != c.h {
			t.Fatalf("grid child %d allocation = (%v,%v,%v,%v), want (%d,%d,%d,%d)", c.id,
				got["allocated_x"], got["allocated_y"], got["allocated_width"], got["allocated_height"], c.x, c.y, c.w, c.h)
		}
	}

	dock, _ := rtuiSessionCreateWidget("dock")
	rtuiSessionSetWidget(dock, map[string]any{"x": 22, "y": 1, "width": 18, "height": 8, "spacing": 1})
	rtuiSessionAddWidget(0, dock)
	top, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(top, map[string]any{"text": "T", "height": 1, "dock": "top"})
	left, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(left, map[string]any{"text": "L", "width": 6, "dock": "left"})
	body, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(body, map[string]any{"text": "B", "dock": "fill"})
	rtuiSessionAddWidget(dock, top)
	rtuiSessionAddWidget(dock, left)
	rtuiSessionAddWidget(dock, body)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	tm, _ := rtuiSessionGetWidget(top)
	lm, _ := rtuiSessionGetWidget(left)
	bm, _ := rtuiSessionGetWidget(body)
	if tm["allocated_x"] != 22 || tm["allocated_y"] != 1 || tm["allocated_width"] != 18 || tm["allocated_height"] != 1 {
		t.Fatalf("dock top = %#v", tm)
	}
	if lm["allocated_x"] != 22 || lm["allocated_y"] != 3 || lm["allocated_width"] != 6 || lm["allocated_height"] != 6 {
		t.Fatalf("dock left = %#v", lm)
	}
	if bm["allocated_x"] != 29 || bm["allocated_y"] != 3 || bm["allocated_width"] != 11 || bm["allocated_height"] != 6 {
		t.Fatalf("dock body = %#v", bm)
	}
	out := strings.Join(fake.writes, "")
	for _, want := range []string{"A", "B", "C", "D", "T", "L"} {
		if !strings.Contains(out, want) {
			t.Fatalf("layout render missing %q: %q", want, out)
		}
	}
}

func TestRTUIFileFuzzyPaletteAndCharts(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"alpha.txt", "beta.txt"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fake := newFakeRTUITerminal(60, 20)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	fs, _ := rtuiSessionCreateWidget("file_selector")
	rtuiSessionSetWidget(fs, map[string]any{"x": 1, "y": 1, "width": 24, "height": 6, "path": dir})
	rtuiSessionAddWidget(0, fs)
	fm, _ := rtuiSessionGetWidget(fs)
	items, _ := fm["items"].([]any)
	if len(items) != 4 || items[0] != ".." || items[1] != "sub/" {
		t.Fatalf("file selector items = %#v", items)
	}
	if ok, err := rtuiSessionFocus(fs); err != nil || !ok {
		t.Fatalf("focus file selector: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	// Select sub/ (second row) and enter it.
	fake.feedInput("\x1b[B")
	ev, _ := rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "select" || ev["value"] != "sub/" {
		t.Fatalf("file selector down = %#v", ev)
	}
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "navigate" || ev["path"] != filepath.Join(dir, "sub") {
		t.Fatalf("file selector nav = %#v", ev)
	}
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "navigate" || ev["path"] != dir {
		t.Fatalf("file selector parent = %#v", ev)
	}
	// Move to alpha.txt (after "..", "sub/", file order alpha, beta => index 2).
	fake.feedInput("\x1b[B\x1b[B")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["value"] != "sub/" {
		t.Fatalf("file selector sub = %#v", ev)
	}
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["value"] != "alpha.txt" {
		t.Fatalf("file selector alpha = %#v", ev)
	}
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["value"] != filepath.Join(dir, "alpha.txt") {
		t.Fatalf("file selector activate = %#v", ev)
	}

	fuzzy, _ := rtuiSessionCreateWidget("fuzzy_selector")
	rtuiSessionSetWidget(fuzzy, map[string]any{"x": 26, "y": 1, "width": 20, "height": 6, "items": []any{"alpha", "beta", "alphabet", "gamma"}})
	rtuiSessionAddWidget(0, fuzzy)
	if ok, err := rtuiSessionFocus(fuzzy); err != nil || !ok {
		t.Fatalf("focus fuzzy: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("al")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "a" {
		t.Fatalf("fuzzy type a = %#v", ev)
	}
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "al" || ev["count"] != 2 {
		t.Fatalf("fuzzy type l = %#v", ev)
	}
	fake.feedInput("\x1b[B")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "select" || ev["value"] != "alphabet" {
		t.Fatalf("fuzzy down = %#v", ev)
	}
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["value"] != "alphabet" {
		t.Fatalf("fuzzy activate = %#v", ev)
	}

	palette, _ := rtuiSessionCreateWidget("command_palette")
	rtuiSessionSetWidget(palette, map[string]any{
		"x": 26, "y": 8, "width": 28, "height": 6,
		"items": []any{
			map[string]any{"label": "Open File", "command": "open"},
			map[string]any{"label": "Quit App", "command": "quit"},
		},
	})
	rtuiSessionAddWidget(0, palette)
	if ok, err := rtuiSessionFocus(palette); err != nil || !ok {
		t.Fatalf("focus palette: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("qu")
	ev, _ = rtuiSessionPoll(100)
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["count"] != 1 {
		t.Fatalf("palette filter = %#v", ev)
	}
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["command"] != "quit" || ev["label"] != "Quit App" {
		t.Fatalf("palette activate = %#v", ev)
	}

	chart, _ := rtuiSessionCreateWidget("chart")
	rtuiSessionSetWidget(chart, map[string]any{"x": 1, "y": 8, "width": 20, "height": 4, "values": []any{1, 2, 4}, "chart": "bar"})
	rtuiSessionAddWidget(0, chart)
	spark, _ := rtuiSessionCreateWidget("chart")
	rtuiSessionSetWidget(spark, map[string]any{"x": 1, "y": 14, "width": 12, "height": 1, "values": []any{0, 4, 8}, "chart": "sparkline"})
	rtuiSessionAddWidget(0, spark)
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := fake.writes[len(fake.writes)-1]
	if !strings.Contains(out, "█") || !strings.Contains(out, "▁") && !strings.Contains(out, "█") {
		t.Fatalf("chart render missing bars/sparkline: %q", out)
	}
}

func TestRTUIThemeFromTUIAndSuspendResume(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	tuiStyle := map[string]any{
		"bg": "0", "fg": "7", "hi_bg": "[#b1]", "hi_fg": "[#6]",
		"select_bg": "1", "select_fg": "7",
		"border": map[string]any{
			"tl": "*", "tr": "*", "bl": "*", "br": "*",
			"tm": "-", "bm": "-", "lm": "|", "rm": "|", "iv": "+", "ih": "+",
			"fg": "7", "bg": "0",
		},
	}
	themeMap, err := rtuiThemeMapFromTUI(tuiStyle, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionThemeSet(themeMap); err != nil {
		t.Fatal(err)
	}
	styles := themeMap["styles"].(map[string]any)
	base := styles["base"].(map[string]any)
	if base["fg"] != int(rtuiColorIndexed(7)) || base["bg"] != int(rtuiColorIndexed(0)) {
		t.Fatalf("tui base style = %#v", base)
	}
	focused := styles["focused"].(map[string]any)
	if focused["fg"] != int(rtuiColorIndexed(6)) || focused["bg"] != int(rtuiColorIndexed(1)) {
		t.Fatalf("tui focused style = %#v", focused)
	}
	selected := styles["selected"].(map[string]any)
	if selected["fg"] != int(rtuiColorIndexed(7)) || selected["bg"] != int(rtuiColorIndexed(1)) {
		t.Fatalf("tui selected style = %#v", selected)
	}
	if _, err := rtuiThemeMapFromTUI(map[string]any{"fg": "notacolor"}, nil); err == nil {
		t.Fatal("invalid TUI color should fail")
	}

	label, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(label, map[string]any{"text": "SuspendTest", "x": 1, "y": 1, "width": 12, "height": 1})
	rtuiSessionAddWidget(0, label)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	before := len(fake.writes)
	ok, err := rtuiSessionSuspend()
	if err != nil || !ok {
		t.Fatalf("suspend = %v, %v", ok, err)
	}
	if fake.raw || fake.alt || fake.cursorHidden || fake.mouse {
		t.Fatalf("terminal not restored during suspend: raw=%v alt=%v hidden=%v mouse=%v", fake.raw, fake.alt, fake.cursorHidden, fake.mouse)
	}
	if err := rtuiSessionRender(); err == nil || !strings.Contains(err.Error(), "suspended") {
		t.Fatalf("render while suspended = %v", err)
	}
	ok, err = rtuiSessionResume()
	if err != nil || !ok {
		t.Fatalf("resume = %v, %v", ok, err)
	}
	if !fake.raw || !fake.alt || !fake.cursorHidden || !fake.mouse {
		t.Fatalf("terminal not re-entered on resume: raw=%v alt=%v hidden=%v mouse=%v", fake.raw, fake.alt, fake.cursorHidden, fake.mouse)
	}
	if len(fake.writes) <= before {
		t.Fatal("resume did not redraw")
	}
	// Suspend and close: terminal stays restored and session closes cleanly.
	if ok, err := rtuiSessionSuspend(); err != nil || !ok {
		t.Fatalf("second suspend = %v, %v", ok, err)
	}
	if err := rtuiCloseSession(); err != nil {
		t.Fatal(err)
	}
	if fake.raw || fake.alt || fake.cursorHidden || rtuiSessionActive() {
		t.Fatal("close while suspended left state behind")
	}
}
