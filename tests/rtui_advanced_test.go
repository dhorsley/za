package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	if ev == nil || ev["type"] != "cursor" || ev["cursor"] != 0 {
		t.Fatalf("input ctrl-a line start = %#v", ev)
	}
	fake.feedInput("\x1ba")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "cursor" || ev["selection_start"] != 0 || ev["cursor"] != 6 {
		t.Fatalf("input alt-a select all = %#v", ev)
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
	taState, _ := rtuiSessionGetWidget(ta)
	taWant, _ := taState["text"].(string)
	fake.feedInput("\x1ba")
	_, _ = rtuiSessionPoll(100)
	if g, _ := rtuiSessionGetWidget(ta); g["selection_start"] != 0 || g["selection_text"] != taWant {
		t.Fatalf("text_area selection introspection = %#v (want %q)", g, taWant)
	}
	fake.feedInput("\x1bq")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "key" || ev["key"] != "char" || ev["ch"] != "q" || ev["alt"] != true {
		t.Fatalf("text_area alt-char passthrough = %#v", ev)
	}
	if g, _ := rtuiSessionGetWidget(ta); g["text"] != taWant {
		t.Fatalf("text_area alt-char modified text = %#v", g["text"])
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
}

func TestRTUIInputReadlineKeyBindings(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	in, _ := rtuiSessionCreateWidget("input")
	rtuiSessionSetWidget(in, map[string]any{"x": 1, "y": 1, "width": 24, "height": 1, "text": "hello world", "cursor": 11})
	rtuiSessionAddWidget(0, in)
	if ok, err := rtuiSessionFocus(in); err != nil || !ok {
		t.Fatalf("focus input: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	poll := func(seq string) map[string]any {
		t.Helper()
		fake.feedInput(seq)
		ev, err := rtuiSessionPoll(100)
		if err != nil {
			t.Fatal(err)
		}
		return ev
	}
	if ev := poll("\x01"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 0 {
		t.Fatalf("input ctrl-a = %#v", ev)
	}
	if ev := poll("\x05"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 11 {
		t.Fatalf("input ctrl-e = %#v", ev)
	}
	if ev := poll("\x1b[1;3D"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 6 {
		t.Fatalf("input alt-left = %#v", ev)
	}
	if ev := poll("\x1b[1;5D"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 0 {
		t.Fatalf("input ctrl-left = %#v", ev)
	}
	if ev := poll("\x1b[1;4C"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 5 || ev["selection_start"] != 0 {
		t.Fatalf("input shift-alt-right = %#v", ev)
	}
	if ev := poll("\x1b[1;3C"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 11 {
		t.Fatalf("input alt-right after selection = %#v", ev)
	}
	if ev := poll("\x01"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 0 {
		t.Fatalf("input ctrl-a second = %#v", ev)
	}
	var ev map[string]any
	for i := 0; i < 6; i++ {
		ev = poll("\x1b[C")
	}
	if ev == nil || ev["type"] != "cursor" || ev["cursor"] != 6 {
		t.Fatalf("input cursor move = %#v", ev)
	}
	if ev := poll("\x0b"); ev == nil || ev["type"] != "change" || ev["value"] != "hello " || ev["cursor"] != 6 {
		t.Fatalf("input ctrl-k = %#v", ev)
	}
	if ev := poll("\x1a"); ev == nil || ev["type"] != "change" || ev["value"] != "hello world" {
		t.Fatalf("input undo ctrl-k = %#v", ev)
	}
	if ev := poll("\x19"); ev == nil || ev["type"] != "change" || ev["value"] != "hello " {
		t.Fatalf("input redo ctrl-k = %#v", ev)
	}
	if ev := poll("\x15"); ev == nil || ev["type"] != "change" || ev["value"] != "" || ev["cursor"] != 0 {
		t.Fatalf("input ctrl-u = %#v", ev)
	}
	if ev := poll("\x1a"); ev == nil || ev["type"] != "change" || ev["value"] != "hello " {
		t.Fatalf("input undo ctrl-u = %#v", ev)
	}
	// Ctrl-F remains available to applications; widget must not consume it.
	fake.feedInput("\x06")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "key" || ev["key"] != "ctrl_f" {
		t.Fatalf("input unhandled ctrl-f = %#v, %v", ev, err)
	}

	ta, _ := rtuiSessionCreateWidget("text_area")
	rtuiSessionSetWidget(ta, map[string]any{"x": 1, "y": 3, "width": 24, "height": 5, "text": "line one\nline two", "cursor": 17})
	rtuiSessionAddWidget(0, ta)
	if ok, err := rtuiSessionFocus(ta); err != nil || !ok {
		t.Fatalf("focus text_area: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	if ev := poll("\x01"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 9 {
		t.Fatalf("text_area ctrl-a line start = %#v", ev)
	}
	if ev := poll("\x05"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 17 {
		t.Fatalf("text_area ctrl-e line end = %#v", ev)
	}
	if ev := poll("\x1b[1;3D"); ev == nil || ev["type"] != "cursor" || ev["cursor"] != 14 {
		t.Fatalf("text_area alt-left = %#v", ev)
	}
	if ev := poll("\x15"); ev == nil || ev["type"] != "change" || ev["value"] != "line one\ntwo" || ev["cursor"] != 9 {
		t.Fatalf("text_area ctrl-u line = %#v", ev)
	}
	if ev := poll("\x1a"); ev == nil || ev["type"] != "change" || ev["value"] != "line one\nline two" {
		t.Fatalf("text_area undo ctrl-u = %#v", ev)
	}
	// Put cursor after "lin" on line two (index 12), then kill to line end.
	rtuiSessionSetWidget(ta, map[string]any{"cursor": 12})
	_, _ = rtuiSessionPoll(0)
	if ev := poll("\x0b"); ev == nil || ev["type"] != "change" || ev["value"] != "line one\nlin" || ev["cursor"] != 12 {
		t.Fatalf("text_area ctrl-k line = %#v", ev)
	}
	if ev := poll("\x1ba"); ev == nil || ev["type"] != "cursor" || ev["selection_start"] != 0 || ev["cursor"] != 12 {
		t.Fatalf("text_area alt-a select all = %#v", ev)
	}
	if ev := poll("\x0b"); ev == nil || ev["type"] != "change" || ev["value"] != "" {
		t.Fatalf("text_area ctrl-k selection = %#v", ev)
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

func TestRTUIModalClickDoesNotStartUnderlyingPanelMove(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	area, _ := rtuiSessionCreateWidget("panel_area")
	if err := rtuiSessionSetWidget(area, map[string]any{
		"x": 1, "y": 1, "width": 40, "height": 10,
		"padding": 1, "spacing": 1,
		"resizable": true, "reorderable": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, area)
	panel, _ := rtuiSessionCreateWidget("panel")
	if err := rtuiSessionSetWidget(panel, map[string]any{
		"title": "Underlying", "flex": 1, "min_height": 4,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(area, panel)

	modal, _ := rtuiSessionCreateWidget("modal")
	if err := rtuiSessionSetWidget(modal, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 5, "title": "Dialog",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, modal)
	check, _ := rtuiSessionCreateWidget("checkbox")
	if err := rtuiSessionSetWidget(check, map[string]any{
		"text": "Include env values", "height": 1, "expand": false,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(modal, check)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	geom := func(id int) (int, int, int, int) {
		g, _ := rtuiSessionGetWidget(id)
		x, _ := g["allocated_x"].(int)
		y, _ := g["allocated_y"].(int)
		w, _ := g["allocated_width"].(int)
		h, _ := g["allocated_height"].(int)
		return x, y, w, h
	}
	_, py, _, _ := geom(panel)
	cx, cy, _, _ := geom(check)
	if cy != py {
		t.Fatalf("test layout did not align checkbox row %d with underlying panel title row %d", cy, py)
	}
	clickCol := cx + 2
	fake.feedInput("\x1b[<0;" + fmt.Sprint(clickCol) + ";" + fmt.Sprint(cy) + "M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["widget"] != check || ev["checked"] != true {
		t.Fatalf("modal checkbox click = %#v, %v; want change for checkbox %d", ev, err, check)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(clickCol) + ";" + fmt.Sprint(cy) + "m")
	_, _ = rtuiSessionPoll(20)

	// The same coordinate hits the underlying panel title once the modal is
	// hidden, proving the checkbox click had overlapped a panel-move target.
	if err := rtuiSessionSetWidget(modal, map[string]any{"hidden": true}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(clickCol) + ";" + fmt.Sprint(cy) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" || ev["widget"] != area {
		t.Fatalf("underlying panel title click = %#v, %v; want move_start for area %d", ev, err, area)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(clickCol) + ";" + fmt.Sprint(cy) + "m")
	_, _ = rtuiSessionPoll(20)
}

func TestRTUILogViewSyntaxTabsAlign(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 6)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	lv, _ := rtuiSessionCreateWidget("log_view")
	if err := rtuiSessionSetWidget(lv, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 3,
		"items": []any{"\tX", "1234567\tY"},
		"syntax": map[string]any{
			"filetype": "test",
			"rules":    []any{map[string]any{"statement": "X|Y"}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, lv)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	err := rtuiWithSession(func(s *rtuiSession) error {
		if got := s.renderer.displayed.cellAt(8, 0).glyph; got != "X" {
			return fmt.Errorf("tabbed X at col 8 = %q, want X", got)
		}
		if got := s.renderer.displayed.cellAt(1, 0).glyph; got != " " {
			return fmt.Errorf("col 1 after tab = %q, want space", got)
		}
		if got := s.renderer.displayed.cellAt(7, 1).glyph; got != " " {
			return fmt.Errorf("tab stop col 7 = %q, want space", got)
		}
		if got := s.renderer.displayed.cellAt(8, 1).glyph; got != "Y" {
			return fmt.Errorf("tabbed Y at col 8 = %q, want Y", got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRTUITextAreaReadOnlyAndWheel(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	text := "line0\nline1\nline2\nline3\nline4\nline5\nline6\nline7"
	ta, _ := rtuiSessionCreateWidget("text_area")
	if err := rtuiSessionSetWidget(ta, map[string]any{
		"x": 1, "y": 1, "width": 30, "height": 4,
		"text": text, "read_only": true, "syntax": map[string]any{
			"filetype": "test",
			"rules":    []any{map[string]any{"statement": "line[0-9]"}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, ta)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	state, _ := rtuiSessionGetWidget(ta)
	if state["read_only"] != true {
		t.Fatalf("read_only metadata = %#v", state)
	}
	if err := rtuiSessionSetWidget(ta, map[string]any{"cursor": 0}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	// Printable and editing keys must not modify the read-only document.
	for _, seq := range []string{"x", "\r", "\x7f", "\x1b[3~", "\x1b[200~PASTED\x1b[201~"} {
		fake.feedInput(seq)
		ev, err := rtuiSessionPoll(20)
		if err != nil {
			t.Fatal(err)
		}
		if ev != nil && ev["type"] == "change" {
			t.Fatalf("read-only text_area emitted change for %q: %#v", seq, ev)
		}
	}
	state, _ = rtuiSessionGetWidget(ta)
	if state["text"] != text {
		t.Fatalf("read-only text changed to %q", state["text"])
	}
	// Select all, then wheel-scroll; the viewport moves without losing selection.
	fake.feedInput("\x1ba")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "cursor" || ev["selection_start"] != 0 || ev["cursor"] != len([]rune(text)) {
		t.Fatalf("read-only select all = %#v, %v", ev, err)
	}
	beforeScroll, _ := state["scroll"].(int)
	fake.feedInput("\x1b[<64;2;2M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "scroll" || ev["widget"] != ta {
		t.Fatalf("read-only wheel scroll = %#v, %v", ev, err)
	}
	state, _ = rtuiSessionGetWidget(ta)
	if sc, _ := state["scroll"].(int); sc == beforeScroll || sc < 0 {
		t.Fatalf("read-only wheel did not scroll: before=%d after=%v", beforeScroll, state["scroll"])
	}
	if state["selection_start"] != 0 || state["selection_text"] != text || state["cursor"] != len([]rune(text)) {
		t.Fatalf("wheel scroll lost selection: %#v", state)
	}
	if state["text"] != text {
		t.Fatalf("read-only text changed after wheel to %q", state["text"])
	}
}

func TestRTUIReadOnlyInputBlocksPaste(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 6)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	in, _ := rtuiSessionCreateWidget("input")
	if err := rtuiSessionSetWidget(in, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 1,
		"text": "abc", "read_only": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, in)
	if ok, err := rtuiSessionFocus(in); err != nil || !ok {
		t.Fatalf("focus input = %v, %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	for _, seq := range []string{"x", "\x7f", "\x1b[200~PASTE\x1b[201~", "\x1b[200~Z\nQ\x1b[201~"} {
		fake.feedInput(seq)
		ev, err := rtuiSessionPoll(30)
		if err != nil {
			t.Fatal(err)
		}
		if ev != nil && ev["type"] == "change" {
			t.Fatalf("read-only input emitted change for %q: %#v", seq, ev)
		}
	}
	state, _ := rtuiSessionGetWidget(in)
	if state["text"] != "abc" {
		t.Fatalf("read-only input text = %q, want abc", state["text"])
	}
}

func TestRTUISyntaxBackgroundInheritanceAndOverride(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(20, 4)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	if err := rtuiSessionThemeSet(map[string]any{
		"styles": map[string]any{
			"base":    map[string]any{"fg": int(rtuiColorIndexed(7)), "bg": int(rtuiColorIndexed(0))},
			"input":   map[string]any{"fg": int(rtuiColorIndexed(7)), "bg": int(rtuiColorIndexed(4))},
			"warning": map[string]any{"fg": int(rtuiColorIndexed(3))},
			"error":   map[string]any{"fg": int(rtuiColorIndexed(1)), "bg": int(rtuiColorIndexed(5))},
		},
	}); err != nil {
		t.Fatal(err)
	}
	ta, _ := rtuiSessionCreateWidget("text_area")
	if err := rtuiSessionSetWidget(ta, map[string]any{
		"x": 1, "y": 1, "width": 18, "height": 2,
		"text": "TOKEN BAD x", "read_only": true,
		"syntax": map[string]any{
			"filetype": "test",
			"roles":    map[string]any{"warn": "warning", "bad": "error"},
			"rules": []any{
				map[string]any{"warn": "TOKEN"},
				map[string]any{"bad": "BAD"},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, ta)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	err := rtuiWithSession(func(s *rtuiSession) error {
		inputBG := rtuiColorIndexed(4)
		baseBG := rtuiColorIndexed(0)
		overrideBG := rtuiColorIndexed(5)
		c := s.renderer.displayed.cellAt(0, 0)
		if c.bg != inputBG {
			return fmt.Errorf("syntax token bg = %v, want input bg %v (base %v)", c.bg, inputBG, baseBG)
		}
		if c.fg != rtuiColorIndexed(3) {
			return fmt.Errorf("syntax token fg = %v, want warning fg", c.fg)
		}
		if c := s.renderer.displayed.cellAt(5, 0); c.glyph != " " || c.bg != inputBG {
			return fmt.Errorf("plain space cell = %+v, want input bg %v", c, inputBG)
		}
		if c := s.renderer.displayed.cellAt(6, 0); c.bg != overrideBG || c.fg != rtuiColorIndexed(1) {
			return fmt.Errorf("explicit background token cell = %+v, want bg %v fg %v", c, overrideBG, rtuiColorIndexed(1))
		}
		if c := s.renderer.displayed.cellAt(9, 0); c.glyph != " " || c.bg != inputBG {
			return fmt.Errorf("space after explicit token = %+v, want input bg %v", c, inputBG)
		}
		if c := s.renderer.displayed.cellAt(10, 0); c.glyph != "x" || c.bg != inputBG {
			return fmt.Errorf("plain trailing text = %+v, want input bg %v", c, inputBG)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRTUILogViewClickDoesNotScroll(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	items := []any{}
	for i := 0; i < 20; i++ {
		items = append(items, fmt.Sprintf("row%02d", i))
	}
	lv, _ := rtuiSessionCreateWidget("log_view")
	if err := rtuiSessionSetWidget(lv, map[string]any{
		"x": 1, "y": 1, "width": 30, "height": 4,
		"items": items, "follow": false, "scroll": 5,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, lv)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	for _, row := range []int{1, 3} {
		fake.feedInput(fmt.Sprintf("\x1b[<0;5;%dM", row))
		ev, err := rtuiSessionPoll(50)
		if err != nil {
			t.Fatal(err)
		}
		if ev != nil && ev["type"] == "scroll" {
			t.Fatalf("log_view left click at row %d emitted scroll: %#v", row, ev)
		}
		fake.feedInput(fmt.Sprintf("\x1b[<0;5;%dm", row))
		_, _ = rtuiSessionPoll(20)
	}
	state, _ := rtuiSessionGetWidget(lv)
	if state["scroll"] != 5 {
		t.Fatalf("log_view scroll after clicks = %v, want 5", state["scroll"])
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

func TestRTUILayoutFlexPercentAndLabelWrap(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	row, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(row, map[string]any{
		"x": 1, "y": 1, "width": 40, "height": 4,
		"layout": "horizontal", "spacing": 0,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, row)
	a, _ := rtuiSessionCreateWidget("label")
	b, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(a, map[string]any{"text": "A", "flex": 2, "max_width": 20, "height": 1})
	rtuiSessionSetWidget(b, map[string]any{"text": "B", "flex": 1, "height": 1, "width_pct": 50})
	rtuiSessionAddWidget(row, a)
	rtuiSessionAddWidget(row, b)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	ga, _ := rtuiSessionGetWidget(a)
	gb, _ := rtuiSessionGetWidget(b)
	if w, _ := ga["allocated_width"].(int); w != 20 {
		t.Fatalf("flex/max_width allocated = %d, want 20", w)
	}
	if w, _ := gb["allocated_width"].(int); w != 13 {
		t.Fatalf("flex remaining allocated = %d, want 13", w)
	}

	lines := rtuiWrapLabelLines("alpha beta gamma", 10)
	if len(lines) < 2 {
		t.Fatalf("wrap lines = %#v", lines)
	}
	for _, line := range lines {
		if line.width > 10 {
			t.Fatalf("wrapped line too wide: %#v", line)
		}
	}
	if got := rtuiEllipsisText("abcdef", 4); got != "abc…" {
		t.Fatalf("ellipsis = %q", got)
	}
	label, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(label, map[string]any{
		"x": 1, "y": 6, "width": 10, "height": 2,
		"text": "alpha beta gamma", "wrap": true, "ellipsis": true,
	})
	rtuiSessionAddWidget(0, label)
	fake.writes = nil
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if out := strings.Join(fake.writes, ""); !strings.Contains(out, "alpha") || !strings.Contains(out, "beta") {
		t.Fatalf("wrapped label output = %q", out)
	}
}

func TestRTUIInputUndoClipboardMaskAndDrag(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	in, _ := rtuiSessionCreateWidget("input")
	if err := rtuiSessionSetWidget(in, map[string]any{"x": 1, "y": 1, "width": 12, "height": 1, "text": "abc"}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, in)
	if ok, err := rtuiSessionFocus(in); err != nil || !ok {
		t.Fatalf("focus input: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("d")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["value"] != "abcd" {
		t.Fatalf("input append = %#v, %v", ev, err)
	}
	fake.feedInput("\x1a")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["value"] != "abc" {
		t.Fatalf("input undo = %#v, %v", ev, err)
	}
	fake.feedInput("\x19")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["value"] != "abcd" {
		t.Fatalf("input redo = %#v, %v", ev, err)
	}
	fake.feedInput("\x1ba")
	_, _ = rtuiSessionPoll(100)
	if g, _ := rtuiSessionGetWidget(in); g["selection_start"] != 0 || g["selection_text"] != "abcd" {
		t.Fatalf("input selection introspection = %#v", g)
	}
	fake.feedInput("\x03")
	_, _ = rtuiSessionPoll(100)
	if clip, err := rtuiSessionClipboardGet(); err != nil || clip != "abcd" {
		t.Fatalf("clipboard copy = %q, %v", clip, err)
	}
	if out := strings.Join(fake.writes, ""); !strings.Contains(out, "\x1b]52;c;") {
		t.Fatalf("clipboard did not emit OSC52: %q", out)
	}
	fake.feedInput("\x18")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["value"] != "" {
		t.Fatalf("input cut = %#v, %v", ev, err)
	}
	fake.feedInput("\x16")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["value"] != "abcd" {
		t.Fatalf("input paste = %#v, %v", ev, err)
	}

	if err := rtuiSessionSetWidget(in, map[string]any{"text": "secret", "masked": true}); err != nil {
		t.Fatal(err)
	}
	fake.writes = nil
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	if strings.Contains(out, "secret") || !strings.Contains(out, "•") {
		t.Fatalf("masked input rendered = %q", out)
	}
	fake.feedInput("\x1ba")
	_, _ = rtuiSessionPoll(100)
	if g, _ := rtuiSessionGetWidget(in); g["selection_text"] != "" {
		t.Fatalf("masked input exposed selection_text: %#v", g["selection_text"])
	}
	fake.feedInput("\x03")
	_, _ = rtuiSessionPoll(100)
	if clip, _ := rtuiSessionClipboardGet(); clip == "secret" {
		t.Fatalf("masked input leaked plaintext to clipboard: %q", clip)
	}
	fake.feedInput("\x18")
	_, _ = rtuiSessionPoll(100)
	if g, _ := rtuiSessionGetWidget(in); fmt.Sprint(g["text"]) != "secret" {
		t.Fatalf("masked input cut changed text: %#v", g["text"])
	}

	if err := rtuiSessionSetWidget(in, map[string]any{"text": "hello", "masked": false}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if _, err := rtuiSessionFocus(in); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[<0;1;1M")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<32;4;1M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "cursor" {
		t.Fatalf("drag move event = %#v, %v", ev, err)
	}
	if start, _ := ev["selection_start"].(int); start != 0 {
		t.Fatalf("drag selection_start = %#v", ev)
	}
	fake.feedInput("\x1b[<0;4;1m")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x03")
	_, _ = rtuiSessionPoll(100)
	if clip, _ := rtuiSessionClipboardGet(); clip != "hel" {
		t.Fatalf("drag selection clipboard = %q, want hel", clip)
	}
}

func TestRTUITableScrollColumnsMultiSelectAndCopy(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	table, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 8, "height": 4,
		"headers":       []any{"A", "B", "C"},
		"rows":          []any{[]any{"one", "two", "three"}, []any{"four", "five", "six"}},
		"column_widths": []any{8, 8, 8},
		"hscroll":       true, "multi_select": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	if ok, err := rtuiSessionFocus(table); err != nil || !ok {
		t.Fatalf("focus table: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[C")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "scroll" {
		t.Fatalf("table horizontal scroll = %#v, %v", ev, err)
	}
	got, _ := rtuiSessionGetWidget(table)
	if sx, _ := got["scroll_x"].(int); sx <= 0 {
		t.Fatalf("table scroll_x = %#v", got["scroll_x"])
	}
	fake.feedInput("\x03")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "copy" {
		t.Fatalf("table copy = %#v, %v", ev, err)
	}
	if clip, _ := rtuiSessionClipboardGet(); !strings.Contains(clip, "one\ttwo\tthree") {
		t.Fatalf("table clipboard = %q", clip)
	}
}

func TestRTUITableHeaderClipsToColumnWidth(t *testing.T) {
	line := rtuiTableLine([]any{"NAME", "IMAGE", "STATE"}, []int{3, 4, 5})
	want := "NA… │ IMA… │ STATE"
	if line != want {
		t.Fatalf("clipped header = %q, want %q", line, want)
	}
	// Separator positions must match a data row rendered with the same widths.
	row := rtuiTableLine([]any{"ma…", "ma…", "exited"}, []int{3, 4, 5})
	if strings.Count(line, "│") != strings.Count(row, "│") {
		t.Fatalf("separator count mismatch: %q vs %q", line, row)
	}
	if ai, bi := strings.Index(line, "│"), strings.Index(row, "│"); ai != bi {
		t.Fatalf("first separator mismatch: %q vs %q", line, row)
	}
	if ai, bi := strings.LastIndex(line, "│"), strings.LastIndex(row, "│"); ai != bi {
		t.Fatalf("last separator mismatch: %q vs %q", line, row)
	}
}

func TestRTUITableScrolledMouseSelectionAndViewport(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	table, _ := rtuiSessionCreateWidget("table")
	rows := []any{}
	for i := 0; i < 20; i++ {
		rows = append(rows, []any{fmt.Sprintf("r%02d", i), fmt.Sprintf("%d", i)})
	}
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 3, "width": 30, "height": 6,
		"headers": []any{"A", "B"}, "rows": rows,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	if ok, err := rtuiSessionFocus(table); err != nil || !ok {
		t.Fatalf("focus table: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	// Move to the last row; viewport should scroll to keep it visible.
	fake.feedInput("\x1b[F")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 19 {
		t.Fatalf("table end key = %#v, %v", ev, err)
	}
	g, _ := rtuiSessionGetWidget(table)
	if g["selected"] != 19 || g["scroll"] != 15 {
		t.Fatalf("table after end = selected %v scroll %v, want 19/15", g["selected"], g["scroll"])
	}
	// Click the top visible body row (index 15) while scrolled.
	fake.feedInput("\x1b[<0;5;4M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 15 {
		t.Fatalf("scrolled table click = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(table)
	if g["selected"] != 15 || g["scroll"] != 15 {
		t.Fatalf("clicked table moved viewport: selected %v scroll %v", g["selected"], g["scroll"])
	}
	// Repeated programmatic selected update with same value must not reset scroll.
	if err := rtuiSessionSetWidget(table, map[string]any{"selected": 15}); err != nil {
		t.Fatal(err)
	}
	g, _ = rtuiSessionGetWidget(table)
	if g["scroll"] != 15 {
		t.Fatalf("same selected reset scroll: %v", g["scroll"])
	}
	// Changing selected programmatically ensures visibility when far away.
	if err := rtuiSessionSetWidget(table, map[string]any{"selected": 2}); err != nil {
		t.Fatal(err)
	}
	g, _ = rtuiSessionGetWidget(table)
	if g["selected"] != 2 || g["scroll"] != 2 {
		t.Fatalf("programmatic selection visibility = selected %v scroll %v", g["selected"], g["scroll"])
	}
}

func TestRTUIFileSelectorMouseWheel(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(32, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt", "c.txt", "d.txt", "e.txt", "f.txt", "g.txt", "h.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fs, _ := rtuiSessionCreateWidget("file_selector")
	if err := rtuiSessionSetWidget(fs, map[string]any{
		"x": 2, "y": 2, "width": 16, "height": 4, "path": dir,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, fs)
	if ok, err := rtuiSessionFocus(fs); err != nil || !ok {
		t.Fatalf("focus file selector: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[<65;3;3M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["widget"] != fs || ev["index"] != 3 {
		t.Fatalf("file selector wheel down = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<64;3;3M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["widget"] != fs || ev["index"] != 0 {
		t.Fatalf("file selector wheel up = %#v, %v", ev, err)
	}
	for i := 0; i < 4; i++ {
		fake.feedInput("\x1b[<65;3;3M")
		_, err = rtuiSessionPoll(100)
		if err != nil {
			t.Fatalf("file selector wheel repeat %d: %v", i, err)
		}
	}
	if g, _ := rtuiSessionGetWidget(fs); g["selected"] != 8 {
		t.Fatalf("file selector wheel clamped selection = %#v", g["selected"])
	}
}

func TestRTUIFileSelectorMouseNavigationAndScroll(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "alpha", "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "alpha", "inside.txt"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 12; i++ {
		name := fmt.Sprintf("f%02d.txt", i)
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fs, _ := rtuiSessionCreateWidget("file_selector")
	rtuiSessionSetWidget(fs, map[string]any{
		"x": 2, "y": 2, "width": 20, "height": 4, "path": root,
	})
	rtuiSessionAddWidget(0, fs)
	if ok, err := rtuiSessionFocus(fs); err != nil || !ok {
		t.Fatalf("focus file selector: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	// Items: .. / alpha/ / nested? no, nested is inside alpha. Visible rows start y=2 -> SGR row 3.
	// Single click on alpha/ (row index 1 -> SGR row 4) navigates.
	fake.feedInput("\x1b[<0;5;3M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "navigate" || ev["path"] != filepath.Join(root, "alpha") {
		t.Fatalf("directory click navigate = %#v, %v", ev, err)
	}
	// Complete release and ignore immediate duplicate press (double-click guard).
	fake.feedInput("\x1b[<0;5;3m")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<0;5;3M")
	_, _ = rtuiSessionPoll(100)
	g, _ := rtuiSessionGetWidget(fs)
	if g["path"] != filepath.Join(root, "alpha") {
		t.Fatalf("duplicate directory click changed path: %#v", g)
	}
	time.Sleep(500 * time.Millisecond)
	// Click inside.txt (index 2 in alpha: .., nested/, inside.txt -> SGR row 4): single click selects, second press activates.
	fake.feedInput("\x1b[<0;5;4m")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<0;5;4M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["value"] != "inside.txt" {
		t.Fatalf("file click select = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;5;4m")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<0;5;4M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "activate" || ev["value"] != filepath.Join(root, "alpha", "inside.txt") {
		t.Fatalf("file double click activate = %#v, %v", ev, err)
	}
	// Return to root and test scroll stability: scroll via selection, then click top visible row.
	rtuiSessionSetWidget(fs, map[string]any{"path": root})
	memberItems, _ := rtuiSessionGetWidget(fs)
	items, _ := memberItems["items"].([]any)
	if len(items) < 10 {
		t.Fatalf("root items = %#v", items)
	}
	for i := 0; i < 10; i++ {
		fake.feedInput("\x1b[B")
		if _, err := rtuiSessionPoll(100); err != nil {
			t.Fatal(err)
		}
	}
	g, _ = rtuiSessionGetWidget(fs)
	if g["selected"] != 10 || g["scroll"] != 7 {
		t.Fatalf("scrolled selection = selected %v scroll %v, want 10/7", g["selected"], g["scroll"])
	}
	// Top visible row is index 7 (SGR row 2 with current offset 7).
	fake.feedInput("\x1b[<0;5;2M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 7 || ev["value"] != items[7] {
		t.Fatalf("scrolled row click = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(fs)
	if g["selected"] != 7 || g["scroll"] != 7 {
		t.Fatalf("mouse click moved scroll: selected %v scroll %v", g["selected"], g["scroll"])
	}
}

func TestRTUITableHScrollClipAndEllipsis(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	left, _ := rtuiSessionCreateWidget("label")
	if err := rtuiSessionSetWidget(left, map[string]any{
		"x": 1, "y": 2, "width": 8, "height": 1, "text": "LEFTROW2",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, left)
	table, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 10, "y": 1, "width": 6, "height": 4,
		"headers": []any{"H"}, "rows": []any{[]any{"ABCDEFGHIJKLMNOP"}},
		"column_widths": []any{16}, "hscroll": true, "scroll_x": 8,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	lg, _ := rtuiSessionGetWidget(left)
	lx, _ := lg["allocated_x"].(int)
	ly, _ := lg["allocated_y"].(int)
	expectedLeft := []rune("LEFTROW2")
	for i, want := range expectedLeft {
		cell := rtuiDesiredTestCell(lx-1+i, ly-1)
		if cell.glyph != string(want) {
			t.Fatalf("left panel cell %d after hscroll = %q, want %q", i, cell.glyph, string(want))
		}
	}
	tg, _ := rtuiSessionGetWidget(table)
	tx, _ := tg["allocated_x"].(int)
	ty, _ := tg["allocated_y"].(int)
	if sx, _ := tg["scroll_x"].(int); sx != 8 {
		t.Fatalf("table scroll_x = %d, want 8", sx)
	}
	expectedVisible := []rune("IJKLMN")
	for i, want := range expectedVisible {
		cell := rtuiDesiredTestCell(tx-1+i, ty)
		if cell.glyph != string(want) {
			t.Fatalf("scrolled hscroll cell %d = %q, want %q", i, cell.glyph, string(want))
		}
	}
}

func TestRTUISliderSpinnerKeysTerminalAndMarkdownTable(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	slider, _ := rtuiSessionCreateWidget("slider")
	if err := rtuiSessionSetWidget(slider, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 1,
		"value": 50, "min": 0, "max": 100, "step": 10,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, slider)
	if ok, err := rtuiSessionFocus(slider); err != nil || !ok {
		t.Fatalf("focus slider: %v %v", ok, err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[C")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["value"] != float64(60) {
		t.Fatalf("slider right = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[F")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["value"] != float64(100) {
		t.Fatalf("slider end = %#v", ev)
	}
	spinner, _ := rtuiSessionCreateWidget("spinner")
	rtuiSessionSetWidget(spinner, map[string]any{
		"x": 1, "y": 3, "width": 3, "height": 1,
		"items": []any{"A", "B"}, "interval_ms": 0, "selected": 1,
	})
	rtuiSessionAddWidget(0, spinner)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	if !strings.Contains(out, "B") || !strings.Contains(out, "◆") {
		t.Fatalf("slider/spinner render = %q", out)
	}

	if err := rtuiSessionBindKey("char:x", "my_action"); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("x")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "action" || ev["action"] != "my_action" {
		t.Fatalf("key binding = %#v, %v", ev, err)
	}
	if err := rtuiSessionUnbindKey("char:x"); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("x")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "key" {
		t.Fatalf("key unbind = %#v", ev)
	}

	fake.writes = nil
	if err := rtuiSessionSetTitle("Test Title"); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionNotify("Hello", "World"); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionClipboardSet("clipboard"); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSetSynchronizedOutput(true); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSetWidget(slider, map[string]any{"value": 20}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out = strings.Join(fake.writes, "")
	for _, want := range []string{"\x1b]0;Test Title\x07", "\x1b]9;Hello: World\x07", "\x1b]52;c;", "\x1b[?2026h", "\x1b[?2026l"} {
		if !strings.Contains(out, want) {
			t.Fatalf("terminal integration missing %q: %q", want, out)
		}
	}

	mdLines := rtuiMarkdownLines("| A | B |\n|---|---|\n| 1 | 2 |", 30)
	plain := ""
	for _, line := range mdLines {
		for _, sp := range line.Spans {
			plain += sp.Text
		}
		plain += "\n"
	}
	for _, want := range []string{"A", "B", "1", "2", "┼"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("markdown table missing %q in %q", want, plain)
		}
	}
}

func TestRTUISplitterOptInDragAndRuntimeOptOut(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	split, _ := rtuiSessionCreateWidget("splitter")
	if err := rtuiSessionSetWidget(split, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 4,
		"orientation": "horizontal",
		"ratios":      []any{1.0, 3.0},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, split)
	left, _ := rtuiSessionCreateWidget("panel")
	right, _ := rtuiSessionCreateWidget("panel")
	rtuiSessionSetWidget(left, map[string]any{"min_width": 4})
	rtuiSessionSetWidget(right, map[string]any{"min_width": 4})
	rtuiSessionAddWidget(split, left)
	rtuiSessionAddWidget(split, right)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	gl, _ := rtuiSessionGetWidget(left)
	gr, _ := rtuiSessionGetWidget(right)
	lw0, _ := gl["allocated_width"].(int)
	rw0, _ := gr["allocated_width"].(int)
	if lw0 <= 0 || rw0 <= 0 || lw0+rw0 != 19 {
		t.Fatalf("initial split widths = %d,%d", lw0, rw0)
	}

	// Non-resizable splitter: dragging its divider does nothing.
	divCol := gl["allocated_x"].(int) + lw0
	if err := rtuiSessionSetWidget(split, map[string]any{"resizable": true, "linked": true}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(divCol) + ";1M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_start" {
		t.Fatalf("resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(divCol+2) + ";1M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize" {
		t.Fatalf("resize move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(divCol+2) + ";1m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_end" {
		t.Fatalf("resize_end = %#v, %v", ev, err)
	}
	gl, _ = rtuiSessionGetWidget(left)
	lw1, _ := gl["allocated_width"].(int)
	if lw1 <= lw0 {
		t.Fatalf("left pane did not grow: %d -> %d", lw0, lw1)
	}
	// Runtime opt-out keeps geometry and prevents further resize drags.
	if err := rtuiSessionSetWidget(split, map[string]any{"resizable": false}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	gl, _ = rtuiSessionGetWidget(left)
	if w, _ := gl["allocated_width"].(int); w != lw1 {
		t.Fatalf("opt-out changed geometry: %d -> %d", lw1, w)
	}
	// Re-enable without jumping geometry.
	if err := rtuiSessionSetWidget(split, map[string]any{"resizable": true}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	gl, _ = rtuiSessionGetWidget(left)
	if w, _ := gl["allocated_width"].(int); w != lw1 {
		t.Fatalf("re-enable jumped geometry: %d -> %d", lw1, w)
	}
}

func TestRTUIPanelEdgeResizeWithoutDivider(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	row, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(row, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 4,
		"layout": "horizontal", "spacing": 1, "resizable": true, "linked": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, row)
	left, _ := rtuiSessionCreateWidget("label")
	right, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(left, map[string]any{"text": "L", "flex": 1, "min_width": 4, "height": 4})
	rtuiSessionSetWidget(right, map[string]any{"text": "R", "flex": 3, "min_width": 4, "height": 4})
	rtuiSessionAddWidget(row, left)
	rtuiSessionAddWidget(row, right)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	gl, _ := rtuiSessionGetWidget(left)
	gr, _ := rtuiSessionGetWidget(right)
	lx, _ := gl["allocated_x"].(int)
	lw, _ := gl["allocated_width"].(int)
	ly, _ := gl["allocated_y"].(int)
	if lw <= 0 {
		t.Fatalf("left width = %d", lw)
	}
	// Existing container layout must not render divider glyphs into the spacing gap.
	out := strings.Join(fake.writes, "")
	if strings.Contains(out, "│") {
		t.Fatalf("non-splitter edge resize drew divider glyph: %q", out)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(lx+lw-1) + ";" + fmt.Sprint(ly) + "M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_start" || ev["widget"] != row {
		t.Fatalf("edge resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(lx+lw+1) + ";" + fmt.Sprint(ly) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize" {
		t.Fatalf("edge resize move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(lx+lw+1) + ";" + fmt.Sprint(ly) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_end" {
		t.Fatalf("edge resize_end = %#v, %v", ev, err)
	}
	gl, _ = rtuiSessionGetWidget(left)
	gr, _ = rtuiSessionGetWidget(right)
	if nw, _ := gl["allocated_width"].(int); nw != lw+2 {
		t.Fatalf("left width after edge drag = %d, want %d", nw, lw+2)
	}
	if rw, _ := gr["allocated_width"].(int); rw <= 0 {
		t.Fatalf("right width after edge drag = %d", rw)
	}
}

func TestRTUIPanelReorderByTitleAndModifier(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	row, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(row, map[string]any{
		"x": 1, "y": 1, "width": 30, "height": 6,
		"layout": "horizontal", "spacing": 1,
		"reorderable": true, "move_modifier": "alt",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, row)
	alpha, _ := rtuiSessionCreateWidget("panel")
	beta, _ := rtuiSessionCreateWidget("panel")
	rtuiSessionSetWidget(alpha, map[string]any{"title": "Alpha", "flex": 1})
	rtuiSessionSetWidget(beta, map[string]any{"title": "Beta", "flex": 1})
	rtuiSessionAddWidget(row, alpha)
	rtuiSessionAddWidget(row, beta)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	ga, _ := rtuiSessionGetWidget(alpha)
	gb, _ := rtuiSessionGetWidget(beta)
	ax, _ := ga["allocated_x"].(int)
	ay, _ := ga["allocated_y"].(int)
	aw, _ := ga["allocated_width"].(int)
	bx, _ := gb["allocated_x"].(int)
	bw, _ := gb["allocated_width"].(int)
	// Drag Alpha by its title bar past Beta's far-right edge.
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+2) + ";" + fmt.Sprint(ay) + "M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(bx+bw-1) + ";" + fmt.Sprint(ay) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move" {
		t.Fatalf("move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(bx+bw-1) + ";" + fmt.Sprint(ay) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true {
		t.Fatalf("move_end = %#v, %v", ev, err)
	}
	ga, _ = rtuiSessionGetWidget(alpha)
	gb, _ = rtuiSessionGetWidget(beta)
	newA, _ := ga["allocated_x"].(int)
	newB, _ := gb["allocated_x"].(int)
	if newA <= newB {
		t.Fatalf("Alpha was not reordered after Beta: alpha x=%d beta x=%d", newA, newB)
	}
	if newB != ax {
		t.Fatalf("Beta did not move to first slot: beta x=%d want %d", newB, ax)
	}
	// Modifier drag (Alt) also starts moves. Reset order first via title drag back.
	ax, _ = ga["allocated_x"].(int)
	_ = aw
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+2) + ";" + fmt.Sprint(ay) + "M")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<32;1;" + fmt.Sprint(ay) + "M")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<0;1;" + fmt.Sprint(ay) + "m")
	_, _ = rtuiSessionPoll(100)
	ga, _ = rtuiSessionGetWidget(alpha)
	gb, _ = rtuiSessionGetWidget(beta)
	ax, _ = ga["allocated_x"].(int)
	ay, _ = ga["allocated_y"].(int)
	aw, _ = ga["allocated_width"].(int)
	bx, _ = gb["allocated_x"].(int)
	bw, _ = gb["allocated_width"].(int)
	// Alt+press inside Alpha panel body starts move.
	fake.feedInput("\x1b[<8;" + fmt.Sprint(ax+3) + ";" + fmt.Sprint(ay+2) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("modifier move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<40;" + fmt.Sprint(bx+bw-1) + ";" + fmt.Sprint(ay+2) + "M")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<8;" + fmt.Sprint(bx+bw-1) + ";" + fmt.Sprint(ay+2) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true {
		t.Fatalf("modifier move_end = %#v, %v", ev, err)
	}
}

func TestRTUIPanelReorderVisualFeedback(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	if err := rtuiSessionThemeSet(map[string]any{
		"color_mode": "truecolor",
		"styles": map[string]any{
			"dragging":    map[string]any{"fg": int(rtuiColorRGB(11, 22, 33)), "bg": int(rtuiColorRGB(44, 55, 66)), "bold": true},
			"drop_target": map[string]any{"fg": int(rtuiColorRGB(77, 88, 99)), "bg": int(rtuiColorRGB(111, 122, 133)), "bold": true},
		},
	}); err != nil {
		t.Fatal(err)
	}
	dragColor := "38;2;11;22;33;48;2;44;55;66"
	dropColor := "38;2;77;88;99;48;2;111;122;133"
	row, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(row, map[string]any{
		"x": 1, "y": 1, "width": 30, "height": 6,
		"layout": "horizontal", "spacing": 1,
		"reorderable": true, "move_modifier": "alt",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, row)
	alpha, _ := rtuiSessionCreateWidget("panel")
	beta, _ := rtuiSessionCreateWidget("panel")
	rtuiSessionSetWidget(alpha, map[string]any{"title": "Alpha", "flex": 1})
	rtuiSessionSetWidget(beta, map[string]any{"title": "Beta", "flex": 1})
	rtuiSessionAddWidget(row, alpha)
	rtuiSessionAddWidget(row, beta)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	ga, _ := rtuiSessionGetWidget(alpha)
	gb, _ := rtuiSessionGetWidget(beta)
	ax, _ := ga["allocated_x"].(int)
	ay, _ := ga["allocated_y"].(int)
	bx, _ := gb["allocated_x"].(int)

	fake.writes = nil
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+2) + ";" + fmt.Sprint(ay) + "M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("move_start = %#v, %v", ev, err)
	}
	out := strings.Join(fake.writes, "")
	if !strings.Contains(out, "┏") || !strings.Contains(out, dragColor) {
		t.Fatalf("pickup feedback missing heavy border/dragging style: %q", out)
	}

	fake.writes = nil
	fake.feedInput("\x1b[<32;" + fmt.Sprint(bx+1) + ";" + fmt.Sprint(ay) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move" {
		t.Fatalf("move = %#v, %v", ev, err)
	}
	out = strings.Join(fake.writes, "")
	if !strings.Contains(out, dropColor) {
		t.Fatalf("target fill feedback missing drop_target style: %q", out)
	}

	fake.writes = nil
	fake.feedInput("\x1b[<0;" + fmt.Sprint(bx+1) + ";" + fmt.Sprint(ay) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] == true {
		t.Fatalf("left-side move_end = %#v, %v", ev, err)
	}
	out = strings.Join(fake.writes, "")
	if strings.Contains(out, dragColor) || strings.Contains(out, dropColor) || strings.Contains(out, "┏") || strings.Contains(out, "╔") {
		t.Fatalf("feedback remained after release: %q", out)
	}

	// Press and release without moving: pickup appears, then clears even though
	// the order did not change.
	ga, _ = rtuiSessionGetWidget(alpha)
	ax, _ = ga["allocated_x"].(int)
	ay, _ = ga["allocated_y"].(int)
	fake.writes = nil
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+2) + ";" + fmt.Sprint(ay) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("click move_start = %#v, %v", ev, err)
	}
	out = strings.Join(fake.writes, "")
	if !strings.Contains(out, dragColor) {
		t.Fatalf("click pickup feedback missing: %q", out)
	}
	fake.writes = nil
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+2) + ";" + fmt.Sprint(ay) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] == true {
		t.Fatalf("click move_end = %#v, %v", ev, err)
	}
	out = strings.Join(fake.writes, "")
	if strings.Contains(out, dragColor) || strings.Contains(out, dropColor) {
		t.Fatalf("click release left feedback active: %q", out)
	}

	// Alt-drag pickup uses the same feedback.
	fake.writes = nil
	fake.feedInput("\x1b[<8;" + fmt.Sprint(ax+3) + ";" + fmt.Sprint(ay+2) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("alt move_start = %#v, %v", ev, err)
	}
	out = strings.Join(fake.writes, "")
	if !strings.Contains(out, "┏") || !strings.Contains(out, dragColor) {
		t.Fatalf("alt pickup feedback missing: %q", out)
	}

	// Disabling reorderable mid-drag cancels the highlight.
	fake.writes = nil
	if err := rtuiSessionSetWidget(row, map[string]any{"reorderable": false}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out = strings.Join(fake.writes, "")
	if strings.Contains(out, dragColor) || strings.Contains(out, dropColor) || strings.Contains(out, "┏") {
		t.Fatalf("runtime reorderable disable left feedback active: %q", out)
	}
}

func TestRTUIPanelMoveAcrossContainersAndEmptyArea(t *testing.T) {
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
			"drop_target": map[string]any{"fg": int(rtuiColorRGB(77, 88, 99)), "bg": int(rtuiColorRGB(111, 122, 133)), "bold": true},
		},
	}); err != nil {
		t.Fatal(err)
	}
	outer, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(outer, map[string]any{
		"x": 1, "y": 1, "width": 40, "height": 14,
		"layout": "vertical", "spacing": 0, "reorderable": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, outer)
	rowA, _ := rtuiSessionCreateWidget("container")
	rtuiSessionSetWidget(rowA, map[string]any{
		"layout": "horizontal", "spacing": 1, "height": 3, "expand": false, "reorderable": true,
	})
	rtuiSessionAddWidget(outer, rowA)
	rowB, _ := rtuiSessionCreateWidget("container")
	rtuiSessionSetWidget(rowB, map[string]any{
		"layout": "horizontal", "spacing": 1, "height": 3, "expand": false, "reorderable": true,
	})
	rtuiSessionAddWidget(outer, rowB)
	a1, _ := rtuiSessionCreateWidget("panel")
	a2, _ := rtuiSessionCreateWidget("panel")
	b1, _ := rtuiSessionCreateWidget("panel")
	b2, _ := rtuiSessionCreateWidget("panel")
	rtuiSessionSetWidget(a1, map[string]any{"title": "A1", "flex": 1})
	rtuiSessionSetWidget(a2, map[string]any{"title": "A2", "flex": 1})
	rtuiSessionSetWidget(b1, map[string]any{"title": "B1", "width": 6, "expand": false})
	rtuiSessionSetWidget(b2, map[string]any{"title": "B2", "flex": 1})
	rtuiSessionAddWidget(rowA, a1)
	rtuiSessionAddWidget(rowA, a2)
	rtuiSessionAddWidget(rowB, b1)
	rtuiSessionAddWidget(rowB, b2)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	pos := func(id int) (int, int) {
		g, _ := rtuiSessionGetWidget(id)
		x, _ := g["allocated_x"].(int)
		y, _ := g["allocated_y"].(int)
		return x, y
	}
	childIDs := func(id int) []int {
		g, _ := rtuiSessionGetWidget(id)
		raw, _ := g["children"].([]any)
		out := make([]int, len(raw))
		for i, v := range raw {
			out[i], _ = v.(int)
		}
		return out
	}
	sameIDs := func(got []int, want ...int) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}
	a1x, a1y := pos(a1)
	b1x, b1y := pos(b1)

	// Drag A1 onto smaller B1's left title area: A1 reparents into rowB
	// before B1 and the target panel shows drop_target double-border feedback.
	fake.feedInput("\x1b[<0;" + fmt.Sprint(a1x+2) + ";" + fmt.Sprint(a1y) + "M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("cross move_start = %#v, %v", ev, err)
	}
	fake.writes = nil
	fake.feedInput("\x1b[<32;" + fmt.Sprint(b1x+2) + ";" + fmt.Sprint(b1y) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move" {
		t.Fatalf("cross move = %#v, %v", ev, err)
	}
	if !strings.Contains(strings.Join(fake.writes, ""), "48;2;111;122;133") {
		t.Fatalf("cross-container target fill feedback missing: %q", strings.Join(fake.writes, ""))
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(b1x+2) + ";" + fmt.Sprint(b1y) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true ||
		ev["widget"] != rowB || ev["from_widget"] != rowA || ev["child"] != a1 {
		t.Fatalf("cross move_end = %#v, %v", ev, err)
	}
	if got := childIDs(rowA); !sameIDs(got, a2) {
		t.Fatalf("rowA children after cross move = %v, want [%d]", got, a2)
	}
	if got := childIDs(rowB); !sameIDs(got, a1, b1, b2) {
		t.Fatalf("rowB children after cross move = %v, want [%d %d %d]", got, a1, b1, b2)
	}
	if got := childIDs(outer); !sameIDs(got, rowA, rowB) {
		t.Fatalf("outer children after row-to-row move = %v", got)
	}

	// Drag A2 into outer container's trailing empty space: append to outer.
	a2x, a2y := pos(a2)
	fake.feedInput("\x1b[<0;" + fmt.Sprint(a2x+2) + ";" + fmt.Sprint(a2y) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("empty-area move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;10;10M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move" {
		t.Fatalf("empty-area move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;10;10m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true ||
		ev["widget"] != outer || ev["from_widget"] != rowA || ev["child"] != a2 {
		t.Fatalf("empty-area move_end = %#v, %v", ev, err)
	}
	if got := childIDs(rowA); len(got) != 0 {
		t.Fatalf("rowA children after moving to empty area = %v, want empty", got)
	}
	if got := childIDs(outer); !sameIDs(got, rowA, rowB, a2) {
		t.Fatalf("outer children after empty-area drop = %v, want [%d %d %d]", got, rowA, rowB, a2)
	}
	g, _ := rtuiSessionGetWidget(a2)
	if g["parent"] != outer {
		t.Fatalf("A2 parent after empty-area drop = %v, want %d", g["parent"], outer)
	}
}

func TestRTUIPanelDropBeforeAfterAndWrap(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 18)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	outer, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(outer, map[string]any{
		"x": 1, "y": 1, "width": 18, "height": 12,
		"layout": "vertical", "spacing": 0, "reorderable": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, outer)
	rowA, _ := rtuiSessionCreateWidget("container")
	rtuiSessionSetWidget(rowA, map[string]any{
		"layout": "horizontal", "spacing": 1, "height": 3, "expand": false, "reorderable": true,
	})
	rtuiSessionAddWidget(outer, rowA)
	rowB, _ := rtuiSessionCreateWidget("container")
	rtuiSessionSetWidget(rowB, map[string]any{
		"layout": "horizontal", "spacing": 1, "height": 3, "expand": false, "reorderable": true,
	})
	rtuiSessionAddWidget(outer, rowB)
	a, _ := rtuiSessionCreateWidget("panel")
	b, _ := rtuiSessionCreateWidget("panel")
	c, _ := rtuiSessionCreateWidget("panel")
	d, _ := rtuiSessionCreateWidget("panel")
	e, _ := rtuiSessionCreateWidget("panel")
	rtuiSessionSetWidget(a, map[string]any{"title": "A", "flex": 1, "min_width": 8})
	rtuiSessionSetWidget(b, map[string]any{"title": "B", "flex": 1, "min_width": 8})
	rtuiSessionSetWidget(c, map[string]any{"title": "C", "flex": 1, "min_width": 8})
	rtuiSessionSetWidget(d, map[string]any{"title": "D", "flex": 1, "min_width": 4})
	rtuiSessionSetWidget(e, map[string]any{"title": "E", "flex": 1, "min_width": 4})
	rtuiSessionAddWidget(rowA, a)
	rtuiSessionAddWidget(rowA, b)
	rtuiSessionAddWidget(rowB, d)
	rtuiSessionAddWidget(rowB, e)
	rtuiSessionAddWidget(rowB, c)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	rect := func(id int) (int, int, int, int) {
		g, _ := rtuiSessionGetWidget(id)
		x, _ := g["allocated_x"].(int)
		y, _ := g["allocated_y"].(int)
		w, _ := g["allocated_width"].(int)
		h, _ := g["allocated_height"].(int)
		return x, y, w, h
	}
	childIDs := func(id int) []int {
		g, _ := rtuiSessionGetWidget(id)
		raw, _ := g["children"].([]any)
		out := make([]int, len(raw))
		for i, v := range raw {
			out[i], _ = v.(int)
		}
		return out
	}
	same := func(got []int, want ...int) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}
	drag := func(child, target int, edgeAfter bool) (map[string]any, map[string]any) {
		cx, cy, cw, _ := rect(child)
		_ = cw
		tx, ty, tw, _ := rect(target)
		tcol := tx + 2
		if edgeAfter {
			tcol = tx + tw - 1
		}
		fake.feedInput("\x1b[<0;" + fmt.Sprint(cx+2) + ";" + fmt.Sprint(cy) + "M")
		start, err := rtuiSessionPoll(100)
		if err != nil || start == nil || start["type"] != "move_start" {
			t.Fatalf("move_start %d -> %d = %#v, %v", child, target, start, err)
		}
		fake.feedInput("\x1b[<32;" + fmt.Sprint(tcol) + ";" + fmt.Sprint(ty) + "M")
		_, _ = rtuiSessionPoll(100)
		fake.feedInput("\x1b[<0;" + fmt.Sprint(tcol) + ";" + fmt.Sprint(ty) + "m")
		end, err := rtuiSessionPoll(100)
		if err != nil || end == nil || end["type"] != "move_end" {
			t.Fatalf("move_end %d -> %d = %#v, %v", child, target, end, err)
		}
		return start, end
	}

	// Dropping onto B's main area inserts A before B; it must not swap.
	_, ev := drag(a, b, false)
	if ev["moved"] == true {
		t.Fatalf("before drop unexpectedly moved: %#v", ev)
	}
	if got := childIDs(rowA); !same(got, a, b) {
		t.Fatalf("rowA after center drop = %v, want [%d %d]", got, a, b)
	}
	// Far-right edge inserts after B.
	_, ev = drag(a, b, true)
	if ev["moved"] != true {
		t.Fatalf("far-right drop did not move: %#v", ev)
	}
	if got := childIDs(rowA); !same(got, b, a) {
		t.Fatalf("rowA after far-right drop = %v, want [%d %d]", got, b, a)
	}
	// Moving C onto full rowA wraps it to the start of the next row down.
	_, ev = drag(c, b, false)
	if ev["moved"] != true || ev["widget"] != rowB || ev["from_widget"] != rowB || ev["child"] != c {
		t.Fatalf("wrap to next row event = %#v", ev)
	}
	if got := childIDs(rowA); !same(got, b, a) {
		t.Fatalf("rowA changed during wrap = %v", got)
	}
	if got := childIDs(rowB); !same(got, c, d, e) {
		t.Fatalf("rowB after wrap = %v, want [%d %d %d]", got, c, d, e)
	}
	// Full rows with no row below push the moved panel into a new row.
	_, ev = drag(a, c, false)
	if ev["moved"] != true || ev["widget"] != outer || ev["from_widget"] != rowA || ev["child"] != a {
		t.Fatalf("wrap to new row event = %#v", ev)
	}
	if got := childIDs(rowA); !same(got, b) {
		t.Fatalf("rowA after new-row wrap = %v, want [%d]", got, b)
	}
	if got := childIDs(outer); !same(got, rowA, rowB, a) {
		t.Fatalf("outer children after new-row wrap = %v, want [%d %d %d]", got, rowA, rowB, a)
	}
	g, _ := rtuiSessionGetWidget(a)
	if g["parent"] != outer {
		t.Fatalf("A parent after wrap = %v, want %d", g["parent"], outer)
	}
}

func TestRTUIPanelDropRightEdgeMargin(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	row, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(row, map[string]any{
		"x": 1, "y": 1, "width": 24, "height": 5,
		"layout": "horizontal", "spacing": 1, "reorderable": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, row)
	alpha, _ := rtuiSessionCreateWidget("panel")
	beta, _ := rtuiSessionCreateWidget("panel")
	rtuiSessionSetWidget(alpha, map[string]any{"title": "Alpha", "flex": 1})
	rtuiSessionSetWidget(beta, map[string]any{"title": "Beta", "flex": 1})
	rtuiSessionAddWidget(row, alpha)
	rtuiSessionAddWidget(row, beta)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	ga, _ := rtuiSessionGetWidget(alpha)
	ay, _ := ga["allocated_y"].(int)
	// Drop just outside the row's right border; tolerant hit-testing should
	// resolve it as a trailing/after drop.
	fake.feedInput("\x1b[<0;3;" + fmt.Sprint(ay) + "M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("right-margin move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;25;" + fmt.Sprint(ay) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move" {
		t.Fatalf("right-margin move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;25;" + fmt.Sprint(ay) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true {
		t.Fatalf("right-margin move_end = %#v, %v", ev, err)
	}
	ga, _ = rtuiSessionGetWidget(alpha)
	gb, _ := rtuiSessionGetWidget(beta)
	ax, _ := ga["allocated_x"].(int)
	bx, _ := gb["allocated_x"].(int)
	if ax <= bx {
		t.Fatalf("right-margin drop did not place Alpha after Beta: alpha x=%d beta x=%d", ax, bx)
	}
}

func TestRTUIPanelDropRightSideVerticalStack(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 14)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	stack, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(stack, map[string]any{
		"x": 1, "y": 1, "width": 30, "height": 10,
		"layout": "vertical", "spacing": 0, "reorderable": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, stack)
	top, _ := rtuiSessionCreateWidget("panel")
	bottom, _ := rtuiSessionCreateWidget("panel")
	rtuiSessionSetWidget(top, map[string]any{"title": "Top", "height": 3, "expand": false})
	rtuiSessionSetWidget(bottom, map[string]any{"title": "Bottom", "height": 3, "expand": false})
	rtuiSessionAddWidget(stack, top)
	rtuiSessionAddWidget(stack, bottom)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	gt, _ := rtuiSessionGetWidget(top)
	gb, _ := rtuiSessionGetWidget(bottom)
	tx, _ := gt["allocated_x"].(int)
	ty, _ := gt["allocated_y"].(int)
	bx, _ := gb["allocated_x"].(int)
	by, _ := gb["allocated_y"].(int)
	bw, _ := gb["allocated_width"].(int)
	// Drop Top onto Bottom's main/left area: before Bottom, order unchanged.
	fake.feedInput("\x1b[<0;" + fmt.Sprint(tx+2) + ";" + fmt.Sprint(ty) + "M")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("vertical move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(bx+2) + ";" + fmt.Sprint(by) + "M")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "move" {
		t.Fatalf("vertical move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(bx+2) + ";" + fmt.Sprint(by) + "m")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] == true {
		t.Fatalf("vertical left drop = %#v, %v", ev, err)
	}
	// Drop Top on Bottom's far-right side at its title row: after Bottom.
	fake.feedInput("\x1b[<0;" + fmt.Sprint(tx+2) + ";" + fmt.Sprint(ty) + "M")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("vertical right move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(bx+bw-1) + ";" + fmt.Sprint(by) + "M")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "move" {
		t.Fatalf("vertical right move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(bx+bw-1) + ";" + fmt.Sprint(by) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true {
		t.Fatalf("vertical right drop = %#v, %v", ev, err)
	}
	gt, _ = rtuiSessionGetWidget(top)
	gb, _ = rtuiSessionGetWidget(bottom)
	newT, _ := gt["allocated_y"].(int)
	newB, _ := gb["allocated_y"].(int)
	if newT <= newB {
		t.Fatalf("right-side vertical drop did not place Top after Bottom: top y=%d bottom y=%d", newT, newB)
	}
}

func TestRTUIPanelAreaImplicitRowsMoveAndResize(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 18)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	area, _ := rtuiSessionCreateWidget("panel_area")
	if err := rtuiSessionSetWidget(area, map[string]any{
		"x": 1, "y": 1, "width": 32, "height": 12,
		"spacing": 1, "row_spacing": 0, "scrollable": true,
		"resizable": true, "linked": false, "reorderable": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, area)
	mk := func(title string, brk bool, rowH int) int {
		id, _ := rtuiSessionCreateWidget("panel")
		if err := rtuiSessionSetWidget(id, map[string]any{
			"title": title, "layout": "vertical", "spacing": 0,
			"min_width": 6, "flex": 1,
			"tile_break": brk, "tile_row_height": rowH,
		}); err != nil {
			t.Fatal(err)
		}
		rtuiSessionAddWidget(area, id)
		return id
	}
	a := mk("A", true, 4)
	b := mk("B", false, 4)
	c := mk("C", true, 3)
	d := mk("D", false, 3)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	geom := func(id int) (int, int, int, int) {
		g, _ := rtuiSessionGetWidget(id)
		x, _ := g["allocated_x"].(int)
		y, _ := g["allocated_y"].(int)
		w, _ := g["allocated_width"].(int)
		h, _ := g["allocated_height"].(int)
		return x, y, w, h
	}
	ax, ay, aw, ah := geom(a)
	bx, by, bw, _ := geom(b)
	cx, cy, cw, ch := geom(c)
	dx, dy, dw, dh := geom(d)
	if ay != by || ax >= bx || aw <= 0 || bw <= 0 {
		t.Fatalf("row 1 layout = a(%d,%d,%d) b(%d,%d,%d)", ax, ay, aw, bx, by, bw)
	}
	if cy != dy || cy != ay+ah || cx >= dx || ch != 3 {
		t.Fatalf("row 2 layout = c(%d,%d,%d,%d) d(%d,%d,%d,%d)", cx, cy, cw, ch, dx, dy, dw, dh)
	}
	// Move C onto B's trailing edge; both rows fit, so C joins row 1.
	fake.feedInput("\x1b[<0;" + fmt.Sprint(cx+2) + ";" + fmt.Sprint(cy) + "M")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "move_start" || ev["widget"] != area {
		t.Fatalf("panel_area move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(bx+bw-1) + ";" + fmt.Sprint(by) + "M")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "move" {
		t.Fatalf("panel_area move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(bx+bw-1) + ";" + fmt.Sprint(by) + "m")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true || ev["child"] != c {
		t.Fatalf("panel_area move_end = %#v, %v", ev, err)
	}
	ax, ay, aw, ah = geom(a)
	bx, by, bw, _ = geom(b)
	cx, cy, cw, ch = geom(c)
	dx, dy, dw, dh = geom(d)
	if cy != ay || cx <= bx || ch != ah {
		t.Fatalf("C did not join row 1: a(%d,%d,%d,%d) b(%d,%d,%d) c(%d,%d,%d,%d)", ax, ay, aw, ah, bx, by, bw, cx, cy, cw, ch)
	}
	if dy != ay+ah || dh != 3 {
		t.Fatalf("D row after move = y=%d h=%d, want y=%d h=3", dy, dh, ay+ah)
	}
	g, _ := rtuiSessionGetWidget(area)
	rawChildren, _ := g["children"].([]any)
	if len(rawChildren) != 4 {
		t.Fatalf("panel_area children = %v, want 4 panels", rawChildren)
	}
	// Horizontal edge drag between A and B in row 1.
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+aw-1) + ";" + fmt.Sprint(ay) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_start" || ev["widget"] != area || ev["axis"] != "horizontal" {
		t.Fatalf("panel_area horizontal resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(ax+aw+1) + ";" + fmt.Sprint(ay) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize" || ev["axis"] != "horizontal" {
		t.Fatalf("panel_area horizontal resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+aw+1) + ";" + fmt.Sprint(ay) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_end" || ev["axis"] != "horizontal" {
		t.Fatalf("panel_area horizontal resize_end = %#v, %v", ev, err)
	}
	_, _, naw, _ := geom(a)
	_, _, nbw, _ := geom(b)
	if naw != aw+2 || nbw != bw-2 {
		t.Fatalf("horizontal resize widths a=%d b=%d, want a=%d b=%d", naw, nbw, aw+2, bw-2)
	}
	// Vertical edge drag between row 1 and row 2.
	_, _, naw, nah := geom(a)
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+2) + ";" + fmt.Sprint(ay+nah-1) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_start" || ev["widget"] != area || ev["axis"] != "vertical" {
		t.Fatalf("panel_area vertical resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(ax+2) + ";" + fmt.Sprint(ay+nah) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize" || ev["axis"] != "vertical" {
		t.Fatalf("panel_area vertical resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+2) + ";" + fmt.Sprint(ay+nah) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_end" || ev["axis"] != "vertical" {
		t.Fatalf("panel_area vertical resize_end = %#v, %v", ev, err)
	}
	_, _, _, nah2 := geom(a)
	_, _, _, ndh := geom(d)
	if nah2 != nah+1 || ndh != dh-1 {
		t.Fatalf("vertical resize heights row1=%d row2=%d, want row1=%d row2=%d", nah2, ndh, nah+1, dh-1)
	}
}

func TestRTUITableColumnResize(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 14)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	table, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 21, "height": 6,
		"headers":       []any{"A", "B", "C"},
		"rows":          []any{[]any{"aa", "bb", "cc"}},
		"sortable":      true,
		"column_widths": []any{5, 5, 5},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	hscroll, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(hscroll, map[string]any{
		"x": 1, "y": 8, "width": 12, "height": 4,
		"headers":  []any{"AA", "BB"},
		"rows":     []any{[]any{"x", "y"}, []any{"long", "z"}},
		"sortable": true, "hscroll": true,
		"column_widths": []any{5, 5},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, hscroll)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	intSlice := func(v any) []int {
		raw, _ := v.([]any)
		out := make([]int, len(raw))
		for i, x := range raw {
			out[i], _ = x.(int)
		}
		return out
	}
	equal := func(a, b []int) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	g, _ := rtuiSessionGetWidget(table)
	ax, _ := g["allocated_x"].(int)
	ay, _ := g["allocated_y"].(int)
	// Boundary between columns 0 and 1: middle cell of the " │ " separator.
	sep := ax + 5 + 1
	fake.feedInput("\x1b[<0;" + fmt.Sprint(sep) + ";" + fmt.Sprint(ay) + "M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "column_resize_start" || ev["column"] != 0 || !equal(intSlice(ev["widths"]), []int{5, 5, 5}) {
		t.Fatalf("column_resize_start = %#v, %v", ev, err)
	}
	if got, _ := rtuiSessionGetWidget(table); got["sort_column"] != -1 {
		t.Fatalf("resize start changed sort column: %#v", got["sort_column"])
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(sep+2) + ";" + fmt.Sprint(ay) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "column_resize" || ev["column"] != 0 || !equal(intSlice(ev["widths"]), []int{7, 3, 5}) {
		t.Fatalf("column_resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(sep+2) + ";" + fmt.Sprint(ay) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "column_resize_end" || !equal(intSlice(ev["widths"]), []int{7, 3, 5}) {
		t.Fatalf("column_resize_end = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(table)
	if got := intSlice(g["column_widths"]); !equal(got, []int{7, 3, 5}) {
		t.Fatalf("column_widths after resize = %v", got)
	}
	if got, _ := rtuiSessionGetWidget(table); got["sort_column"] != -1 {
		t.Fatalf("column resize triggered sort: %#v", got["sort_column"])
	}
	// Escape cancels an active drag and restores the original widths.
	sep = ax + 7 + 1
	fake.feedInput("\x1b[<0;" + fmt.Sprint(sep) + ";" + fmt.Sprint(ay) + "M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize_start" {
		t.Fatalf("cancel column_resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(sep-2) + ";" + fmt.Sprint(ay) + "M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize" {
		t.Fatalf("cancel column_resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "column_resize_end" || ev["cancelled"] != true {
		t.Fatalf("cancel column_resize_end = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(table)
	if got := intSlice(g["column_widths"]); !equal(got, []int{7, 3, 5}) {
		t.Fatalf("column_widths after Escape cancel = %v", got)
	}

	hg, _ := rtuiSessionGetWidget(hscroll)
	hx, _ := hg["allocated_x"].(int)
	hy, _ := hg["allocated_y"].(int)
	hsep := hx + 5 + 1
	fake.feedInput("\x1b[<0;" + fmt.Sprint(hsep) + ";" + fmt.Sprint(hy) + "M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize_start" {
		t.Fatalf("hscroll column_resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(hsep+3) + ";" + fmt.Sprint(hy) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "column_resize" || !equal(intSlice(ev["widths"]), []int{8, 5}) {
		t.Fatalf("hscroll column_resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(hsep+3) + ";" + fmt.Sprint(hy) + "m")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize_end" {
		t.Fatalf("hscroll column_resize_end = %#v, %v", ev, err)
	}
	hg, _ = rtuiSessionGetWidget(hscroll)
	if got := intSlice(hg["column_widths"]); !equal(got, []int{8, 5}) {
		t.Fatalf("hscroll column_widths = %v, want [8 5]", got)
	}
	if got, _ := rtuiSessionGetWidget(hscroll); got["sort_column"] != -1 {
		t.Fatalf("hscroll resize triggered sort: %#v", got["sort_column"])
	}
}

func TestRTUITableColumnResizeUsesUnusedWidthAndLastColumn(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	table, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 30, "height": 5,
		"headers":       []any{"A", "B", "C"},
		"rows":          []any{[]any{"aa", "bb", "cc"}},
		"sortable":      true,
		"column_widths": []any{5, 5, 5},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	intSlice := func(v any) []int {
		raw, _ := v.([]any)
		out := make([]int, len(raw))
		for i, x := range raw {
			out[i], _ = x.(int)
		}
		return out
	}
	equal := func(a, b []int) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	g, _ := rtuiSessionGetWidget(table)
	ax, _ := g["allocated_x"].(int)
	ay, _ := g["allocated_y"].(int)
	// With 9 cells of spare width, growing column 0 consumes spare space
	// instead of shrinking column 1 immediately.
	sep := ax + 5 + 1
	fake.feedInput("\x1b[<0;" + fmt.Sprint(sep) + ";" + fmt.Sprint(ay) + "M")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize_start" {
		t.Fatalf("spare resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(sep+2) + ";" + fmt.Sprint(ay) + "M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "column_resize" || !equal(intSlice(ev["widths"]), []int{7, 5, 5}) {
		t.Fatalf("spare column_resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(sep+2) + ";" + fmt.Sprint(ay) + "m")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize_end" || !equal(intSlice(ev["widths"]), []int{7, 5, 5}) {
		t.Fatalf("spare column_resize_end = %#v, %v", ev, err)
	}
	// Drag in the unused header tail after the last column to extend it.
	// Current columns total 7+3+5+3+5 = 23; the tail starts at 23.
	lastDrag := ax + 23
	fake.feedInput("\x1b[<0;" + fmt.Sprint(lastDrag) + ";" + fmt.Sprint(ay) + "M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize_start" || ev["column"] != 2 {
		t.Fatalf("last column resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(lastDrag+4) + ";" + fmt.Sprint(ay) + "M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize" || !equal(intSlice(ev["widths"]), []int{7, 5, 9}) {
		t.Fatalf("last column resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(lastDrag+4) + ";" + fmt.Sprint(ay) + "m")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize_end" || !equal(intSlice(ev["widths"]), []int{7, 5, 9}) {
		t.Fatalf("last column resize_end = %#v, %v", ev, err)
	}
	// Grow column 0 far enough to fill the remaining spare width and then
	// compensate by shrinking columns to the right.
	sep = ax + 7 + 1
	fake.feedInput("\x1b[<0;" + fmt.Sprint(sep) + ";" + fmt.Sprint(ay) + "M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize_start" {
		t.Fatalf("compensating resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(sep+8) + ";" + fmt.Sprint(ay) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "column_resize" || !equal(intSlice(ev["widths"]), []int{15, 3, 6}) {
		t.Fatalf("compensating column_resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(sep+8) + ";" + fmt.Sprint(ay) + "m")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "column_resize_end" {
		t.Fatalf("compensating resize_end = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(table)
	if got := intSlice(g["column_widths"]); !equal(got, []int{15, 3, 6}) {
		t.Fatalf("final column_widths = %v, want [15 3 6]", got)
	}
}

func TestRTUITableCellsEllipsizeByDefault(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	table, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 12, "height": 4,
		"headers":       []any{"A", "B"},
		"rows":          []any{[]any{"abcdefgh", "x"}},
		"column_widths": []any{5, 3},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if out := strings.Join(fake.writes, ""); !strings.Contains(out, "abcd…") {
		t.Fatalf("default table ellipsis missing: %q", out)
	}
	if err := rtuiSessionSetWidget(table, map[string]any{"column_widths": []any{8, 3}}); err != nil {
		t.Fatal(err)
	}
	fake.writes = nil
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if out := strings.Join(fake.writes, ""); !strings.Contains(out, "efgh") || strings.Contains(out, "…") {
		t.Fatalf("widened table cell did not reveal full text: %q", out)
	}
	if err := rtuiSessionSetWidget(table, map[string]any{"column_widths": []any{5, 3}, "ellipsis": false}); err != nil {
		t.Fatal(err)
	}
	fake.writes = nil
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if out := strings.Join(fake.writes, ""); strings.Contains(out, "abcd…") {
		t.Fatalf("ellipsis false still ellipsized table cell: %q", out)
	}
}

func TestRTUIFloatingPanelsMoveResizeDockAndRaise(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 20)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	area, _ := rtuiSessionCreateWidget("panel_area")
	if err := rtuiSessionSetWidget(area, map[string]any{
		"x": 1, "y": 1, "width": 40, "height": 14,
		"spacing": 1, "row_spacing": 0, "scrollable": false,
		"resizable": true, "reorderable": true, "dock_modifier": "ctrl",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, area)
	makePanel := func(title string, floating bool, opts map[string]any) (int, int) {
		id, _ := rtuiSessionCreateWidget("panel")
		base := map[string]any{
			"title": title, "layout": "vertical", "spacing": 0,
			"min_width": 6, "min_height": 3, "flex": 1,
			"tile_break": true, "tile_row_weight": 1.0,
		}
		if floating {
			base["floating"] = true
			base["float_x"] = opts["fx"]
			base["float_y"] = opts["fy"]
			base["float_width"] = opts["fw"]
			base["float_height"] = opts["fh"]
			base["float_z"] = opts["fz"]
		}
		for k, v := range opts {
			if k == "fx" || k == "fy" || k == "fw" || k == "fh" || k == "fz" {
				continue
			}
			base[k] = v
		}
		if err := rtuiSessionSetWidget(id, base); err != nil {
			t.Fatal(err)
		}
		rtuiSessionAddWidget(area, id)
		label, _ := rtuiSessionCreateWidget("label")
		rtuiSessionSetWidget(label, map[string]any{"text": title, "height": 1})
		rtuiSessionAddWidget(id, label)
		return id, label
	}
	alpha, _ := makePanel("Alpha", false, map[string]any{})
	beta, _ := makePanel("Beta", false, map[string]any{})
	fpanel, flabel := makePanel("Float", true, map[string]any{"fx": 5, "fy": 3, "fw": 12, "fh": 5, "fz": 1})
	gpanel, _ := makePanel("Top", true, map[string]any{"fx": 9, "fy": 4, "fw": 10, "fh": 5, "fz": 2})
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	rect := func(id int) (int, int, int, int) {
		g, _ := rtuiSessionGetWidget(id)
		x, _ := g["allocated_x"].(int)
		y, _ := g["allocated_y"].(int)
		w, _ := g["allocated_width"].(int)
		h, _ := g["allocated_height"].(int)
		return x, y, w, h
	}
	ax, ay, aw, ah := rect(alpha)
	bx, by, bw, _ := rect(beta)
	fx, fy, fw, fh := rect(fpanel)
	gx, gy, gw, gh := rect(gpanel)
	if ay != 1 || by != 8 || aw != 40 || bw != 40 || ah != 7 {
		t.Fatalf("tiled layout = alpha(%d,%d,%d,%d) beta(%d,%d,%d)", ax, ay, aw, ah, bx, by, bw)
	}
	if fx != 5 || fy != 3 || fw != 12 || fh != 5 {
		t.Fatalf("float rect = %d,%d,%d,%d, want 5,3,12,5", fx, fy, fw, fh)
	}
	if gx != 9 || gy != 4 || gw != 10 || gh != 5 {
		t.Fatalf("top float rect = %d,%d,%d,%d, want 9,4,10,5", gx, gy, gw, gh)
	}
	// Click an exposed part of the lower floating panel to raise it above Top.
	fake.feedInput("\x1b[<0;7;7M")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<0;7;7m")
	_, _ = rtuiSessionPoll(100)
	gf, _ := rtuiSessionGetWidget(fpanel)
	gg, _ := rtuiSessionGetWidget(gpanel)
	fz, _ := gf["float_z"].(int)
	gz, _ := gg["float_z"].(int)
	if fz <= gz {
		t.Fatalf("floating raise failed: float z=%d top z=%d", fz, gz)
	}
	if gg["floating"] != true || gf["floating"] != true {
		t.Fatalf("floating state lost: f=%v g=%v", gf["floating"], gg["floating"])
	}
	// Drag Float by its title: free move updates its floating rect.
	fake.feedInput("\x1b[<0;7;3M")
	if ev, err := rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "move_start" || ev["child"] != fpanel || ev["floating"] != true {
		t.Fatalf("floating move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;9;4M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move" || ev["floating"] != true || ev["x"] != 7 || ev["y"] != 4 {
		t.Fatalf("floating move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;9;4m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true || ev["floating"] != true || ev["x"] != 7 || ev["y"] != 4 {
		t.Fatalf("floating move_end = %#v, %v", ev, err)
	}
	fx, fy, fw, fh = rect(fpanel)
	if fx != 7 || fy != 4 || fw != 12 || fh != 5 {
		t.Fatalf("float after move = %d,%d,%d,%d", fx, fy, fw, fh)
	}
	// Resize from the bottom-right corner: right and bottom edges both change.
	fake.feedInput("\x1b[<0;" + fmt.Sprint(fx+fw-1) + ";" + fmt.Sprint(fy+fh-1) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_start" || ev["floating"] != true || ev["widget"] != fpanel || ev["edge"] != "rb" {
		t.Fatalf("floating resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(fx+fw+1) + ";" + fmt.Sprint(fy+fh+1) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize" || ev["floating"] != true || ev["width"] != fw+2 || ev["height"] != fh+2 {
		t.Fatalf("floating resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(fx+fw+1) + ";" + fmt.Sprint(fy+fh+1) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_end" || ev["floating"] != true || ev["width"] != fw+2 || ev["height"] != fh+2 {
		t.Fatalf("floating resize_end = %#v, %v", ev, err)
	}
	fx, fy, fw, fh = rect(fpanel)
	if fx != 7 || fy != 4 || fw != 14 || fh != 7 {
		t.Fatalf("float after resize = %d,%d,%d,%d", fx, fy, fw, fh)
	}
	// Ctrl-drag Float onto tiled Alpha to redock into its implicit row.
	fake.feedInput("\x1b[<0;9;4M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "move_start" || ev["floating"] != true {
		t.Fatalf("dock move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<48;15;2M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move" || ev["docking"] != true {
		t.Fatalf("dock preview move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;15;2m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true || ev["docked"] != true || ev["floating"] != false || ev["child"] != fpanel {
		t.Fatalf("dock move_end = %#v, %v", ev, err)
	}
	gf, _ = rtuiSessionGetWidget(fpanel)
	if gf["floating"] != false {
		t.Fatalf("Float still floating after dock: %#v", gf["floating"])
	}
	fx, fy, fw, fh = rect(fpanel)
	bx, by, bw, _ = rect(beta)
	ax, ay, aw, _ = rect(alpha)
	if fy != ay || fx >= bx && ay == by {
		t.Fatalf("docked Float did not join Alpha row: float(%d,%d,%d,%d) alpha(%d,%d,%d) beta(%d,%d,%d)", fx, fy, fw, fh, ax, ay, aw, bx, by, bw)
	}
	if ay != 1 || by != 8 {
		t.Fatalf("tiled rows changed unexpectedly after dock: alpha y=%d beta y=%d", ay, by)
	}
	// Drag tiled Beta outside the panel area to detach it as a floating panel.
	fake.feedInput("\x1b[<0;3;8M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "move_start" || ev["floating"] != false {
		t.Fatalf("undock move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;45;5M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move" || ev["undock"] != true {
		t.Fatalf("undock move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;45;5m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["moved"] != true || ev["floating"] != true {
		t.Fatalf("undock move_end = %#v, %v", ev, err)
	}
	gb, _ := rtuiSessionGetWidget(beta)
	if gb["floating"] != true {
		t.Fatalf("Beta did not become floating: %#v", gb["floating"])
	}
	// Escape via widget option returns it to tiled layout.
	if err := rtuiSessionSetWidget(beta, map[string]any{"floating": false}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	gb, _ = rtuiSessionGetWidget(beta)
	if gb["floating"] != false {
		t.Fatalf("Beta still floating after programmatic redock")
	}
	_ = flabel
}

func TestRTUIPanelAreaRowSpanMosaic(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(60, 20)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	area, _ := rtuiSessionCreateWidget("panel_area")
	if err := rtuiSessionSetWidget(area, map[string]any{
		"x": 1, "y": 1, "width": 45, "height": 14,
		"spacing": 1, "row_spacing": 1, "scrollable": false,
		"resizable": true, "reorderable": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, area)
	mk := func(title string, flex float64, brk bool, span int, rowWeight float64) int {
		id, _ := rtuiSessionCreateWidget("panel")
		if err := rtuiSessionSetWidget(id, map[string]any{
			"title": title, "layout": "vertical", "spacing": 0,
			"min_width": 6, "min_height": 3, "flex": flex,
			"tile_break": brk, "tile_row_span": span, "tile_row_weight": rowWeight,
		}); err != nil {
			t.Fatal(err)
		}
		rtuiSessionAddWidget(area, id)
		return id
	}
	cpu := mk("CPU", 60, true, 2, 5)
	sideTop := mk("SideTop", 37, false, 1, 5)
	sideBottom := mk("SideBottom", 37, true, 1, 8)
	proc := mk("Proc", 60, true, 1, 11)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	rect := func(id int) (int, int, int, int) {
		g, _ := rtuiSessionGetWidget(id)
		x, _ := g["allocated_x"].(int)
		y, _ := g["allocated_y"].(int)
		w, _ := g["allocated_width"].(int)
		h, _ := g["allocated_height"].(int)
		return x, y, w, h
	}
	cx, cy, cw, ch := rect(cpu)
	sx, sy, sw, sh := rect(sideTop)
	bx, by, bw, bh := rect(sideBottom)
	px, py, pw, ph := rect(proc)
	if cx != 1 || cy != 1 || cw != 27 || ch != 8 {
		t.Fatalf("CPU span rect = %d,%d,%d,%d, want 1,1,27,8", cx, cy, cw, ch)
	}
	if sx != 29 || sy != 1 || sw != 17 || sh != 3 {
		t.Fatalf("SideTop rect = %d,%d,%d,%d, want 29,1,17,3", sx, sy, sw, sh)
	}
	if bx != 29 || by != 5 || bw != 17 || bh != 4 {
		t.Fatalf("SideBottom rect = %d,%d,%d,%d, want 29,5,17,4", bx, by, bw, bh)
	}
	if px != 1 || py != 10 || pw != 45 || ph != 5 {
		t.Fatalf("Proc rect = %d,%d,%d,%d, want 1,10,45,5", px, py, pw, ph)
	}
	// Resize the stacked side column between SideTop and SideBottom.
	fake.feedInput("\x1b[<0;" + fmt.Sprint(sx+2) + ";" + fmt.Sprint(sy+sh-1) + "M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "resize_start" || ev["axis"] != "vertical" {
		t.Fatalf("span vertical resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(sx+2) + ";" + fmt.Sprint(sy+sh) + "M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "resize" || ev["axis"] != "vertical" {
		t.Fatalf("span vertical resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(sx+2) + ";" + fmt.Sprint(sy+sh) + "m")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "resize_end" {
		t.Fatalf("span vertical resize_end = %#v, %v", ev, err)
	}
	_, cy, _, ch = rect(cpu)
	_, sy, _, sh = rect(sideTop)
	_, by, _, bh = rect(sideBottom)
	if sy != 1 || sh != 4 || by != 6 || bh != 3 || ch != 8 || cy != 1 {
		t.Fatalf("after vertical resize cpu h=%d, sideTop y=%d h=%d, sideBottom y=%d h=%d", ch, sy, sh, by, bh)
	}
	// Resize the CPU/side column boundary; SideBottom follows the shared column.
	fake.feedInput("\x1b[<0;" + fmt.Sprint(cx+cw-1) + ";" + fmt.Sprint(cy) + "M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "resize_start" || ev["axis"] != "horizontal" {
		t.Fatalf("span horizontal resize_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(cx+cw+1) + ";" + fmt.Sprint(cy) + "M")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "resize" || ev["axis"] != "horizontal" {
		t.Fatalf("span horizontal resize = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(cx+cw+1) + ";" + fmt.Sprint(cy) + "m")
	if ev, err = rtuiSessionPoll(100); err != nil || ev == nil || ev["type"] != "resize_end" {
		t.Fatalf("span horizontal resize_end = %#v, %v", ev, err)
	}
	_, _, cw, _ = rect(cpu)
	_, _, sw, _ = rect(sideTop)
	_, _, bw, _ = rect(sideBottom)
	if cw != 29 || sw != 15 || bw != 15 {
		t.Fatalf("after horizontal resize cpu w=%d sideTop w=%d sideBottom w=%d, want 29,15,15", cw, sw, bw)
	}
}

func TestRTUIPolishDoubleClickAndItemDragDrop(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(60, 20)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	table, _ := rtuiSessionCreateWidget("table")
	rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 30, "height": 4,
		"headers":   []any{"NAME", "VAL"},
		"rows":      []any{[]any{"alpha", "1"}, []any{"beta", "2"}},
		"draggable": true, "drag_type": "entry",
	})
	rtuiSessionAddWidget(0, table)
	target, _ := rtuiSessionCreateWidget("panel")
	rtuiSessionSetWidget(target, map[string]any{
		"x": 35, "y": 1, "width": 20, "height": 8,
		"title": "Target", "droppable": true, "drop_types": []any{"entry"},
	})
	rtuiSessionAddWidget(0, target)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	// Double-click first row.
	for i := 0; i < 2; i++ {
		fake.feedInput("\x1b[<0;2;2M")
		ev, err := rtuiSessionPoll(100)
		if err != nil || ev == nil {
			t.Fatalf("double click press %d = %#v, %v", i, ev, err)
		}
		if i == 1 && (ev["type"] != "activate" || ev["index"] != 0) {
			t.Fatalf("double click activate = %#v", ev)
		}
		fake.feedInput("\x1b[<0;2;2m")
		_, _ = rtuiSessionPoll(100)
	}
	// Drag first row onto target panel.
	fake.feedInput("\x1b[<0;2;2M")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[<32;4;2M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "drag_start" || ev["source"] != table {
		t.Fatalf("drag_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;40;4M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "drag_enter" || ev["target"] != target {
		t.Fatalf("drag_enter = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;40;4m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "drop" || ev["target"] != target || ev["source"] != table {
		t.Fatalf("drop = %#v, %v", ev, err)
	}
	vals, _ := ev["value"].([]any)
	if len(vals) != 2 || fmt.Sprint(vals[0]) != "alpha" {
		t.Fatalf("drop value = %#v", ev["value"])
	}
}

func TestRTUINewWidgetsBackgroundEffectsAndCharts(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(70, 30)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	root, _ := rtuiSessionCreateWidget("container")
	rtuiSessionSetWidget(root, map[string]any{"x": 1, "y": 1, "width": 70, "height": 30, "layout": "vertical"})
	rtuiSessionAddWidget(0, root)
	cal, _ := rtuiSessionCreateWidget("calendar")
	rtuiSessionSetWidget(cal, map[string]any{"date": "2025-03-15", "min_date": "2025-03-01", "max_date": "2025-03-31", "height": 8})
	rtuiSessionAddWidget(root, cal)
	clock, _ := rtuiSessionCreateWidget("time_picker")
	rtuiSessionSetWidget(clock, map[string]any{"time": "12:34:56", "height": 1})
	rtuiSessionAddWidget(root, clock)
	sw, _ := rtuiSessionCreateWidget("switch")
	rtuiSessionSetWidget(sw, map[string]any{"text": "Auto scroll", "height": 1})
	rtuiSessionAddWidget(root, sw)
	tri, _ := rtuiSessionCreateWidget("checkbox")
	rtuiSessionSetWidget(tri, map[string]any{"text": "Tristate", "tristate": true, "height": 1})
	rtuiSessionAddWidget(root, tri)
	grp, _ := rtuiSessionCreateWidget("checkbox_group")
	rtuiSessionSetWidget(grp, map[string]any{"items": []any{map[string]any{"label": "INFO", "checked": true}, map[string]any{"label": "WARN"}, "ERROR"}, "height": 3})
	rtuiSessionAddWidget(root, grp)
	canvas, _ := rtuiSessionCreateWidget("canvas")
	rtuiSessionSetWidget(canvas, map[string]any{
		"height": 2,
		"items": []any{
			"╔══╗",
			[]any{map[string]any{"glyph": "║", "style_role": "accent"}, map[string]any{"glyph": "◆", "style_role": "warning"}, map[string]any{"glyph": "║", "style_role": "accent"}, map[string]any{"glyph": " ", "bg": int(rtuiColorRGB(20, 30, 40))}},
		},
	})
	rtuiSessionAddWidget(root, canvas)
	bg, _ := rtuiSessionCreateWidget("panel")
	rtuiSessionSetWidget(bg, map[string]any{"title": "BG", "height": 3, "background": "·░", "background_role": "muted", "effect": "wipe", "effect_ms": 40})
	rtuiSessionAddWidget(root, bg)
	chart, _ := rtuiSessionCreateWidget("chart")
	rtuiSessionSetWidget(chart, map[string]any{
		"chart": "area", "height": 7, "axes": true, "legend": true, "grid": true,
		"max": 100.0,
		"series": []any{
			map[string]any{"label": "CPU", "values": []any{10.0, 40.0, 80.0, 30.0}, "style_role": "accent"},
			map[string]any{"label": "MEM", "values": []any{20.0, 20.0, 50.0, 60.0}, "style_role": "success"},
		},
		"thresholds": []any{map[string]any{"value": 75.0, "label": "high", "style_role": "warning"}},
	})
	rtuiSessionAddWidget(root, chart)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	for _, want := range []string{"2025-03", "12:34:56", "Auto scroll", "INFO", "CPU", "MEM"} {
		if !strings.Contains(out, want) {
			t.Fatalf("new widget render missing %q in output", want)
		}
	}
	// Calendar keyboard navigation and activation.
	rtuiSessionFocus(cal)
	_, _ = rtuiSessionPoll(1)
	fake.feedInput("\x1b[C")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["date"] != "2025-03-16" {
		t.Fatalf("calendar key change = %#v, %v", ev, err)
	}
	rtuiSessionFocus(clock)
	_, _ = rtuiSessionPoll(1)
	fake.feedInput("\x1b[A")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["time"] != "13:34:56" {
		t.Fatalf("time picker key change = %#v, %v", ev, err)
	}
	if err := rtuiSessionSetWidget(tri, map[string]any{"tristate": true, "checked": false, "indeterminate": false}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionFocus(tri)
	_, _ = rtuiSessionPoll(1)
	fake.feedInput(" ")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "change" || ev["checked"] != true {
		t.Fatalf("tri checkbox first toggle = %#v", ev)
	}
	fake.feedInput(" ")
	ev, _ = rtuiSessionPoll(100)
	if ev == nil || ev["indeterminate"] != true {
		t.Fatalf("tri checkbox second toggle = %#v", ev)
	}
	time.Sleep(50 * time.Millisecond)
	_, _ = rtuiSessionPoll(1)
}

func TestRTUIColorStringsInANSIHelpers(t *testing.T) {
	buildStandardLib()
	oldAnsi := ansiMode
	ansiMode = true
	defer func() { ansiMode = oldAnsi }()
	fg := stdlib["fgrgb"]
	bg := stdlib["bgrgb"]
	if fg == nil || bg == nil {
		t.Fatal("fgrgb/bgrgb not registered")
	}
	cases := []struct {
		fn   ExpressionFunction
		args []any
		want string
	}{
		{fg, []any{1, 2, 3}, "\033[38;2;1;2;3m"},
		{fg, []any{"#ff8000"}, "\033[38;2;255;128;0m"},
		{fg, []any{"#f80"}, "\033[38;2;255;136;0m"},
		{fg, []any{"red"}, "\033[38;2;128;0;0m"},
		{bg, []any{1, 2, 3}, "\033[48;2;1;2;3m"},
		{bg, []any{"#336699"}, "\033[48;2;51;102;153m"},
		{bg, []any{"bright_cyan"}, "\033[48;2;0;255;255m"},
	}
	for _, tc := range cases {
		got, err := tc.fn("string", 0, nil, tc.args...)
		if err != nil || got != tc.want {
			t.Fatalf("color helper args=%#v = %#v, %v; want %q", tc.args, got, err, tc.want)
		}
	}
	for _, args := range [][]any{{"#xyz"}, {"notacolour"}, {"transparent"}, {"#ff0000", 1}, {1, 2}} {
		if _, err := fg("string", 0, nil, args...); err == nil {
			t.Fatalf("fgrgb%#v should fail", args)
		}
	}
	ansiMode = false
	if got, err := fg("string", 0, nil, "#ff0000"); err != nil || got != "" {
		t.Fatalf("fgrgb with ansi disabled = %#v, %v", got, err)
	}
	if got, err := bg("string", 0, nil, "#ff0000"); err != nil || got != "" {
		t.Fatalf("bgrgb with ansi disabled = %#v, %v", got, err)
	}
}

func TestRTUIColorPickerTooltipsHoverAndContext(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(64, 22)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	if err := rtuiSessionSetWidget(0, map[string]any{"tooltip_delay_ms": 0}); err != nil {
		t.Fatal(err)
	}
	target, _ := rtuiSessionCreateWidget("label")
	if err := rtuiSessionSetWidget(target, map[string]any{
		"x": 1, "y": 1, "width": 22, "height": 1,
		"text": "Hover target", "tooltip": "Helpful tooltip",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, target)
	picker, _ := rtuiSessionCreateWidget("color_picker")
	if err := rtuiSessionSetWidget(picker, map[string]any{
		"x": 1, "y": 3, "width": 24, "height": 5,
		"color":   "#336699",
		"items":   []any{"#ff0000", "#00ff00", "#0000ff"},
		"tooltip": "Choose an accent color",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, picker)
	group, _ := rtuiSessionCreateWidget("checkbox_group")
	if err := rtuiSessionSetWidget(group, map[string]any{
		"x": 1, "y": 9, "width": 40, "height": 3,
		"items": []any{
			map[string]any{"label": "Primary", "indeterminate": true, "description": "primary level"},
			map[string]any{"label": "Secondary", "checked": true, "description": "secondary level"},
			map[string]any{"label": "Locked", "disabled": true, "help": "not editable"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, group)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	for _, want := range []string{"#336699", "R:051", "[-]", "primary level", "secondary level"} {
		if !strings.Contains(out, want) {
			t.Fatalf("new widget render missing %q: %q", want, out)
		}
	}
	// Palette selection and activation.
	rtuiSessionFocus(picker)
	_, _ = rtuiSessionPoll(1)
	fake.feedInput("\x1b[C")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" {
		t.Fatalf("color palette navigate = %#v, %v", ev, err)
	}
	fake.feedInput("\r")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "activate" || ev["hex"] != "#00ff00" {
		t.Fatalf("color palette activate = %#v, %v", ev, err)
	}
	// Switch to RGB editing and increment red.
	fake.feedInput("m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["mode"] != "rgb" {
		t.Fatalf("color picker mode toggle = %#v, %v", ev, err)
	}
	fake.feedInput("+")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["r"] != 1 || ev["hex"] != "#01ff00" {
		t.Fatalf("color picker rgb edit = %#v, %v", ev, err)
	}
	// Checkbox group mixed state and metadata.
	rtuiSessionFocus(group)
	_, _ = rtuiSessionPoll(1)
	fake.feedInput(" ")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" {
		t.Fatalf("checkbox group toggle = %#v, %v", ev, err)
	}
	if ev["group_state"] != "checked" || ev["mixed"] != false || ev["label"] != "Primary" ||
		ev["description"] != "primary level" || ev["accessible_label"] != "Primary" {
		t.Fatalf("checkbox group metadata/state = %#v", ev)
	}
	// Hover tooltip.
	fake.writes = nil
	fake.feedInput("\x1b[<35;3;1M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "mouse" {
		t.Fatalf("hover move = %#v, %v", ev, err)
	}
	if !strings.Contains(strings.Join(fake.writes, ""), "Helpful tooltip") {
		t.Fatalf("tooltip not rendered: %q", strings.Join(fake.writes, ""))
	}
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "hover_enter" || ev["widget"] != target {
		t.Fatalf("hover_enter = %#v, %v", ev, err)
	}
	// Item-level tooltip on checkbox group.
	rtuiSessionFocus(target)
	_, _ = rtuiSessionPoll(1)
	fake.writes = nil
	fake.feedInput("\x1b[<35;60;20M")
	_, _ = rtuiSessionPoll(100)
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "hover_leave" || ev["widget"] != target {
		t.Fatalf("hover_leave = %#v, %v", ev, err)
	}
	if strings.Contains(strings.Join(fake.writes, ""), "Helpful tooltip") {
		t.Fatalf("tooltip not hidden on leave: %q", strings.Join(fake.writes, ""))
	}
	// Right-click emits the legacy mouse context event plus a context event.
	fake.feedInput("\x1b[<2;3;1M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "mouse" || ev["context"] != true || ev["widget"] != target {
		t.Fatalf("right click mouse event = %#v, %v", ev, err)
	}
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "context" || ev["widget"] != target {
		t.Fatalf("context event = %#v, %v", ev, err)
	}
}

func TestRTUICalendarRangeLocaleTimeAndDateTime(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(70, 26)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	cal, _ := rtuiSessionCreateWidget("calendar")
	if err := rtuiSessionSetWidget(cal, map[string]any{
		"x": 1, "y": 1, "width": 24, "height": 8,
		"date": "2025-03-10", "range_select": true,
		"disabled_dates": []any{"2025-03-12"},
		"marked_dates":   []any{"2025-03-15"},
		"month_names":    []any{"Janvier", "Fevrier", "Mars", "Avril", "Mai", "Juin", "Juillet", "Aout", "Septembre", "Octobre", "Novembre", "Decembre"},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, cal)
	clock, _ := rtuiSessionCreateWidget("time_picker")
	if err := rtuiSessionSetWidget(clock, map[string]any{
		"x": 1, "y": 10, "width": 30, "height": 1,
		"time": "00:30:45", "hour12": true, "timezone": "UTC+2", "timezone_offset": 120,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, clock)
	dt, _ := rtuiSessionCreateWidget("datetime_picker")
	if err := rtuiSessionSetWidget(dt, map[string]any{
		"x": 1, "y": 12, "width": 24, "height": 9,
		"date": "2025-03-10", "time": "09:15:00",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, dt)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	for _, want := range []string{"2025-03 Mars", "12:30:45 AM UTC+2", "datetime"} {
		if want == "datetime" {
			continue
		}
		if !strings.Contains(out, want) {
			t.Fatalf("calendar/time render missing %q: %q", want, out)
		}
	}
	// Shift+right extends range; disabled date blocks movement.
	rtuiSessionFocus(cal)
	_, _ = rtuiSessionPoll(1)
	fake.feedInput("\x1b[1;2C")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["date"] != "2025-03-11" ||
		ev["range_start"] != "2025-03-10" || ev["range_end"] != "2025-03-11" {
		t.Fatalf("calendar range extension = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[1;2C")
	ev, _ = rtuiSessionPoll(100)
	if ev != nil && ev["type"] == "change" {
		t.Fatalf("disabled date should not emit change: %#v", ev)
	}
	if got, _ := rtuiSessionGetWidget(cal); got["date"] != "2025-03-11" || got["range_end"] != "2025-03-11" {
		t.Fatalf("calendar state after disabled date = %#v", got)
	}
	// 12-hour time picker fields and fixed offset conversion.
	rtuiSessionFocus(clock)
	_, _ = rtuiSessionPoll(1)
	fake.feedInput("\x1b[A")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["time"] != "01:30:45" ||
		ev["hour12"] != true || ev["period"] != "AM" || ev["timezone"] != "UTC+2" ||
		ev["offset_minutes"] != 120 || ev["utc_time"] != "23:30:45" {
		t.Fatalf("time picker hour12 event = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[D")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[A")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["hour"] != 13 || ev["period"] != "PM" {
		t.Fatalf("time picker period toggle = %#v, %v", ev, err)
	}
	// Integrated date-time picker toggles date/time focus with t.
	rtuiSessionFocus(dt)
	_, _ = rtuiSessionPoll(1)
	fake.feedInput("\x1b[C")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["date"] != "2025-03-11" ||
		ev["datetime"] != "2025-03-11T09:15:00" {
		t.Fatalf("datetime date change = %#v, %v", ev, err)
	}
	fake.feedInput("t")
	_, _ = rtuiSessionPoll(100)
	fake.feedInput("\x1b[A")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "change" || ev["time"] != "10:15:00" ||
		ev["datetime"] != "2025-03-11T10:15:00" {
		t.Fatalf("datetime time change = %#v, %v", ev, err)
	}
}

func TestRTUIChartCompletionAndAnimationControls(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(90, 40)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	mkChart := func(opts map[string]any) int {
		id, _ := rtuiSessionCreateWidget("chart")
		if err := rtuiSessionSetWidget(id, opts); err != nil {
			t.Fatal(err)
		}
		rtuiSessionAddWidget(0, id)
		return id
	}
	mkChart(map[string]any{
		"x": 1, "y": 1, "width": 28, "height": 8, "chart": "stacked",
		"legend": true, "axes": true, "x_label": "time", "y_label": "count",
		"x_labels": []any{"a", "b"}, "max": 10.0,
		"series": []any{
			map[string]any{"label": "A", "values": []any{3.0, 4.0}, "style_role": "accent"},
			map[string]any{"label": "B", "values": []any{2.0, 5.0}, "style_role": "success"},
		},
		"thresholds": []any{map[string]any{"value": 8.0, "label": "peak", "style_role": "warning"}},
	})
	mkChart(map[string]any{
		"x": 31, "y": 1, "width": 28, "height": 8, "chart": "scatter",
		"axes": true, "x_label": "time", "y_label": "value", "x_labels": []any{"start", "end"},
		"series": []any{
			map[string]any{"label": "Points", "points": []any{
				map[string]any{"x": 0.0, "y": 1.0}, map[string]any{"x": 10.0, "y": 9.0},
			}, "style_role": "accent"},
		},
		"thresholds": []any{map[string]any{"value": 5.0, "label": "limit", "style_role": "warning"}},
	})
	mkChart(map[string]any{
		"x": 61, "y": 1, "width": 24, "height": 8, "chart": "pie",
		"legend": true, "series": []any{
			map[string]any{"label": "One", "values": []any{3.0}, "style_role": "accent"},
			map[string]any{"label": "Two", "values": []any{7.0}, "style_role": "success"},
		},
	})
	mkChart(map[string]any{
		"x": 1, "y": 10, "width": 24, "height": 8, "chart": "donut", "legend": true,
		"series": []any{map[string]any{"label": "Parts", "values": []any{2.0, 3.0, 5.0}, "style_role": "accent"}},
	})
	animated, _ := rtuiSessionCreateWidget("label")
	if err := rtuiSessionSetWidget(animated, map[string]any{
		"x": 1, "y": 20, "width": 24, "height": 1, "text": "Slide me",
		"effect": "slide", "effect_ms": 1000, "effect_easing": "ease_out", "effect_fps": 60,
		"tooltip": "Animated label",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, animated)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	for _, want := range []string{"time", "value", "count", "start", "end", "peak", "limit", "One", "Two", "Parts"} {
		if !strings.Contains(out, want) {
			t.Fatalf("chart completion render missing %q: %q", want, out)
		}
	}
	got, _ := rtuiSessionGetWidget(animated)
	if got["effect_easing"] != "ease_out" || got["effect_fps"] != 60 || got["effect_active"] != true {
		t.Fatalf("animated widget state = %#v", got)
	}
	// Reduced motion immediately completes active effects.
	if err := rtuiSessionSetWidget(0, map[string]any{"reduced_motion": true}); err != nil {
		t.Fatal(err)
	}
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "effect_end" || ev["reduced_motion"] != true {
		t.Fatalf("reduced motion effect_end = %#v, %v", ev, err)
	}
	got, _ = rtuiSessionGetWidget(animated)
	if got["effect_active"] != false {
		t.Fatalf("effect stayed active under reduced motion: %#v", got)
	}
}

func TestRTUIDragDropFilterScrollbarAndEscapeCancel(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(70, 28)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	rows := make([]any, 10)
	for i := range rows {
		rows[i] = []any{fmt.Sprintf("item%d", i), fmt.Sprintf("%d", i)}
	}
	table, _ := rtuiSessionCreateWidget("table")
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 24, "height": 5,
		"headers": []any{"Name", "Val"}, "rows": rows,
		"multi_select": true, "draggable": true, "drag_type": "row",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	reject, _ := rtuiSessionCreateWidget("panel")
	if err := rtuiSessionSetWidget(reject, map[string]any{
		"x": 30, "y": 1, "width": 18, "height": 5, "title": "Reject",
		"droppable": true, "drop_types": []any{"row"}, "drop_filter": map[string]any{"prefix": "no"},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, reject)
	accept, _ := rtuiSessionCreateWidget("panel")
	if err := rtuiSessionSetWidget(accept, map[string]any{
		"x": 30, "y": 7, "width": 18, "height": 5, "title": "Accept",
		"droppable": true, "drop_types": []any{"row"}, "drop_filter": map[string]any{"min_items": 2},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, accept)
	// Multi-select rows 0 and 1 in the table.
	rtuiSessionFocus(table)
	_, _ = rtuiSessionPoll(1)
	for _, y := range []int{2, 3} {
		button := 0
		if y == 3 {
			button = 16
		}
		fake.feedInput("\x1b[<" + fmt.Sprint(button) + ";2;" + fmt.Sprint(y) + "M")
		ev, err := rtuiSessionPoll(100)
		if err != nil || ev == nil {
			t.Fatalf("multi select press y=%d = %#v, %v", y, ev, err)
		}
		fake.feedInput("\x1b[<0;2;" + fmt.Sprint(y) + "m")
		_, _ = rtuiSessionPoll(100)
	}
	fake.feedInput("\x1b[<0;2;3M")
	_, _ = rtuiSessionPoll(100)
	fake.writes = nil
	fake.feedInput("\x1b[<32;5;3M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "drag_start" || ev["source"] != table {
		t.Fatalf("multi drag_start = %#v, %v", ev, err)
	}
	if count, _ := ev["count"].(int); count != 2 {
		t.Fatalf("multi drag count = %#v", ev["count"])
	}
	if items, _ := ev["items"].([]any); len(items) != 2 {
		t.Fatalf("multi drag items = %#v", ev["items"])
	}
	if !strings.Contains(strings.Join(fake.writes, ""), "2 items") {
		t.Fatalf("drag ghost missing: %q", strings.Join(fake.writes, ""))
	}
	// Rejected target gets no drag_enter.
	fake.feedInput("\x1b[<32;35;3M")
	ev, _ = rtuiSessionPoll(60)
	if ev != nil && ev["type"] == "drag_enter" {
		t.Fatalf("rejected target accepted drag: %#v", ev)
	}
	fake.feedInput("\x1b[<32;35;9M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "drag_enter" || ev["target"] != accept {
		t.Fatalf("filtered drag_enter = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;35;9m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "drop" || ev["target"] != accept {
		t.Fatalf("filtered drop = %#v, %v", ev, err)
	}
	// Scrollbar thumb dragging on the table.
	gt, _ := rtuiSessionGetWidget(table)
	tx, _ := gt["allocated_x"].(int)
	ty, _ := gt["allocated_y"].(int)
	tw, _ := gt["allocated_width"].(int)
	rightCol := tx + tw - 1
	bodyTop := ty + 1
	fake.feedInput("\x1b[<0;" + fmt.Sprint(rightCol) + ";" + fmt.Sprint(bodyTop) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "scroll" || ev["dragging"] != true {
		t.Fatalf("scrollbar press = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(rightCol) + ";" + fmt.Sprint(bodyTop+2) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "scroll" {
		t.Fatalf("scrollbar drag = %#v, %v", ev, err)
	}
	scrollPos, _ := ev["scroll"].(int)
	if scrollPos <= 0 {
		t.Fatalf("scrollbar drag offset = %#v", ev)
	}
	fake.feedInput("\x1b[<0;" + fmt.Sprint(rightCol) + ";" + fmt.Sprint(bodyTop+2) + "m")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "scroll_end" {
		t.Fatalf("scrollbar release = %#v, %v", ev, err)
	}
	// Escape cancels panel move and restores geometry.
	area, _ := rtuiSessionCreateWidget("panel_area")
	if err := rtuiSessionSetWidget(area, map[string]any{
		"x": 52, "y": 14, "width": 16, "height": 10,
		"spacing": 1, "row_spacing": 0, "scrollable": true,
		"resizable": true, "reorderable": true,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, area)
	mkPanel := func(title string, brk bool) int {
		id, _ := rtuiSessionCreateWidget("panel")
		if err := rtuiSessionSetWidget(id, map[string]any{
			"title": title, "layout": "vertical", "spacing": 0,
			"min_width": 6, "flex": 1, "tile_break": brk, "tile_row_height": 3,
		}); err != nil {
			t.Fatal(err)
		}
		rtuiSessionAddWidget(area, id)
		return id
	}
	pa := mkPanel("P1", true)
	pb := mkPanel("P2", true)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	geo := func(id int) (int, int, int, int) {
		g, _ := rtuiSessionGetWidget(id)
		x, _ := g["allocated_x"].(int)
		y, _ := g["allocated_y"].(int)
		w, _ := g["allocated_width"].(int)
		h, _ := g["allocated_height"].(int)
		return x, y, w, h
	}
	ax, ay, _, ah := geo(pa)
	_, by, _, _ := geo(pb)
	fake.feedInput("\x1b[<0;" + fmt.Sprint(ax+1) + ";" + fmt.Sprint(ay) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_start" {
		t.Fatalf("escape move_start = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<32;" + fmt.Sprint(ax+1) + ";" + fmt.Sprint(by) + "M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move" {
		t.Fatalf("escape move = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "move_end" || ev["cancelled"] != true {
		t.Fatalf("escape move_end = %#v, %v", ev, err)
	}
	_, ay2, _, ah2 := geo(pa)
	_, by2, _, _ := geo(pb)
	if ay2 != ay || by2 != by || ah2 != ah {
		t.Fatalf("escape did not restore panel geometry: A=(%d,%d) B y=%d", ay2, ah2, by2)
	}
}

func rtuiDesiredTestCell(x, y int) rtuiCell {
	s := rtuiActiveSession()
	return s.renderer.desired.cells[y*s.renderer.width+x]
}

func TestRTUIANSIArtCanvasAndBackground(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(60, 16)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	rows := rtuiParseANSIArt("\x1b[31mR\x1b[1;38;2;1;2;3mT\x1b[0m\n\x1b[44;39mB\x1b[0m")
	if len(rows) != 2 {
		t.Fatalf("ANSI parser rows = %d, want 2: %#v", len(rows), rows)
	}
	first, _ := rows[0].([]any)
	second, _ := rows[1].([]any)
	if len(first) != 2 || len(second) != 1 {
		t.Fatalf("ANSI parser cells = %#v / %#v", rows[0], rows[1])
	}
	rCell := first[0].(map[string]any)
	tCell := first[1].(map[string]any)
	bCell := second[0].(map[string]any)
	if rCell["glyph"] != "R" || rCell["fg"] != int(rtuiColorIndexed(1)) {
		t.Fatalf("ANSI red cell = %#v", rCell)
	}
	if tCell["glyph"] != "T" || tCell["bold"] != true || tCell["fg"] != int(rtuiColorRGB(1, 2, 3)) {
		t.Fatalf("ANSI truecolor bold cell = %#v", tCell)
	}
	if bCell["glyph"] != "B" || bCell["bg"] != int(rtuiColorIndexed(4)) || bCell["fg"] != nil {
		t.Fatalf("ANSI bg cell = %#v", bCell)
	}
	brightRows := rtuiParseANSIArt("\x1b[1;33mA\x1b[0m\x1b[1;43;33m░\x1b[22;43;33m▒")
	brightRow, _ := brightRows[0].([]any)
	if len(brightRow) != 3 {
		t.Fatalf("ANSI bold-bright row = %#v", brightRows)
	}
	boldCell := brightRow[0].(map[string]any)
	shadeCell := brightRow[1].(map[string]any)
	normalCell := brightRow[2].(map[string]any)
	if boldCell["fg"] != int(rtuiColorIndexed(11)) || boldCell["bold"] != true {
		t.Fatalf("ANSI bold-yellow cell = %#v", boldCell)
	}
	if shadeCell["fg"] != int(rtuiColorIndexed(11)) || shadeCell["bg"] != int(rtuiColorIndexed(3)) || shadeCell["bold"] != true {
		t.Fatalf("ANSI bold shade cell = %#v", shadeCell)
	}
	if normalCell["fg"] != int(rtuiColorIndexed(3)) || normalCell["bg"] != int(rtuiColorIndexed(3)) || normalCell["bold"] != nil {
		t.Fatalf("ANSI restored yellow cell = %#v", normalCell)
	}
	cpRows := rtuiParseANSIArt("\x1b[2C" + string([]byte{0xdb, 0xdb}))
	cpRow, _ := cpRows[0].([]any)
	if len(cpRow) != 4 {
		t.Fatalf("ANSI CP437/cursor-forward row = %#v", cpRows)
	}
	if cpRow[0].(map[string]any)["glyph"] != " " || cpRow[2].(map[string]any)["glyph"] != "█" {
		t.Fatalf("ANSI CP437/cursor-forward cells = %#v", cpRow)
	}
	// SAUCE metadata dimensions wrap/truncate art to the original screen grid.
	sauce := make([]byte, 128)
	copy(sauce, []byte("SAUCE00"))
	sauce[96], sauce[97] = 3, 0
	sauce[98], sauce[99] = 2, 0
	if w, h := rtuiParseSAUCEMetadata(sauce); w != 3 || h != 2 {
		t.Fatalf("SAUCE metadata = %dx%d, want 3x2", w, h)
	}
	raw := append([]byte("ABCDE\r\nFGHIJ\r\nKLMNO\r\n"), 0x1a)
	raw = append(raw, sauce...)
	bounded, err := rtuiParseANSIArtBytes(raw, "utf8")
	if err != nil {
		t.Fatal(err)
	}
	if len(bounded) != 2 {
		t.Fatalf("SAUCE bounded rows = %d, want 2", len(bounded))
	}
	row0, _ := bounded[0].([]any)
	row1, _ := bounded[1].([]any)
	if len(row0) != 3 || len(row1) != 3 || row0[0].(map[string]any)["glyph"] != "A" || row1[1].(map[string]any)["glyph"] != "E" || row1[2].(map[string]any)["glyph"] != " " {
		t.Fatalf("SAUCE wrapped rows = %#v", bounded)
	}
	cursorRows := rtuiParseANSIArt("AAAA\r\nBBBB\x1b[AXX")
	if len(cursorRows) < 2 {
		t.Fatalf("ANSI cursor rows = %#v", cursorRows)
	}
	cr0, _ := cursorRows[0].([]any)
	if len(cr0) != 6 || cr0[4].(map[string]any)["glyph"] != "X" || cr0[5].(map[string]any)["glyph"] != "X" {
		t.Fatalf("ANSI cursor-up overwrite row = %#v", cr0)
	}
	wrappedArt := rtuiParseANSIArtDecoded("ABCDE", 3, 2)
	wr0, _ := wrappedArt[0].([]any)
	wr1, _ := wrappedArt[1].([]any)
	if len(wr0) != 3 || len(wr1) != 3 || wr0[2].(map[string]any)["glyph"] != "C" || wr1[0].(map[string]any)["glyph"] != "D" || wr1[2].(map[string]any)["glyph"] != " " {
		t.Fatalf("ANSI autowrap rows = %#v", wrappedArt)
	}
	for _, malformed := range []string{
		"\x1b[999999;1HX",
		"\x1b[999999CX",
		"\x1b[1;999999HX",
		"\x1b[999999dX",
	} {
		if got, err := rtuiParseANSIArtWithEncoding(malformed, "utf8"); err == nil || got != nil {
			t.Fatalf("malformed ANSI %q = %#v, %v; want limit error", malformed, got, err)
		}
	}
	insertRows, err := rtuiParseANSIArtWithEncoding("\x1b[999999@X", "utf8")
	if err != nil {
		t.Fatalf("clamped ANSI insert error = %v", err)
	}
	insertRow, _ := insertRows[0].([]any)
	if len(insertRow) != rtuiMaxANSIArtWidth || insertRow[0].(map[string]any)["glyph"] != "X" {
		t.Fatalf("clamped ANSI insert row len/glyph = %d/%#v", len(insertRow), insertRow[0])
	}
	fullWidthText := strings.Repeat("A", rtuiMaxANSIArtWidth) + "\x1b[1G\x1b[2@"
	fullWidthRows, err := rtuiParseANSIArtWithEncoding(fullWidthText, "utf8")
	if err != nil {
		t.Fatalf("full-width dynamic insert error = %v", err)
	}
	fullWidthRow, _ := fullWidthRows[0].([]any)
	if len(fullWidthRow) != rtuiMaxANSIArtWidth || fullWidthRow[0].(map[string]any)["glyph"] != " " || fullWidthRow[1].(map[string]any)["glyph"] != " " || fullWidthRow[rtuiMaxANSIArtWidth-1].(map[string]any)["glyph"] != "A" {
		t.Fatalf("full-width dynamic insert row len/edge = %d/%#v/%#v", len(fullWidthRow), fullWidthRow[0], fullWidthRow[len(fullWidthRow)-1])
	}
	badSauce := make([]byte, 128)
	copy(badSauce, []byte("SAUCE00"))
	badSauce[96], badSauce[97] = 0xe8, 0x03
	badSauce[98], badSauce[99] = 0xe8, 0x03
	badRaw := append([]byte("A\x1a"), badSauce...)
	if got, err := rtuiParseANSIArtBytes(badRaw, "utf8"); err == nil || got != nil {
		t.Fatalf("oversized SAUCE result = %#v, %v; want limit error", got, err)
	}
	if !rtuiANSIDimensionsValid(512, 512) || rtuiANSIDimensionsValid(512, 513) || rtuiANSIDimensionsValid(0, 5000) {
		t.Fatal("ANSI dimension budget boundary mismatch")
	}

	assertWideRow := func(row []any) {
		t.Helper()
		for i, raw := range row {
			if _, ok := raw.(rtuiANSIContinuation); ok {
				if i == 0 || rtuiANSICellWidth(row[i-1]) != 2 {
					t.Fatalf("orphan ANSI continuation at %d: %#v", i, row)
				}
				continue
			}
			if rtuiANSICellWidth(raw) == 2 {
				if i+1 >= len(row) {
					t.Fatalf("truncated wide ANSI cell at %d: %#v", i, row)
				}
				if _, ok := row[i+1].(rtuiANSIContinuation); !ok {
					t.Fatalf("wide ANSI cell without continuation at %d: %#v", i, row)
				}
			}
		}
	}
	wideEmu := newRTUIANSIEmulator(0, 0)
	wideEmu.writePrintable("界", 2)
	wideEmu.cx = 0
	wideEmu.insertChars(1)
	assertWideRow(wideEmu.rows[0])
	if len(wideEmu.rows[0]) != 3 || rtuiANSICellWidth(wideEmu.rows[0][1]) != 2 {
		t.Fatalf("wide insert at base = %#v", wideEmu.rows[0])
	}
	wideEmu = newRTUIANSIEmulator(0, 0)
	wideEmu.writePrintable("界", 2)
	wideEmu.cx = 1
	wideEmu.insertChars(1)
	assertWideRow(wideEmu.rows[0])
	for i, raw := range wideEmu.rows[0] {
		if _, ok := raw.(rtuiANSIContinuation); ok || rtuiANSICellWidth(raw) != 1 {
			t.Fatalf("wide insert at continuation cell %d = %#v", i, wideEmu.rows[0])
		}
	}
	wideEmu = newRTUIANSIEmulator(0, 0)
	wideEmu.writePrintable("界", 2)
	wideEmu.cx = 0
	wideEmu.deleteChars(1)
	assertWideRow(wideEmu.rows[0])
	for i, raw := range wideEmu.rows[0] {
		if _, ok := raw.(rtuiANSIContinuation); ok || rtuiANSICellWidth(raw) != 1 {
			t.Fatalf("wide delete at base cell %d = %#v", i, wideEmu.rows[0])
		}
	}
	wideEmu = newRTUIANSIEmulator(0, 0)
	wideEmu.writePrintable("界", 2)
	wideEmu.cx = 1
	wideEmu.deleteChars(1)
	assertWideRow(wideEmu.rows[0])
	truncatedWide := rtuiParseANSIArtDecoded("a界\x1b[1G\x1b[1@", 3, 1)
	truncRow, _ := truncatedWide[0].([]any)
	if len(truncRow) != 3 || truncRow[0].(map[string]any)["glyph"] != " " || truncRow[1].(map[string]any)["glyph"] != "a" || truncRow[2].(map[string]any)["glyph"] != " " {
		t.Fatalf("wide right-edge truncation = %#v", truncRow)
	}
	wideEmu = newRTUIANSIEmulator(0, 0)
	wideEmu.writePrintable("界", 2)
	wideEmu.cx = 1
	wideEmu.writePrintable("X", 1)
	assertWideRow(wideEmu.rows[0])
	if rtuiANSICellWidth(wideEmu.rows[0][1]) != 1 || wideEmu.rows[0][1].(map[string]any)["glyph"] != "X" {
		t.Fatalf("wide overwrite at continuation = %#v", wideEmu.rows[0])
	}
	wideEmu = newRTUIANSIEmulator(0, 0)
	wideEmu.writePrintable("A", 1)
	wideEmu.cx = 0
	wideEmu.writePrintable("界", 2)
	assertWideRow(wideEmu.rows[0])
	combGap := rtuiParseANSIArtDecoded("A\x1b[3G\u0301", 0, 0)
	combGapRow, _ := combGap[0].([]any)
	if len(combGapRow) != 1 || combGapRow[0].(map[string]any)["glyph"] != "A" {
		t.Fatalf("combining mark attached across gap = %#v", combGapRow)
	}
	combWide := rtuiParseANSIArtDecoded("界\u0301", 0, 0)
	combWideRow, _ := combWide[0].([]any)
	if len(combWideRow) != 1 || combWideRow[0].(map[string]any)["glyph"] != "界\u0301" {
		t.Fatalf("combining mark on wide cell = %#v", combWideRow)
	}

	canvas, _ := rtuiSessionCreateWidget("canvas")
	if err := rtuiSessionSetWidget(canvas, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 4,
		"ansi": "\x1b[31mR\x1b[1;38;2;1;2;3mT\x1b[0m\n\x1b[44;39mB\x1b[0m",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, canvas)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	cell := rtuiDesiredTestCell(0, 0)
	if cell.glyph != "R" || cell.fg != rtuiColorIndexed(1) {
		t.Fatalf("canvas ANSI red cell = %#v", cell)
	}
	cell = rtuiDesiredTestCell(1, 0)
	if cell.glyph != "T" || cell.fg != rtuiColorRGB(1, 2, 3) || cell.attr&rtuiAttrBold == 0 {
		t.Fatalf("canvas ANSI bold RGB cell = %#v", cell)
	}
	cell = rtuiDesiredTestCell(0, 1)
	if cell.glyph != "B" || cell.bg != rtuiColorIndexed(4) {
		t.Fatalf("canvas ANSI background cell = %#v", cell)
	}

	// Center unscaled art inside a larger canvas.
	if err := rtuiSessionSetWidget(canvas, map[string]any{
		"width": 10, "height": 5, "items": []any{"AA", "BB"},
		"art_fit": "none", "art_align": "center", "art_valign": "middle",
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if got := rtuiDesiredTestCell(4, 1).glyph; got != "A" {
		t.Fatalf("centered canvas top-left = %q, want A", got)
	}
	if got := rtuiDesiredTestCell(5, 2).glyph; got != "B" {
		t.Fatalf("centered canvas bottom-right = %q, want B", got)
	}

	// Contain scales a 2x2 art grid to 6x6 with nearest-neighbor cell repeats.
	if err := rtuiSessionSetWidget(canvas, map[string]any{
		"width": 6, "height": 6, "items": []any{"AB", "CD"},
		"art_fit": "contain", "art_align": "left", "art_valign": "top",
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	for _, probe := range []struct {
		x, y int
		want string
	}{
		{0, 0, "A"}, {2, 0, "A"}, {3, 0, "B"}, {5, 5, "D"},
	} {
		if got := rtuiDesiredTestCell(probe.x, probe.y).glyph; got != probe.want {
			t.Fatalf("contain canvas cell (%d,%d) = %q, want %q", probe.x, probe.y, got, probe.want)
		}
	}
	if err := rtuiSessionSetWidget(canvas, map[string]any{
		"width": 6, "height": 4, "items": []any{"AB", "CD"},
		"art_fit": "none", "art_align": "left", "art_valign": "top",
		"art_offset_x": 0, "art_offset_y": 1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if got := rtuiDesiredTestCell(0, 0).glyph; got != "C" {
		t.Fatalf("offset canvas pan cell = %q, want C", got)
	}

	// ANSI background centered and stretched inside a panel.
	bg, _ := rtuiSessionCreateWidget("panel")
	if err := rtuiSessionSetWidget(bg, map[string]any{
		"x": 25, "y": 1, "width": 20, "height": 5,
		"background_ansi": "\x1b[32mX\x1b[0m", "background_fit": "none",
		"background_align": "center", "background_valign": "middle",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, bg)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	cell = rtuiDesiredTestCell(24+9, 2)
	if cell.glyph != "X" || cell.fg != rtuiColorIndexed(2) {
		t.Fatalf("centered ANSI background cell = %#v", cell)
	}

	if err := rtuiSessionSetWidget(bg, map[string]any{
		"background_ansi": "AB", "background_fit": "stretch",
		"background_align": "left", "background_valign": "top",
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if got := rtuiDesiredTestCell(24+5, 2).glyph; got != "A" {
		t.Fatalf("stretched background left cell = %q, want A", got)
	}
	if got := rtuiDesiredTestCell(24+15, 2).glyph; got != "B" {
		t.Fatalf("stretched background right cell = %q, want B", got)
	}

	if err := rtuiSessionSetWidget(bg, map[string]any{
		"background_art": []any{[]any{map[string]any{"glyph": "Y", "style_role": "warning"}}},
		"background_fit": "tile", "background_align": "left", "background_valign": "top",
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if got := rtuiDesiredTestCell(24+1, 1).glyph; got != "Y" {
		t.Fatalf("tiled background_art cell = %q, want Y", got)
	}
}

func TestRTUIANSIArtHelperFunctions(t *testing.T) {
	buildStandardLib()
	artFn, ok := lookupActiveStdCategoryFunction("rt::ansi_art")
	if !ok || artFn == nil {
		t.Fatal("rt::ansi_art not registered")
	}
	fileFn, ok := lookupActiveStdCategoryFunction("rt::ansi_art_file")
	if !ok || fileFn == nil {
		t.Fatal("rt::ansi_art_file not registered")
	}
	ret, err := artFn("rt", 0, nil, "\x1b[31m{\x1b[0m")
	if err != nil {
		t.Fatal(err)
	}
	rows, ok := ret.([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("rt::ansi_art result = %#v", ret)
	}
	row, ok := rows[0].([]any)
	if !ok || len(row) != 1 {
		t.Fatalf("rt::ansi_art row = %#v", rows[0])
	}
	cell, ok := row[0].(map[string]any)
	if !ok || cell["glyph"] != "{" || cell["fg"] != int(rtuiColorIndexed(1)) {
		t.Fatalf("rt::ansi_art cell = %#v", row[0])
	}
	path := filepath.Join(t.TempDir(), "art.ans")
	if err := os.WriteFile(path, []byte("\x1b[34mZ\x1b[0m\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ret, err = fileFn("rt", 0, nil, path)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ = ret.([]any)
	if len(rows) != 1 {
		t.Fatalf("rt::ansi_art_file rows = %#v, want one row", ret)
	}
	if _, err := fileFn("rt", 0, nil, filepath.Join(t.TempDir(), "missing.ans")); err == nil {
		t.Fatal("rt::ansi_art_file should fail for missing file")
	}
	cpPath := filepath.Join(t.TempDir(), "cp437.ans")
	if err := os.WriteFile(cpPath, []byte{0x1b, '[', '3', '1', 'm', 0xdb, 0x1b, '[', '0', 'm'}, 0o600); err != nil {
		t.Fatal(err)
	}
	ret, err = fileFn("rt", 0, nil, cpPath, "cp437")
	if err != nil {
		t.Fatal(err)
	}
	rows, _ = ret.([]any)
	cpRow, _ := rows[0].([]any)
	if len(cpRow) != 1 || cpRow[0].(map[string]any)["glyph"] != "█" || cpRow[0].(map[string]any)["fg"] != int(rtuiColorIndexed(1)) {
		t.Fatalf("rt::ansi_art_file CP437 result = %#v", ret)
	}
}

func TestRTUIMenuActivateOnSelect(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	menu, _ := rtuiSessionCreateWidget("menu")
	if err := rtuiSessionSetWidget(menu, map[string]any{
		"x": 1, "y": 1, "width": 18, "height": 3, "activate_on_select": true,
		"items": []any{
			map[string]any{"label": "Alpha", "command": "alpha"},
			map[string]any{"label": "Beta", "command": "beta"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, menu)
	if ok, err := rtuiSessionFocus(menu); err != nil || !ok {
		t.Fatalf("focus menu: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	if !strings.Contains(out, "Alpha") || strings.Contains(out, "map[") {
		t.Fatalf("menu map item labels rendered = %q", out)
	}
	_, _ = rtuiSessionPoll(0)
	fake.writes = nil
	fake.feedInput("\x1b[<35;2;2M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "mouse" {
		t.Fatalf("menu hover move = %#v, %v", ev, err)
	}
	if got, _ := rtuiSessionGetWidget(menu); got["selected"] != 1 {
		t.Fatalf("menu hover selected = %#v, want 1", got["selected"])
	}
	if !strings.Contains(strings.Join(fake.writes, ""), "› Beta") {
		t.Fatalf("menu hover did not render selection on Beta: %q", strings.Join(fake.writes, ""))
	}
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "hover_enter" || ev["widget"] != menu {
		t.Fatalf("menu hover_enter = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;2;2M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "activate" || ev["widget"] != menu {
		t.Fatalf("menu activate_on_select click = %#v, %v", ev, err)
	}
	if val, ok := ev["value"].(map[string]any); !ok || val["command"] != "beta" {
		t.Fatalf("menu activate_on_select value = %#v", ev["value"])
	}
	fake.feedInput("\x1b[<0;2;2m")
	_, _ = rtuiSessionPoll(100)
}

func TestRTUITreeMouseWheel(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	items := make([]any, 0, 8)
	for i := 0; i < 8; i++ {
		items = append(items, fmt.Sprintf("node%d", i))
	}
	tree, _ := rtuiSessionCreateWidget("tree")
	if err := rtuiSessionSetWidget(tree, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 3, "items": items,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, tree)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[<65;2;2M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["widget"] != tree || ev["index"] != 3 || ev["text"] != "node3" {
		t.Fatalf("tree wheel down = %#v, %v", ev, err)
	}
	fake.writes = nil
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	if !strings.Contains(out, "node1") || !strings.Contains(out, "node3") || strings.Contains(out, "node0") {
		t.Fatalf("tree wheel did not scroll viewport: %q", out)
	}
	fake.feedInput("\x1b[<64;2;2M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 0 || ev["text"] != "node0" {
		t.Fatalf("tree wheel up = %#v, %v", ev, err)
	}
	for i := 0; i < 4; i++ {
		fake.feedInput("\x1b[<65;2;2M")
		if _, err := rtuiSessionPoll(100); err != nil {
			t.Fatalf("tree wheel repeat %d: %v", i, err)
		}
	}
	if got, _ := rtuiSessionGetWidget(tree); got["selected"] != 7 {
		t.Fatalf("tree wheel clamped selection = %#v", got["selected"])
	}
}

func TestRTUITreeScrolledMouseSelectionAndViewport(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	tree, _ := rtuiSessionCreateWidget("tree")
	items := make([]any, 0, 20)
	for i := 0; i < 20; i++ {
		items = append(items, fmt.Sprintf("node%02d", i))
	}
	if err := rtuiSessionSetWidget(tree, map[string]any{
		"x": 1, "y": 3, "width": 30, "height": 6,
		"items": items,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, tree)
	if ok, err := rtuiSessionFocus(tree); err != nil || !ok {
		t.Fatalf("focus tree: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	// Move to the last node; viewport should scroll to keep it visible.
	fake.feedInput("\x1b[F")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 19 {
		t.Fatalf("tree end key = %#v, %v", ev, err)
	}
	g, _ := rtuiSessionGetWidget(tree)
	if g["selected"] != 19 || g["scroll"] != 14 {
		t.Fatalf("tree after end = selected %v scroll %v, want 19/14", g["selected"], g["scroll"])
	}
	// Click the top visible node (index 14) while scrolled.
	fake.feedInput("\x1b[<0;5;3M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 14 {
		t.Fatalf("scrolled tree click = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(tree)
	if g["selected"] != 14 || g["scroll"] != 14 {
		t.Fatalf("clicked tree moved viewport: selected %v scroll %v", g["selected"], g["scroll"])
	}
	// Click another visible row; viewport must remain unchanged.
	fake.feedInput("\x1b[<0;5;4M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 15 {
		t.Fatalf("scrolled tree second click = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(tree)
	if g["selected"] != 15 || g["scroll"] != 14 {
		t.Fatalf("second click moved viewport: selected %v scroll %v", g["selected"], g["scroll"])
	}
	// Repeated programmatic selected update with same value must not reset scroll.
	if err := rtuiSessionSetWidget(tree, map[string]any{"selected": 15}); err != nil {
		t.Fatal(err)
	}
	g, _ = rtuiSessionGetWidget(tree)
	if g["scroll"] != 14 {
		t.Fatalf("tree same selected reset scroll: %v", g["scroll"])
	}
	// Programmatic selection far away ensures visibility.
	if err := rtuiSessionSetWidget(tree, map[string]any{"selected": 2}); err != nil {
		t.Fatal(err)
	}
	g, _ = rtuiSessionGetWidget(tree)
	if g["selected"] != 2 || g["scroll"] != 2 {
		t.Fatalf("tree programmatic selection visibility = selected %v scroll %v", g["selected"], g["scroll"])
	}
	// Mouse click preserves a non-zero scroll even after direct viewport update.
	if err := rtuiSessionSetWidget(tree, map[string]any{"scroll": 12}); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("\x1b[<0;5;3M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 12 {
		t.Fatalf("tree click after scroll option = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(tree)
	if g["selected"] != 12 || g["scroll"] != 12 {
		t.Fatalf("tree scroll option click = selected %v scroll %v", g["selected"], g["scroll"])
	}
}

func TestRTUIListScrolledMouseSelectionAndViewport(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	list, _ := rtuiSessionCreateWidget("select_list")
	items := make([]any, 0, 20)
	for i := 0; i < 20; i++ {
		items = append(items, fmt.Sprintf("item%02d", i))
	}
	if err := rtuiSessionSetWidget(list, map[string]any{
		"x": 1, "y": 3, "width": 30, "height": 4,
		"items": items,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, list)
	if ok, err := rtuiSessionFocus(list); err != nil || !ok {
		t.Fatalf("focus list: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[F")
	if _, err := rtuiSessionPoll(100); err != nil {
		t.Fatal(err)
	}
	g, _ := rtuiSessionGetWidget(list)
	if g["selected"] != 19 || g["scroll"] != 16 {
		t.Fatalf("list after end = selected %v scroll %v, want 19/16", g["selected"], g["scroll"])
	}
	fake.feedInput("\x1b[<0;5;3M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["index"] != 16 {
		t.Fatalf("scrolled list click = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(list)
	if g["selected"] != 16 || g["scroll"] != 16 {
		t.Fatalf("clicked list moved viewport: selected %v scroll %v", g["selected"], g["scroll"])
	}
	if err := rtuiSessionSetWidget(list, map[string]any{"selected": 16}); err != nil {
		t.Fatal(err)
	}
	g, _ = rtuiSessionGetWidget(list)
	if g["scroll"] != 16 {
		t.Fatalf("list same selected reset scroll: %v", g["scroll"])
	}
	if err := rtuiSessionSetWidget(list, map[string]any{"selected": 2}); err != nil {
		t.Fatal(err)
	}
	g, _ = rtuiSessionGetWidget(list)
	if g["selected"] != 2 || g["scroll"] != 2 {
		t.Fatalf("list programmatic selection visibility = selected %v scroll %v", g["selected"], g["scroll"])
	}
}

func TestRTUIFuzzyScrolledMouseSelectionAndViewport(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	palette, _ := rtuiSessionCreateWidget("command_palette")
	items := make([]any, 0, 20)
	for i := 0; i < 20; i++ {
		items = append(items, map[string]any{
			"label":   fmt.Sprintf("Item %02d", i),
			"command": fmt.Sprintf("cmd%02d", i),
		})
	}
	if err := rtuiSessionSetWidget(palette, map[string]any{
		"x": 1, "y": 3, "width": 30, "height": 6,
		"items": items,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, palette)
	if ok, err := rtuiSessionFocus(palette); err != nil || !ok {
		t.Fatalf("focus palette: %v %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	// Move to the last entry; ensure visible moves the list viewport.
	if err := rtuiSessionSetWidget(palette, map[string]any{"selected": 19}); err != nil {
		t.Fatal(err)
	}
	g, _ := rtuiSessionGetWidget(palette)
	if g["selected"] != 19 || g["scroll"] != 15 {
		t.Fatalf("palette selected far = selected %v scroll %v, want 19/15", g["selected"], g["scroll"])
	}
	// Click the first visible list row (after the query line).
	fake.feedInput("\x1b[<0;5;4M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "activate" || ev["index"] != 15 {
		t.Fatalf("scrolled palette click = %#v, %v", ev, err)
	}
	g, _ = rtuiSessionGetWidget(palette)
	if g["selected"] != 15 || g["scroll"] != 15 {
		t.Fatalf("clicked palette moved viewport: selected %v scroll %v", g["selected"], g["scroll"])
	}
	// Repeated selected update keeps the viewport.
	if err := rtuiSessionSetWidget(palette, map[string]any{"selected": 15}); err != nil {
		t.Fatal(err)
	}
	g, _ = rtuiSessionGetWidget(palette)
	if g["scroll"] != 15 {
		t.Fatalf("palette same selected reset scroll: %v", g["scroll"])
	}
	// Typing resets the filtered viewport to the top.
	fake.feedInput("x")
	_, _ = rtuiSessionPoll(100)
	g, _ = rtuiSessionGetWidget(palette)
	if g["scroll"] != 0 {
		t.Fatalf("palette typing did not reset scroll: %v", g["scroll"])
	}
}

func rtuiTestDisplayLines(t *testing.T) []string {
	t.Helper()
	var out []string
	err := rtuiWithSession(func(s *rtuiSession) error {
		b := s.renderer.displayed
		for y := 0; y < b.height; y++ {
			var row strings.Builder
			for x := 0; x < b.width; x++ {
				g := b.cellAt(x, y).glyph
				if g == "" {
					g = " "
				}
				row.WriteString(g)
			}
			out = append(out, row.String())
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRTUITooltipWrapsAndFitsTerminal(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	if err := rtuiSessionSetWidget(0, map[string]any{"tooltip_delay_ms": 0}); err != nil {
		t.Fatal(err)
	}
	longTip := "Header line\nalpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi rho sigma tau upsilon"
	target, _ := rtuiSessionCreateWidget("label")
	if err := rtuiSessionSetWidget(target, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 1,
		"text": "target", "tooltip": longTip,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, target)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("\x1b[<35;3;1M")
	_, _ = rtuiSessionPoll(100)
	_, _ = rtuiSessionPoll(100)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	rows := rtuiTestDisplayLines(t)
	screen := strings.Join(rows, "\n")
	for _, word := range []string{"Header", "line", "alpha", "beta", "gamma", "tau", "upsilon"} {
		if !strings.Contains(screen, word) {
			t.Fatalf("wrapped tooltip missing %q:\n%s", word, screen)
		}
	}
	topRow, bottomRow := -1, -1
	for y, row := range rows {
		if strings.Contains(row, "╭") && strings.Contains(row, "╮") {
			topRow = y
			if idx := strings.Index(row, "╭"); idx < 1 {
				t.Fatalf("tooltip left margin = %d:\n%s", idx, screen)
			}
		}
		if strings.Contains(row, "╰") && strings.Contains(row, "╯") {
			bottomRow = y
		}
	}
	if topRow < 1 || bottomRow < 0 || bottomRow >= len(rows)-1 || bottomRow-topRow < 3 {
		t.Fatalf("tooltip box rows top=%d bottom=%d:\n%s", topRow, bottomRow, screen)
	}
}

func TestRTUITooltipTruncatesOnSmallTerminal(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(22, 6)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	if err := rtuiSessionSetWidget(0, map[string]any{"tooltip_delay_ms": 0}); err != nil {
		t.Fatal(err)
	}
	target, _ := rtuiSessionCreateWidget("label")
	if err := rtuiSessionSetWidget(target, map[string]any{
		"x": 1, "y": 1, "width": 10, "height": 1,
		"text": "target", "tooltip": strings.Repeat("longword ", 40),
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, target)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	fake.feedInput("\x1b[<35;3;1M")
	_, _ = rtuiSessionPoll(100)
	_, _ = rtuiSessionPoll(100)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	rows := rtuiTestDisplayLines(t)
	screen := strings.Join(rows, "\n")
	if !strings.Contains(screen, "…") {
		t.Fatalf("oversized tooltip not truncated:\n%s", screen)
	}
	topRow, bottomRow := -1, -1
	for y, row := range rows {
		if strings.Contains(row, "╭") && strings.Contains(row, "╮") {
			topRow = y
		}
		if strings.Contains(row, "╰") && strings.Contains(row, "╯") {
			bottomRow = y
		}
	}
	if topRow < 1 || bottomRow < 0 || bottomRow >= len(rows)-1 || bottomRow-topRow+1 > len(rows)-2 {
		t.Fatalf("small-terminal tooltip box overflow top=%d bottom=%d:\n%s", topRow, bottomRow, screen)
	}
}

func TestRTUIMenubarMouseHoverUpdatesHighlight(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 14)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	items := []any{
		map[string]any{
			"label": "File",
			"items": []any{
				map[string]any{"label": "New", "command": "new"},
				map[string]any{
					"label": "Recent",
					"items": []any{
						map[string]any{"label": "notes.txt", "command": "recent:notes"},
						map[string]any{"separator": true},
						map[string]any{"label": "Disabled", "command": "disabled", "enabled": false},
						map[string]any{"label": "report.md", "command": "recent:report"},
					},
				},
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
	if err := rtuiSessionSetWidget(mb, map[string]any{"x": 1, "y": 1, "width": 40, "height": 1, "items": items}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, mb)
	if ok, err := rtuiSessionFocus(mb); err != nil || !ok {
		t.Fatalf("focus menubar: %v, %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\x1b[B")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "open" {
		t.Fatalf("menubar open = %#v", ev)
	}
	pathOf := func() string {
		g, _ := rtuiSessionGetWidget(mb)
		return fmt.Sprint(g["menu_path"])
	}
	popups := func() []rtuiMenuPopup {
		var out []rtuiMenuPopup
		_ = rtuiWithSession(func(s *rtuiSession) error {
			out = rtuiMenuBuildPopups(s.widgets[mb], s.theme, 50, 14)
			return nil
		})
		return out
	}
	move := func(x, y int) {
		fake.feedInput(fmt.Sprintf("\x1b[<35;%d;%dM", x+1, y+1))
		_, _ = rtuiSessionPoll(20)
		if err := rtuiSessionRender(); err != nil {
			t.Fatal(err)
		}
	}
	p := popups()
	if len(p) != 1 {
		t.Fatalf("initial popups = %d", len(p))
	}
	// Hover Recent (second row) opens its submenu and updates path.
	move(p[0].content.x+1, p[0].content.y+1)
	if got := pathOf(); got != "[1 0]" {
		t.Fatalf("hover Recent menu_path = %s, want [1 0]", got)
	}
	p = popups()
	if len(p) != 2 {
		t.Fatalf("submenu popups = %d, want 2", len(p))
	}
	// Separator and disabled items must not become the highlighted choice.
	move(p[1].content.x+1, p[1].content.y+1)
	if got := pathOf(); got != "[1 0]" {
		t.Fatalf("hover separator menu_path = %s, want [1 0]", got)
	}
	move(p[1].content.x+1, p[1].content.y+2)
	if got := pathOf(); got != "[1 0]" {
		t.Fatalf("hover disabled menu_path = %s, want [1 0]", got)
	}
	move(p[1].content.x+1, p[1].content.y+3)
	if got := pathOf(); got != "[1 3]" {
		t.Fatalf("hover report.md menu_path = %s, want [1 3]", got)
	}
	// Hovering another top-level item switches the open menu.
	p = popups()
	top := func() []rtuiRect {
		var out []rtuiRect
		_ = rtuiWithSession(func(s *rtuiSession) error {
			out = rtuiMenuTopRects(s.widgets[mb], s.theme)
			return nil
		})
		return out
	}()
	move(top[1].x+1, top[1].y)
	g, _ := rtuiSessionGetWidget(mb)
	if g["open"] != true || g["selected"] != 1 || pathOf() != "[0]" {
		t.Fatalf("top-level hover state = open %v selected %v path %s", g["open"], g["selected"], pathOf())
	}
	// Moving outside popup does not close the menu or change the path.
	beforePath := pathOf()
	move(45, 12)
	g, _ = rtuiSessionGetWidget(mb)
	if g["open"] != true || pathOf() != beforePath {
		t.Fatalf("outside move changed menubar: open=%v path=%s want=%s", g["open"], pathOf(), beforePath)
	}
	// Clicking the hovered item still activates correctly.
	p = popups()
	if len(p) == 0 {
		t.Fatal("missing popup before click")
	}
	cx, cy := p[0].content.x+1, p[0].content.y
	fake.feedInput(fmt.Sprintf("\x1b[<0;%d;%dM", cx+1, cy+1))
	ev, _ := rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["command"] != "zoom" {
		t.Fatalf("menubar click after hover = %#v", ev)
	}
}

func TestRTUIDropdownMouseHoverSelectsOption(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	drop, _ := rtuiSessionCreateWidget("dropdown")
	if err := rtuiSessionSetWidget(drop, map[string]any{
		"x": 1, "y": 1, "width": 12, "height": 4,
		"items": []any{"Alpha", "Beta", "Gamma"},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, drop)
	if ok, err := rtuiSessionFocus(drop); err != nil || !ok {
		t.Fatalf("focus dropdown: %v, %v", ok, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	_, _ = rtuiSessionPoll(0)
	fake.feedInput("\r")
	if ev, _ := rtuiSessionPoll(100); ev == nil || ev["type"] != "open" {
		t.Fatalf("dropdown open = %#v", ev)
	}
	// Move over the second option (row index 1).
	fake.feedInput("\x1b[<35;2;2M")
	if _, err := rtuiSessionPoll(50); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	g, _ := rtuiSessionGetWidget(drop)
	if g["selected"] != 1 {
		t.Fatalf("dropdown hover selected = %v, want 1", g["selected"])
	}
	// Drain hover_enter queue before clicking.
	for i := 0; i < 4; i++ {
		ev, _ := rtuiSessionPoll(10)
		if ev == nil || ev["type"] != "hover_enter" {
			break
		}
	}
	// Clicking the hovered option activates it.
	fake.feedInput("\x1b[<0;2;2M")
	ev, _ := rtuiSessionPoll(100)
	if ev == nil || ev["type"] != "activate" || ev["widget"] != drop || ev["value"] != "Beta" {
		t.Fatalf("dropdown click after hover = %#v", ev)
	}
}
