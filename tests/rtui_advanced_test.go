package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestRTUIInputTextAreaAndStatusBar(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	in, _ := rtuiSessionCreateWidget("input")
	if err := rtuiSessionSetWidget(in, map[string]any{"x": 1, "y": 1, "width": 14, "height": 1, "text": "ab"}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, in)
	status, _ := rtuiSessionCreateWidget("status_bar")
	rtuiSessionSetWidget(status, map[string]any{"x": 1, "y": 9, "width": 30, "height": 1, "text": "Ready", "detail": "3"})
	rtuiSessionAddWidget(0, status)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if id, _ := rtuiSessionFocused(); id != in {
		t.Fatalf("initial input focus = %d, want %d", id, in)
	}
	out := strings.Join(fake.writes, "")
	if !strings.Contains(out, "Ready") || !strings.Contains(out, "3") {
		t.Fatalf("status bar output missing text/detail: %q", out)
	}

	fake.feedInput("c")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["value"] != "abc" || ev["cursor"] != 3 {
		t.Fatalf("input char = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[D")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "cursor" || ev["cursor"] != 2 {
		t.Fatalf("input left = %#v", ev)
	}
	fake.feedInput("\x1b[1;2D")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "cursor" || ev["cursor"] != 1 || ev["selection_start"] != 2 {
		t.Fatalf("input shift-left = %#v", ev)
	}
	fake.feedInput("\x7f")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "ac" || ev["cursor"] != 1 {
		t.Fatalf("input backspace selection = %#v", ev)
	}
	fake.feedInput("\x1b[F")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "cursor" || ev["cursor"] != 2 {
		t.Fatalf("input end = %#v", ev)
	}
	fake.feedInput("\x1b[200~XY\nZ\x1b[201~")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "acXY Z" || ev["cursor"] != 6 {
		t.Fatalf("input paste = %#v", ev)
	}
	fake.feedInput("\x01")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "cursor" || ev["selection_start"] != 0 || ev["cursor"] != 6 {
		t.Fatalf("input select all = %#v", ev)
	}
	fake.feedInput("\x7f")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "" || ev["cursor"] != 0 {
		t.Fatalf("input clear = %#v", ev)
	}
	fake.feedInput("o")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "o" {
		t.Fatalf("input typing o = %#v", ev)
	}
	fake.feedInput("k")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "ok" {
		t.Fatalf("input typing k = %#v", ev)
	}
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "submit" || ev["value"] != "ok" {
		t.Fatalf("input submit = %#v", ev)
	}
	if err := rtuiSessionAppend(in, "!"); err != nil {
		t.Fatal(err)
	}
	got, _ := rtuiSessionGetWidget(in)
	if got["text"] != "ok!" || got["cursor"] != 3 {
		t.Fatalf("input after append = %#v", got)
	}

	ta, _ := rtuiSessionCreateWidget("text_area")
	if err := rtuiSessionSetWidget(ta, map[string]any{"x": 1, "y": 3, "width": 16, "height": 4, "text": "ab\ncd"}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, ta)
	if ok, err := rtuiSessionFocus(ta); err != nil || !ok {
		t.Fatalf("focus text_area = %v, %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0) // drain focus event
	fake.feedInput("e")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "ab\ncde" {
		t.Fatalf("text_area char = %#v", ev)
	}
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "ab\ncde\n" {
		t.Fatalf("text_area enter = %#v", ev)
	}
	fake.feedInput("f")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "ab\ncde\nf" {
		t.Fatalf("text_area f = %#v", ev)
	}
	fake.feedInput("\x1b[A")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "cursor" || ev["row"] != 1 || ev["col"] != 1 {
		t.Fatalf("text_area up = %#v", ev)
	}
	fake.feedInput("\x1b[H")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "cursor" || ev["row"] != 1 || ev["col"] != 0 {
		t.Fatalf("text_area home = %#v", ev)
	}
	fake.feedInput("\x7f")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "abcde\nf" {
		t.Fatalf("text_area backspace newline = %#v", ev)
	}
	fake.feedInput("\x1b[200~P\nQ\x1b[201~")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || !strings.Contains(ev["value"].(string), "P\nQ") {
		t.Fatalf("text_area paste = %#v", ev)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
}

func TestRTUIAdvancedWidgets(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(60, 24)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	// Table.
	table, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 24, "height": 5,
		"headers": []any{"Name", "Val"},
		"rows":    []any{[]any{"a", "1"}, []any{"b", "2"}, []any{"c", "3"}},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	if !strings.Contains(out, "Name") || !strings.Contains(out, "│") || !strings.Contains(out, "a") {
		t.Fatalf("table render missing columns: %q", out)
	}
	if ok, err := rtuiSessionFocus(table); err != nil || !ok {
		t.Fatalf("focus table: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[B")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["widget"] != table || ev["index"] != 1 {
		t.Fatalf("table down = %#v, %v", ev, err)
	}
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["widget"] != table || ev["index"] != 1 {
		t.Fatalf("table enter = %#v", ev)
	}

	// Menu.
	menu, _ := rtuiSessionCreateWidget("menu")
	rtuiSessionSetWidget(menu, map[string]any{"x": 1, "y": 7, "width": 12, "height": 3, "items": []any{"One", "Two", "Three"}})
	rtuiSessionAddWidget(0, menu)
	// Dropdown.
	drop, _ := rtuiSessionCreateWidget("dropdown")
	rtuiSessionSetWidget(drop, map[string]any{"x": 16, "y": 1, "width": 12, "height": 3, "items": []any{"X", "Y"}})
	rtuiSessionAddWidget(0, drop)
	if ok, err := rtuiSessionFocus(drop); err != nil || !ok {
		t.Fatalf("focus dropdown: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "open" || ev["widget"] != drop || ev["open"] != true {
		t.Fatalf("dropdown open = %#v", ev)
	}
	fake.feedInput("\x1b[B")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "select" || ev["index"] != 1 {
		t.Fatalf("dropdown down = %#v", ev)
	}
	fake.feedInput("\r")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["widget"] != drop || ev["value"] != "Y" {
		t.Fatalf("dropdown activate = %#v", ev)
	}
	if got, _ := rtuiSessionGetWidget(drop); got["open"] != false || got["selected"] != 1 {
		t.Fatalf("dropdown state = %#v", got)
	}

	// Log view with append, follow, and scroll.
	logw, _ := rtuiSessionCreateWidget("log_view")
	rtuiSessionSetWidget(logw, map[string]any{"x": 1, "y": 11, "width": 20, "height": 3, "items": []any{"l1", "l2", "l3"}})
	rtuiSessionAddWidget(0, logw)
	if err := rtuiSessionAppend(logw, "l4"); err != nil {
		t.Fatal(err)
	}
	if ok, err := rtuiSessionFocus(logw); err != nil || !ok {
		t.Fatalf("focus log: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[H")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "scroll" || ev["scroll"] != 0 || ev["follow"] != false {
		t.Fatalf("log home = %#v", ev)
	}
	if err := rtuiSessionAppend(logw, "l5"); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.writes[len(fake.writes)-1], "l1") {
		t.Fatalf("log non-follow render should start at l1: %q", fake.writes[len(fake.writes)-1])
	}
	fake.feedInput("\x1b[F")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "scroll" || ev["follow"] != true {
		t.Fatalf("log end = %#v", ev)
	}

	// Scroll view with labels and wheel scrolling.
	sv, _ := rtuiSessionCreateWidget("scroll_view")
	rtuiSessionSetWidget(sv, map[string]any{"x": 30, "y": 1, "width": 14, "height": 6})
	rtuiSessionAddWidget(0, sv)
	for _, row := range []string{"r1", "r2", "r3", "r4", "r5", "r6", "r7", "r8"} {
		child, _ := rtuiSessionCreateWidget("label")
		rtuiSessionSetWidget(child, map[string]any{"text": row, "height": 1})
		rtuiSessionAddWidget(sv, child)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("\x1b[<65;31;2M")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "scroll" || ev["widget"] != sv || ev["scroll"] != 2 {
		t.Fatalf("scroll view wheel = %#v", ev)
	}
	if ok, err := rtuiSessionFocus(sv); err != nil || !ok {
		t.Fatalf("focus scroll view: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[5~")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "scroll" || ev["widget"] != sv || ev["scroll"] != 0 {
		t.Fatalf("scroll view page_up = %#v", ev)
	}

	// Tabs with pages.
	tabs, _ := rtuiSessionCreateWidget("tabs")
	rtuiSessionSetWidget(tabs, map[string]any{"x": 30, "y": 8, "width": 24, "height": 5, "items": []any{"A", "B"}})
	rtuiSessionAddWidget(0, tabs)
	pageA, _ := rtuiSessionCreateWidget("container")
	rtuiSessionAddWidget(tabs, pageA)
	labA, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(labA, map[string]any{"text": "PageA"})
	rtuiSessionAddWidget(pageA, labA)
	pageB, _ := rtuiSessionCreateWidget("container")
	rtuiSessionAddWidget(tabs, pageB)
	labB, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(labB, map[string]any{"text": "PageB"})
	rtuiSessionAddWidget(pageB, labB)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if ok, err := rtuiSessionFocus(tabs); err != nil || !ok {
		t.Fatalf("focus tabs: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[C")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "select" || ev["widget"] != tabs || ev["index"] != 1 || ev["value"] != "B" {
		t.Fatalf("tabs right = %#v", ev)
	}
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	last := fake.writes[len(fake.writes)-1]
	if !strings.Contains(last, "PageB") || strings.Contains(last, "PageA") {
		t.Fatalf("tabs page B render wrong: %q", last)
	}

	// Split pane.
	split, _ := rtuiSessionCreateWidget("split_pane")
	rtuiSessionSetWidget(split, map[string]any{"x": 30, "y": 14, "width": 20, "height": 5, "orientation": "horizontal", "ratio": 0.5})
	rtuiSessionAddWidget(0, split)
	left, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(left, map[string]any{"text": "Left"})
	rtuiSessionAddWidget(split, left)
	right, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(right, map[string]any{"text": "Right"})
	rtuiSessionAddWidget(split, right)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	last = fake.writes[len(fake.writes)-1]
	if !strings.Contains(last, "Left") || !strings.Contains(last, "Right") || !strings.Contains(last, "│") {
		t.Fatalf("split pane render missing pieces: %q", last)
	}

	// Tree with nested nodes, collapse/expand and selection.
	tree, _ := rtuiSessionCreateWidget("tree")
	rtuiSessionSetWidget(tree, map[string]any{
		"x": 1, "y": 15, "width": 22, "height": 6,
		"items": []any{
			map[string]any{"text": "Root", "expanded": true, "children": []any{
				map[string]any{"text": "Child"},
			}},
			"Leaf",
		},
	})
	rtuiSessionAddWidget(0, tree)
	if ok, err := rtuiSessionFocus(tree); err != nil || !ok {
		t.Fatalf("focus tree: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[D")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "toggle" || ev["expanded"] != false || ev["text"] != "Root" {
		t.Fatalf("tree collapse = %#v", ev)
	}
	fake.feedInput("\x1b[C")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "toggle" || ev["expanded"] != true {
		t.Fatalf("tree expand = %#v", ev)
	}
	fake.feedInput("\x1b[B")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "select" || ev["text"] != "Child" || ev["depth"] != 1 {
		t.Fatalf("tree down = %#v", ev)
	}
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.writes[len(fake.writes)-1], "Root") || !strings.Contains(fake.writes[len(fake.writes)-1], "Child") {
		t.Fatalf("tree render missing nodes: %q", fake.writes[len(fake.writes)-1])
	}

}

func TestRTUIModalFocusRestriction(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	outside, _ := rtuiSessionCreateWidget("button")
	rtuiSessionSetWidget(outside, map[string]any{"x": 1, "y": 1, "width": 8, "height": 1, "text": "Out"})
	rtuiSessionAddWidget(0, outside)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if id, _ := rtuiSessionFocused(); id != outside {
		t.Fatalf("outside focus = %d", id)
	}

	modal, _ := rtuiSessionCreateWidget("modal")
	rtuiSessionSetWidget(modal, map[string]any{
		"x": 8, "y": 3, "width": 24, "height": 6, "title": "Dialog",
	})
	rtuiSessionAddWidget(0, modal)
	inside, _ := rtuiSessionCreateWidget("button")
	rtuiSessionSetWidget(inside, map[string]any{"text": "In"})
	rtuiSessionAddWidget(modal, inside)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if id, _ := rtuiSessionFocused(); id != inside {
		t.Fatalf("focus should move into modal, got %d want %d", id, inside)
	}
	if ok, err := rtuiSessionFocus(outside); err != nil || ok {
		t.Fatalf("focus outside modal = %v, %v; want false", ok, err)
	}
	if err := rtuiSessionRemoveWidget(modal); err != nil {
		t.Fatal(err)
	}
	if id, _ := rtuiSessionFocused(); id != outside {
		t.Fatalf("focus after modal close = %d want %d", id, outside)
	}

	// Hiding a modal also releases focus back to the previous target.
	modal2, _ := rtuiSessionCreateWidget("modal")
	rtuiSessionSetWidget(modal2, map[string]any{"x": 8, "y": 3, "width": 24, "height": 6, "title": "Dialog2"})
	rtuiSessionAddWidget(0, modal2)
	inside2, _ := rtuiSessionCreateWidget("button")
	rtuiSessionSetWidget(inside2, map[string]any{"text": "In2"})
	rtuiSessionAddWidget(modal2, inside2)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if id, _ := rtuiSessionFocused(); id != inside2 {
		t.Fatalf("focus should move into modal2, got %d want %d", id, inside2)
	}
	if err := rtuiSessionSetWidget(modal2, map[string]any{"hidden": true}); err != nil {
		t.Fatal(err)
	}
	if id, _ := rtuiSessionFocused(); id != outside {
		t.Fatalf("focus after hiding modal = %d want %d", id, outside)
	}
}

func TestRTUIModalRendersOpaquely(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(24, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	bg, _ := rtuiSessionCreateWidget("label")
	if err := rtuiSessionSetWidget(bg, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 5,
		"text": "UNDERLYING\nUNDERLYING\nUNDERLYING\nUNDERLYING\nUNDERLYING",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, bg)
	modal, _ := rtuiSessionCreateWidget("modal")
	if err := rtuiSessionSetWidget(modal, map[string]any{
		"x": 3, "y": 2, "width": 12, "height": 4, "title": "Popup",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, modal)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	err := rtuiWithSession(func(s *rtuiSession) error {
		// Modal rect is 0-based x=2,y=1,w=12,h=4. An untouched interior
		// cell must be a blank space, not the underlying 'U' text.
		cell := s.renderer.displayed.cellAt(4, 2)
		if cell.glyph != " " {
			return fmt.Errorf("modal interior cell = %q, want blank space", cell.glyph)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRTUIRootDockAndGridLayouts(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	if err := rtuiSessionSetWidget(0, map[string]any{"layout": "dock", "padding": 1, "spacing": 1}); err != nil {
		t.Fatal(err)
	}
	status, _ := rtuiSessionCreateWidget("status_bar")
	if err := rtuiSessionSetWidget(status, map[string]any{"dock": "bottom", "height": 1, "text": "Status"}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, status)
	top, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(top, map[string]any{"dock": "top", "height": 1, "expand": false, "layout": "horizontal", "spacing": 1}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, top)
	header, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(header, map[string]any{"text": "Header", "expand": true})
	rtuiSessionAddWidget(top, header)
	main, _ := rtuiSessionCreateWidget("grid")
	if err := rtuiSessionSetWidget(main, map[string]any{"dock": "fill", "columns": 2, "spacing": 1}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, main)
	left, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(left, map[string]any{"text": "L"})
	rtuiSessionAddWidget(main, left)
	right, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(right, map[string]any{"text": "R"})
	rtuiSessionAddWidget(main, right)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}

	type allocCheck struct {
		name string
		id   int
		x    int
		y    int
		w    int
		h    int
	}
	checkAlloc := func(checks []allocCheck) {
		t.Helper()
		for _, c := range checks {
			got, err := rtuiSessionGetWidget(c.id)
			if err != nil {
				t.Fatal(err)
			}
			if got["allocated_x"] != c.x || got["allocated_y"] != c.y || got["allocated_width"] != c.w || got["allocated_height"] != c.h {
				t.Fatalf("root dock %s allocation = (%v,%v,%v,%v), want (%d,%d,%d,%d)", c.name,
					got["allocated_x"], got["allocated_y"], got["allocated_width"], got["allocated_height"], c.x, c.y, c.w, c.h)
			}
		}
	}
	checkAlloc([]allocCheck{
		{"status", status, 2, 11, 38, 1},
		{"top", top, 2, 2, 38, 1},
		{"main", main, 2, 4, 38, 6},
		{"left", left, 2, 4, 19, 6},
		{"right", right, 22, 4, 18, 6},
	})

	for _, id := range []int{status, top, main} {
		if err := rtuiSessionRemoveWidget(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := rtuiSessionSetWidget(0, map[string]any{"layout": "grid", "columns": 2, "spacing": 1}); err != nil {
		t.Fatal(err)
	}
	ga, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(ga, map[string]any{"text": "GA"})
	rtuiSessionAddWidget(0, ga)
	gb, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(gb, map[string]any{"text": "GB"})
	rtuiSessionAddWidget(0, gb)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	checkAlloc([]allocCheck{
		{"grid A", ga, 2, 2, 19, 10},
		{"grid B", gb, 22, 2, 18, 10},
	})
}

func TestRTUITextAreaEditControlsAndScrolling(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(20, 6)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	longText := "0123456789abcdef"
	ta, _ := rtuiSessionCreateWidget("text_area")
	if err := rtuiSessionSetWidget(ta, map[string]any{
		"x": 1, "y": 1, "width": 8, "height": 2, "text": longText,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, ta)
	if ok, err := rtuiSessionFocus(ta); err != nil || !ok {
		t.Fatalf("focus text_area: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	got, _ := rtuiSessionGetWidget(ta)
	if got["scroll_x"] != 9 {
		t.Fatalf("horizontal scroll_x = %v, want 9", got["scroll_x"])
	}
	if last := fake.writes[len(fake.writes)-1]; !strings.Contains(last, "9abcdef") {
		t.Fatalf("horizontally scrolled text_area render = %q", last)
	}

	fake.feedInput("\x1b[H")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "cursor" || ev["cursor"] != 0 {
		t.Fatalf("text_area home = %#v, %v", ev, err)
	}
	got, _ = rtuiSessionGetWidget(ta)
	if got["scroll_x"] != 0 {
		t.Fatalf("horizontal scroll_x after home = %v, want 0", got["scroll_x"])
	}
	if last := fake.writes[len(fake.writes)-1]; !strings.Contains(last, "1234567") {
		t.Fatalf("text_area home render = %q", last)
	}

	fake.feedInput("\x1b[F")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "cursor" || ev["cursor"] != len(longText) {
		t.Fatalf("text_area end = %#v, %v", ev, err)
	}
	fake.feedInput("\x13")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "submit" || ev["widget"] != ta || ev["value"] != longText || ev["text"] != longText {
		t.Fatalf("text_area Ctrl-S submit = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b")
	ev, err = rtuiSessionPoll(120)
	if err != nil || ev == nil || ev["type"] != "cancel" || ev["widget"] != ta || ev["value"] != longText {
		t.Fatalf("text_area Escape cancel = %#v, %v", ev, err)
	}

	// Setting shorter text resets horizontal scrolling; long multi-line text
	// scrolls vertically to keep the cursor visible.
	if err := rtuiSessionSetWidget(ta, map[string]any{"text": "xy"}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	got, _ = rtuiSessionGetWidget(ta)
	if got["text"] != "xy" || got["scroll_x"] != 0 || got["cursor"] != 2 {
		t.Fatalf("text_area reset text options = %#v", got)
	}
	if err := rtuiSessionSetWidget(ta, map[string]any{"text": "0\n1\n2\n3\n4\n5\n6"}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	got, _ = rtuiSessionGetWidget(ta)
	if got["scroll"] != 5 {
		t.Fatalf("vertical scroll = %v, want 5", got["scroll"])
	}
	last := fake.writes[len(fake.writes)-1]
	if !strings.Contains(last, "5") || !strings.Contains(last, "6") {
		t.Fatalf("vertically scrolled text_area render missing tail lines: %q", last)
	}
}

func TestRTUIUnicodeInputAndTextAreaClusters(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(32, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	combining := "e\u0301"
	clusters := rtuiLineClusters("界" + combining + "x")
	if len(clusters) != 3 || clusters[0].text != "界" || clusters[0].width != 2 ||
		clusters[1].text != combining || clusters[1].width != 1 || clusters[2].text != "x" {
		t.Fatalf("unicode clusters = %#v", clusters)
	}
	if got := rtuiTextDisplayCol("界"+combining+"x", len([]rune("界"+combining+"x"))); got != 4 {
		t.Fatalf("display width = %d, want 4", got)
	}
	if got := rtuiTextDisplayColToRune("界"+combining+"x", 2); got != 1 {
		t.Fatalf("display col 2 maps to rune %d, want 1", got)
	}

	in, _ := rtuiSessionCreateWidget("input")
	if err := rtuiSessionSetWidget(in, map[string]any{
		"x": 1, "y": 1, "width": 16, "height": 1, "text": "A界" + combining + "B",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, in)
	ta, _ := rtuiSessionCreateWidget("text_area")
	if err := rtuiSessionSetWidget(ta, map[string]any{
		"x": 1, "y": 3, "width": 14, "height": 3, "text": "界" + combining + "\n次行",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, ta)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	if !strings.Contains(out, "A界"+combining+"B") {
		t.Fatalf("input render lost wide/combining text: %q", out)
	}
	if !strings.Contains(out, "界"+combining) || !strings.Contains(out, "次行") {
		t.Fatalf("text_area render lost wide/combining text: %q", out)
	}
}

func TestRTUIGraphemeEditingControls(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(32, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	combining := "e\u0301"
	in, _ := rtuiSessionCreateWidget("input")
	if err := rtuiSessionSetWidget(in, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 1, "text": "a" + combining + "b",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, in)
	if ok, err := rtuiSessionFocus(in); err != nil || !ok {
		t.Fatalf("focus input: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)

	for _, want := range []int{3, 1, 0} {
		fake.feedInput("\x1b[D")
		ev, _ := rtuiSessionPoll(100)
		if ev == nil || ev["type"] != "cursor" || ev["cursor"] != want {
			t.Fatalf("input left cursor = %#v, want %d", ev, want)
		}
	}
	for _, want := range []int{1, 3, 4} {
		fake.feedInput("\x1b[C")
		ev, _ := rtuiSessionPoll(100)
		if ev == nil || ev["type"] != "cursor" || ev["cursor"] != want {
			t.Fatalf("input right cursor = %#v, want %d", ev, want)
		}
	}
	fake.feedInput("\x7f")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "change" || ev["value"] != "a"+combining || ev["cursor"] != 3 {
		t.Fatalf("input backspace cluster = %#v", ev)
	}
	fake.feedInput("\x7f")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "change" || ev["value"] != "a" || ev["cursor"] != 1 {
		t.Fatalf("input backspace combining cluster = %#v", ev)
	}
	fake.feedInput("\x1b[H")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 0 {
		t.Fatalf("input home = %#v", ev)
	}
	fake.feedInput("\x1b[3~")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "change" || ev["value"] != "" {
		t.Fatalf("input delete = %#v", ev)
	}
	// Shift+Left selects the entire combining cluster.
	if err := rtuiSessionSetWidget(in, map[string]any{"text": combining + "x"}); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("\x1b[1;2D")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 2 || ev["selection_start"] != 3 {
		t.Fatalf("input shift-left cluster = %#v", ev)
	}
	fake.feedInput("\x1b[1;2D")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 0 || ev["selection_start"] != 3 {
		t.Fatalf("input shift-left second cluster = %#v", ev)
	}
	fake.feedInput("\x7f")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "change" || ev["value"] != "" {
		t.Fatalf("input delete multi-cluster selection = %#v", ev)
	}

	ta, _ := rtuiSessionCreateWidget("text_area")
	if err := rtuiSessionSetWidget(ta, map[string]any{
		"x": 1, "y": 3, "width": 20, "height": 4, "text": combining + "x",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, ta)
	if ok, err := rtuiSessionFocus(ta); err != nil || !ok {
		t.Fatalf("focus text_area: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[D")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 2 {
		t.Fatalf("text_area left before x = %#v", ev)
	}
	fake.feedInput("\x1b[D")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 0 {
		t.Fatalf("text_area left across cluster = %#v", ev)
	}
	fake.feedInput("\x1b[C")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 2 {
		t.Fatalf("text_area right across cluster = %#v", ev)
	}
	fake.feedInput("\x1b[3~")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "change" || ev["value"] != combining || ev["cursor"] != 2 {
		t.Fatalf("text_area delete x = %#v", ev)
	}
	fake.feedInput("\x7f")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "change" || ev["value"] != "" || ev["cursor"] != 0 {
		t.Fatalf("text_area backspace cluster = %#v", ev)
	}

	// Up/Down preserve display column across wide glyphs.
	if err := rtuiSessionSetWidget(ta, map[string]any{"text": "界x\nab"}); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("\x1b[A")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["row"] != 0 || ev["col"] != 1 {
		t.Fatalf("text_area up display column = %#v", ev)
	}
	fake.feedInput("\x1b[B")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["row"] != 1 || ev["col"] != 2 {
		t.Fatalf("text_area down display column = %#v", ev)
	}
}

func TestRTUIThemeRoleBackgroundInheritance(t *testing.T) {
	theme, err := rtuiBuildTheme(map[string]any{
		"color_mode": "truecolor",
		"styles": map[string]any{
			"base":      map[string]any{"fg": int(rtuiColorRGB(10, 20, 30)), "bg": int(rtuiColorRGB(40, 50, 60))},
			"accent":    map[string]any{"fg": int(rtuiColorRGB(200, 210, 220)), "bold": true},
			"selected":  map[string]any{"reverse": true},
			"custom_bg": map[string]any{"bg": int(rtuiColorRGB(70, 80, 90))},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	w := newRTUIWidget(1, "label")
	accent := theme.widgetStyle(w, "accent")
	if accent.fg != rtuiColorRGB(200, 210, 220) || accent.bg != rtuiColorRGB(40, 50, 60) || accent.attr&rtuiAttrBold == 0 {
		t.Fatalf("accent style did not inherit base bg: %#v", accent)
	}
	selected := theme.widgetStyle(w, "selected")
	if selected.fg != rtuiColorRGB(10, 20, 30) || selected.bg != rtuiColorRGB(40, 50, 60) || selected.attr&rtuiAttrReverse == 0 {
		t.Fatalf("attribute-only role did not inherit base colors: %#v", selected)
	}
	custom := theme.widgetStyle(w, "custom_bg")
	if custom.fg != rtuiColorRGB(10, 20, 30) || custom.bg != rtuiColorRGB(70, 80, 90) {
		t.Fatalf("bg-only role did not inherit base fg: %#v", custom)
	}
	missing := theme.widgetStyle(w, "not_defined")
	if missing.fg != rtuiColorRGB(10, 20, 30) || missing.bg != rtuiColorRGB(40, 50, 60) {
		t.Fatalf("unknown role did not inherit base: %#v", missing)
	}
	w2 := newRTUIWidget(2, "label")
	w2.styleRole = "accent"
	w2.fgSet = true
	w2.fg = rtuiColorRGB(1, 2, 3)
	w2.bgSet = true
	w2.bg = rtuiColorRGB(4, 5, 6)
	override := theme.widgetStyle(w2, "accent")
	if override.fg != rtuiColorRGB(1, 2, 3) || override.bg != rtuiColorRGB(4, 5, 6) {
		t.Fatalf("widget color override did not win: %#v", override)
	}
}

func TestRTUIMenuBarKeyboardMouseAndState(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	items := []any{
		map[string]any{
			"label": "File",
			"items": []any{
				map[string]any{"label": "New", "command": "new", "shortcut": "Ctrl-N"},
				map[string]any{
					"label": "Recent",
					"items": []any{
						map[string]any{"label": "notes.txt", "command": "recent:notes", "checked": true},
						map[string]any{"separator": true},
						map[string]any{"label": "Disabled", "command": "disabled", "enabled": false},
						map[string]any{"label": "report.md", "command": "recent:report"},
					},
				},
				map[string]any{"separator": true},
				map[string]any{"label": "Quit", "command": "quit"},
			},
		},
		map[string]any{
			"label": "View",
			"items": []any{
				map[string]any{"label": "Zoom", "command": "zoom"},
			},
		},
	}
	mb, _ := rtuiSessionCreateWidget("menubar")
	if err := rtuiSessionSetWidget(mb, map[string]any{"x": 1, "y": 1, "width": 30, "height": 1, "items": items}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, mb)
	if ok, err := rtuiSessionFocus(mb); err != nil || !ok {
		t.Fatalf("focus menubar: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if out := strings.Join(fake.writes, ""); !strings.Contains(out, "File") || !strings.Contains(out, "View") {
		t.Fatalf("menubar render missing labels: %q", out)
	}
	fake.feedInput("\x1b[B")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "open" || ev["widget"] != mb || ev["index"] != 0 || ev["label"] != "File" {
		t.Fatalf("menubar open = %#v", ev)
	}
	if got, _ := rtuiSessionGetWidget(mb); got["open"] != true || got["selected"] != 0 {
		t.Fatalf("menubar open state = %#v", got)
	}
	fake.feedInput("\x1b[B")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "select" || ev["value"] != "Recent" || ev["index"] != 1 {
		t.Fatalf("menubar select Recent = %#v", ev)
	}
	fake.feedInput("\x1b[C")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "select" || ev["value"] != "notes.txt" {
		t.Fatalf("menubar open submenu = %#v", ev)
	}
	fake.feedInput("\x1b[B")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "select" || ev["value"] != "report.md" {
		t.Fatalf("menubar skip separator/disabled = %#v", ev)
	}
	fake.feedInput("\r")
	ev, _ := rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["widget"] != mb || ev["command"] != "recent:report" || ev["label"] != "report.md" || ev["value"] != "recent:report" {
		t.Fatalf("menubar activate = %#v", ev)
	}
	if got, _ := rtuiSessionGetWidget(mb); got["open"] != false {
		t.Fatalf("menubar closed after activate: %#v", got)
	}
	// Escape closes a submenu first, then the root menu.
	fake.feedInput("\r")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "open" {
		t.Fatalf("menubar reopen = %#v", ev)
	}
	fake.feedInput("\x1b[B")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[C")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "select" || ev["value"] != "Recent" {
		t.Fatalf("menubar escape submenu = %#v", ev)
	}
	fake.feedInput("\x1b")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "close" || ev["reason"] != "escape" {
		t.Fatalf("menubar escape root = %#v", ev)
	}
	// Top-level Right switches menus while open.
	fake.feedInput("\x1b[B")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[C")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "open" || ev["label"] != "View" {
		t.Fatalf("menubar switch top-level = %#v", ev)
	}
	// Clicking the popup item activates it.
	fake.feedInput("\x1b[<0;8;3M")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "activate" || ev["command"] != "zoom" {
		t.Fatalf("menubar mouse activate = %#v", ev)
	}
	// Clicking outside dismisses the menu.
	fake.feedInput("\r")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<0;30;10M")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "close" || ev["reason"] != "outside" {
		t.Fatalf("menubar outside click = %#v", ev)
	}
	// Clicking the View top-level item opens it directly.
	fake.feedInput("\x1b[<0;8;1M")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "open" || ev["label"] != "View" {
		t.Fatalf("menubar mouse open = %#v", ev)
	}
	fake.feedInput("\x1b[<0;8;1M")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "close" || ev["reason"] != "toggle" {
		t.Fatalf("menubar mouse toggle close = %#v", ev)
	}
}

func TestRTUIThemeExplicitColorsClearInheritedReverse(t *testing.T) {
	theme, err := rtuiBuildTheme(map[string]any{
		"color_mode": "truecolor",
		"styles": map[string]any{
			"cursor": map[string]any{
				"fg": int(rtuiColorRGB(24, 28, 38)),
				"bg": int(rtuiColorRGB(224, 175, 104)),
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	w := newRTUIWidget(1, "text_area")
	cursor := theme.widgetStyle(w, "cursor")
	if cursor.attr&rtuiAttrReverse != 0 {
		t.Fatalf("explicit cursor colors kept inherited reverse attr: %#v", cursor)
	}
	if cursor.fg != rtuiColorRGB(24, 28, 38) || cursor.bg != rtuiColorRGB(224, 175, 104) {
		t.Fatalf("cursor colors = %#v", cursor)
	}

	explicit, err := rtuiBuildTheme(map[string]any{
		"styles": map[string]any{
			"cursor": map[string]any{
				"fg":      int(rtuiColorRGB(1, 2, 3)),
				"bg":      int(rtuiColorRGB(4, 5, 6)),
				"reverse": true,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if st := explicit.widgetStyle(w, "cursor"); st.attr&rtuiAttrReverse == 0 {
		t.Fatalf("explicit reverse was not preserved: %#v", st)
	}

	tuiMap, err := rtuiThemeMapFromTUI(map[string]any{
		"bg": "0", "fg": "7", "hi_bg": "1", "hi_fg": "6", "select_bg": "4", "select_fg": "7",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	styles := tuiMap["styles"].(map[string]any)
	for _, role := range []string{"focused", "button_focus", "selected"} {
		style := styles[role].(map[string]any)
		if rev, ok := style["reverse"].(bool); ok && rev {
			t.Fatalf("TUI converted %s kept inherited reverse: %#v", role, style)
		}
	}
}

func TestRTUIEmojiEditingTraversalAndDeletion(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	in, _ := rtuiSessionCreateWidget("input")
	text := "🚀🇺🇸1\ufe0f\u20e3\u2764\ufe0fA"
	wantBounds := []int{0, 1, 3, 6, 8, 9}
	if got := rtuiGraphemeBounds(text); len(got) != len(wantBounds) {
		t.Fatalf("bounds = %v, want %v", got, wantBounds)
	} else {
		for i := range got {
			if got[i] != wantBounds[i] {
				t.Fatalf("bounds = %v, want %v", got, wantBounds)
			}
		}
	}
	if err := rtuiSessionSetWidget(in, map[string]any{"x": 1, "y": 1, "width": 30, "height": 1, "text": text}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, in)
	if ok, err := rtuiSessionFocus(in); err != nil || !ok {
		t.Fatalf("focus input: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	for _, want := range []int{8, 6, 3, 1, 0} {
		fake.feedInput("\x1b[D")
		if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["cursor"] != want {
			t.Fatalf("emoji left cursor = %#v, want %d", ev, want)
		}
	}
	for _, want := range []int{1, 3, 6, 8, 9} {
		fake.feedInput("\x1b[C")
		if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["cursor"] != want {
			t.Fatalf("emoji right cursor = %#v, want %d", ev, want)
		}
	}
	fake.feedInput("\x1b[1;2D")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["cursor"] != 8 || ev["selection_start"] != 9 {
		t.Fatalf("emoji shift-left = %#v", ev)
	}
	fake.feedInput("\x1b[1;2D")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["cursor"] != 6 || ev["selection_start"] != 9 {
		t.Fatalf("emoji second shift-left = %#v", ev)
	}
	fake.feedInput("\x7f")
	ev, _ := rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "🚀🇺🇸1\ufe0f\u20e3" || ev["cursor"] != 6 {
		t.Fatalf("emoji delete selection = %#v", ev)
	}
	fake.feedInput("\x7f")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["value"] != "🚀🇺🇸" || ev["cursor"] != 3 {
		t.Fatalf("emoji backspace keycap = %#v", ev)
	}
	fake.feedInput("\x1b[3~")
	// cursor is at end; Delete is a no-op.
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "key" {
		t.Fatalf("emoji delete at end = %#v", ev)
	}

	ta, _ := rtuiSessionCreateWidget("text_area")
	if err := rtuiSessionSetWidget(ta, map[string]any{
		"x": 1, "y": 3, "width": 20, "height": 4, "text": "🚀x\nab",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, ta)
	if ok, err := rtuiSessionFocus(ta); err != nil || !ok {
		t.Fatalf("focus text_area: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[A")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["row"] != 0 || ev["col"] != 1 {
		t.Fatalf("text_area emoji up display column = %#v", ev)
	}
	fake.feedInput("\x1b[B")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "cursor" || ev["row"] != 1 || ev["col"] != 2 {
		t.Fatalf("text_area emoji down display column = %#v", ev)
	}
}

func TestRTUIMenuBarMnemonicShortcuts(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	if got := rtuiMenuItemLabel(map[string]any{"label": "E&xit"}); got != "Exit" {
		t.Fatalf("display label = %q, want Exit", got)
	}
	if got := rtuiMenuItemLabel(map[string]any{"label": "&&Literal"}); got != "&Literal" {
		t.Fatalf("literal ampersand display label = %q, want &Literal", got)
	}
	if got := rtuiMenuItemLabel(map[string]any{"label": "Copy", "mnemonic": "y"}); got != "Copy" {
		t.Fatalf("mnemonic override changed display label: %q", got)
	}
	if mn, ok := rtuiMenuItemMnemonic(map[string]any{"label": "Copy", "mnemonic": "y"}); !ok || mn != 'y' {
		t.Fatalf("mnemonic override = %q, %v", mn, ok)
	}

	items := []any{
		map[string]any{
			"label": "&File",
			"items": []any{
				map[string]any{"label": "&New", "command": "new"},
				map[string]any{"label": "E&xit", "command": "exit"},
				map[string]any{
					"label": "T&ools",
					"items": []any{
						map[string]any{"label": "&Alpha", "command": "alpha"},
						map[string]any{"label": "&Beta", "command": "beta", "enabled": false},
						map[string]any{"label": "&Bravo", "command": "bravo"},
					},
				},
			},
		},
		map[string]any{
			"label": "&Edit",
			"items": []any{
				map[string]any{"label": "Cu&t", "command": "cut"},
				map[string]any{"label": "Copy", "command": "copy", "mnemonic": "y"},
			},
		},
	}
	in, _ := rtuiSessionCreateWidget("input")
	if err := rtuiSessionSetWidget(in, map[string]any{"x": 1, "y": 3, "width": 20, "height": 1, "text": "x"}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, in)
	mb, _ := rtuiSessionCreateWidget("menubar")
	if err := rtuiSessionSetWidget(mb, map[string]any{"x": 1, "y": 1, "width": 30, "height": 1, "items": items}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, mb)
	if ok, err := rtuiSessionFocus(in); err != nil || !ok {
		t.Fatalf("focus input: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)

	// Alt+F from a focused input opens File without typing f.
	fake.feedInput("\x1bf")
	ev, _ := rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "open" || ev["widget"] != mb || ev["label"] != "File" || ev["index"] != 0 {
		t.Fatalf("Alt+F open = %#v", ev)
	}
	if got, _ := rtuiSessionGetWidget(in); got["text"] != "x" {
		t.Fatalf("Alt+F typed into input: %#v", got)
	}
	if focused, _ := rtuiSessionFocused(); focused != mb {
		t.Fatalf("Alt+F focus = %d, want menubar %d", focused, mb)
	}
	_, _ = rtuiSessionPoll(0) // drain queued focus event
	fake.feedInput("\x1bf")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "close" || ev["reason"] != "mnemonic" {
		t.Fatalf("Alt+F toggle close = %#v", ev)
	}
	if got, _ := rtuiSessionGetWidget(mb); got["open"] != false {
		t.Fatalf("menubar did not close after Alt+F toggle: %#v", got)
	}

	// Reopen and activate a leaf via its item mnemonic.
	fake.feedInput("\x1bf")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "open" || ev["label"] != "File" {
		t.Fatalf("Alt+F reopen = %#v", ev)
	}
	fake.feedInput("n")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["command"] != "new" || ev["label"] != "New" {
		t.Fatalf("item mnemonic New = %#v", ev)
	}
	path := ev["path"].([]any)
	if len(path) != 2 || path[0] != "File" || path[1] != "New" {
		t.Fatalf("item mnemonic stripped path = %#v", path)
	}

	// Open a submenu via its mnemonic, then activate an item in the submenu.
	fake.feedInput("\x1bf")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("o")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "select" || ev["value"] != "Alpha" {
		t.Fatalf("submenu mnemonic open = %#v", ev)
	}
	fake.feedInput("a")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["command"] != "alpha" {
		t.Fatalf("submenu item mnemonic = %#v", ev)
	}

	// Disabled item mnemonic is skipped; matching enabled item activates.
	fake.feedInput("\x1bf")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("o")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("b")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["command"] != "bravo" {
		t.Fatalf("disabled mnemonic skip = %#v", ev)
	}

	// Explicit .mnemonic override works globally and inside the menu.
	if ok, err := rtuiSessionFocus(in); err != nil || !ok {
		t.Fatalf("refocus input: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1be")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "open" || ev["label"] != "Edit" {
		t.Fatalf("Alt+E open = %#v", ev)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("y")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "activate" || ev["command"] != "copy" {
		t.Fatalf("explicit mnemonic activate = %#v", ev)
	}
}

func TestRTUIMenubarAltEncodingsAndF10(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	items := []any{
		map[string]any{
			"label": "&File",
			"items": []any{
				map[string]any{"label": "&New", "command": "new"},
			},
		},
		map[string]any{
			"label": "&View",
			"items": []any{
				map[string]any{"label": "&Overview", "command": "overview"},
			},
		},
	}
	in, _ := rtuiSessionCreateWidget("input")
	if err := rtuiSessionSetWidget(in, map[string]any{"x": 1, "y": 3, "width": 20, "height": 1, "text": "x"}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, in)
	mb, _ := rtuiSessionCreateWidget("menubar")
	if err := rtuiSessionSetWidget(mb, map[string]any{"x": 1, "y": 1, "width": 30, "height": 1, "items": items}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, mb)
	if ok, err := rtuiSessionFocus(in); err != nil || !ok {
		t.Fatalf("focus input: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)

	for _, tc := range []struct {
		name string
		seq  string
	}{
		{"esc", "\x1bf"},
		{"xterm-modifyOtherKeys", "\x1b[27;3;102~"},
		{"kitty-keyboard", "\x1b[102;3u"},
	} {
		fake.feedInput(tc.seq)
		ev, err := rtuiSessionPoll(100)
		if err != nil || ev == nil || ev["type"] != "open" || ev["widget"] != mb || ev["label"] != "File" {
			t.Fatalf("%s open = %#v, %v", tc.name, ev, err)
		}
		_, _ = rtuiSessionPoll(0) // drain queued focus event
		fake.feedInput(tc.seq)
		ev, err = rtuiSessionPoll(100)
		if err != nil || ev == nil || ev["type"] != "close" || ev["reason"] != "mnemonic" {
			t.Fatalf("%s toggle close = %#v, %v", tc.name, ev, err)
		}
	}

	if ok, err := rtuiSessionFocus(in); err != nil || !ok {
		t.Fatalf("refocus input: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[21~")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "open" || ev["label"] != "File" {
		t.Fatalf("F10 open = %#v, %v", ev, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[21~")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "close" || ev["reason"] != "f10" {
		t.Fatalf("F10 close = %#v, %v", ev, err)
	}
}
func TestRTUIFocusedCursorVsSelectedHighlightStyles(t *testing.T) {
	def := defaultRTUITheme()
	if def.styles["focused"] == def.styles["selected"] {
		t.Fatalf("default focused and selected styles are identical: %#v", def.styles["focused"])
	}
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 16)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	if err := rtuiSessionThemeSet(map[string]any{
		"color_mode": "truecolor",
		"styles": map[string]any{
			"base":     map[string]any{"fg": int(rtuiColorRGB(200, 200, 200)), "bg": int(rtuiColorRGB(0, 0, 0))},
			"focused":  map[string]any{"fg": int(rtuiColorRGB(1, 2, 3)), "bg": int(rtuiColorRGB(4, 5, 6)), "bold": true},
			"selected": map[string]any{"fg": int(rtuiColorRGB(7, 8, 9)), "bg": int(rtuiColorRGB(10, 11, 12))},
		},
	}); err != nil {
		t.Fatal(err)
	}

	table, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 4,
		"headers":  []any{"COL"},
		"rows":     []any{[]any{"row0"}, []any{"row1"}},
		"selected": 0,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	other, _ := rtuiSessionCreateWidget("button")
	if err := rtuiSessionSetWidget(other, map[string]any{"x": 1, "y": 8, "width": 10, "height": 1, "text": "Other"}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, other)

	if ok, err := rtuiSessionFocus(table); err != nil || !ok {
		t.Fatalf("focus table: %v %v", ok, err)
	}
	fake.writes = nil
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	focusedOut := strings.Join(fake.writes, "")
	if !strings.Contains(focusedOut, "38;2;1;2;3;48;2;4;5;6") {
		t.Fatalf("focused table row did not use focused style: %q", focusedOut)
	}

	if ok, err := rtuiSessionFocus(other); err != nil || !ok {
		t.Fatalf("focus other: %v %v", ok, err)
	}
	fake.writes = nil
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	selectedOut := strings.Join(fake.writes, "")
	if !strings.Contains(selectedOut, "38;2;7;8;9;48;2;10;11;12") {
		t.Fatalf("unfocused table row did not use selected style: %q", selectedOut)
	}
}

func TestRTUIMenuBarPathHighlightVsCurrentCursorStyles(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 14)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	if err := rtuiSessionThemeSet(map[string]any{
		"color_mode": "truecolor",
		"styles": map[string]any{
			"base":     map[string]any{"fg": int(rtuiColorRGB(200, 200, 200)), "bg": int(rtuiColorRGB(0, 0, 0))},
			"focused":  map[string]any{"fg": int(rtuiColorRGB(1, 2, 3)), "bg": int(rtuiColorRGB(4, 5, 6)), "bold": true},
			"selected": map[string]any{"fg": int(rtuiColorRGB(7, 8, 9)), "bg": int(rtuiColorRGB(10, 11, 12))},
		},
	}); err != nil {
		t.Fatal(err)
	}

	items := []any{
		map[string]any{
			"label": "File",
			"items": []any{
				map[string]any{"label": "New", "command": "new"},
				map[string]any{
					"label": "Recent",
					"items": []any{
						map[string]any{"label": "notes.txt", "command": "notes"},
					},
				},
			},
		},
	}
	mb, _ := rtuiSessionCreateWidget("menubar")
	if err := rtuiSessionSetWidget(mb, map[string]any{"x": 1, "y": 1, "width": 30, "height": 1, "items": items}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, mb)
	if ok, err := rtuiSessionFocus(mb); err != nil || !ok {
		t.Fatalf("focus menubar: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)

	fake.feedInput("\x1b[B")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "open" {
		t.Fatalf("menubar open = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[B")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "select" || ev["value"] != "Recent" {
		t.Fatalf("menubar select Recent = %#v, %v", ev, err)
	}
	fake.writes = nil
	fake.feedInput("\x1b[C")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "select" || ev["value"] != "notes.txt" {
		t.Fatalf("menubar select notes = %#v, %v", ev, err)
	}
	out := strings.Join(fake.writes, "")
	if !strings.Contains(out, "38;2;7;8;9;48;2;10;11;12") {
		t.Fatalf("highlighted parent menu row did not use selected style: %q", out)
	}
	if !strings.Contains(out, "38;2;1;2;3;48;2;4;5;6") {
		t.Fatalf("current menu cursor row did not use focused style: %q", out)
	}
}

func TestRTUIMarkdownFromMDWidget(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	fn, ok := stdCategoryLocalFunctions["rt"]["from_md"]
	if !ok {
		t.Fatal("rt::from_md not registered")
	}
	md := "# Help\n\nUse **bold**, *italic* and `code`.\n\n- alpha\n- beta\n\n> quoted\n\n```sh\necho hi\n```"
	rawID, err := fn("", 0, nil, md)
	if err != nil {
		t.Fatal(err)
	}
	handle := rawID.(int)
	if err := rtuiSessionSetWidget(handle, map[string]any{
		"x": 1, "y": 1, "width": 38, "height": 10,
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, handle); err != nil {
		t.Fatal(err)
	}
	if ok, err := rtuiSessionFocus(handle); err != nil || !ok {
		t.Fatalf("focus markdown: %v %v", ok, err)
	}
	fake.writes = nil
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	for _, want := range []string{"Help", "bold", "alpha", "echo hi"} {
		if !strings.Contains(out, want) {
			t.Fatalf("markdown render missing %q: %q", want, out)
		}
	}
	for _, raw := range []string{"**bold**", "```sh", "- alpha"} {
		if strings.Contains(out, raw) {
			t.Fatalf("markdown render leaked raw syntax %q: %q", raw, out)
		}
	}
	if err := rtuiSessionSetWidget(handle, map[string]any{"height": 6}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0) // drain queued focus event
	fake.feedInput("\x1b[B")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "scroll" {
		t.Fatalf("markdown down scroll = %#v, %v", ev, err)
	}
	got, err := rtuiSessionGetWidget(handle)
	if err != nil {
		t.Fatal(err)
	}
	if sc, _ := got["scroll"].(int); sc == 0 {
		t.Fatalf("markdown scroll did not advance: %#v", got["scroll"])
	}
}
