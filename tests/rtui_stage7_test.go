package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

func TestRTUIChartBrailleSeriesAndFixedScale(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(44, 16)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	chart, _ := rtuiSessionCreateWidget("chart")
	values := []any{0, 2, 5, 9}
	if err := rtuiSessionSetWidget(chart, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 4,
		"chart": "braille", "min": 0, "max": 10,
		"series": []any{
			map[string]any{"values": values, "fg": int(rtuiColorRGB(0, 220, 255)), "gradient": true},
			map[string]any{"values": []any{1, 3, 2, 7}, "style_role": "error", "gradient": true},
		},
	}); err != nil {
		t.Fatalf("set braille chart: %v", err)
	}
	rtuiSessionAddWidget(0, chart)
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := fake.writes[len(fake.writes)-1]
	hasBraille := false
	for _, r := range out {
		if r >= 0x2801 && r <= 0x28ff {
			hasBraille = true
			break
		}
	}
	if !hasBraille {
		t.Fatalf("braille chart output has no braille glyphs: %q", out)
	}

	got, err := rtuiSessionGetWidget(chart)
	if err != nil {
		t.Fatal(err)
	}
	gotSeries, ok := got["series"].([]any)
	if !ok || len(gotSeries) != 2 {
		t.Fatalf("chart get series = %#v", got["series"])
	}

	if err := rtuiSessionSetWidget(chart, map[string]any{
		"chart":  "blocks",
		"series": []any{map[string]any{"values": []any{1, 4, 8, 10}, "fg": int(rtuiColorRGB(255, 100, 0)), "gradient": true}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out = fake.writes[len(fake.writes)-1]
	if !strings.Contains(out, "█") && !strings.Contains(out, "▄") {
		t.Fatalf("blocks chart output missing block glyphs: %q", out)
	}

	if err := rtuiSessionSetWidget(chart, map[string]any{
		"series": []any{map[string]any{"values": []any{1}, "style_role": "no_such_role"}},
	}); err == nil {
		t.Fatal("series with unknown style_role was accepted")
	}

	w := &rtuiWidget{min: 0, max: 10, minSet: true, maxSet: true}
	sets := []rtuiChartDrawSeries{{values: []float64{5, 20, 50}}}
	min, max := rtuiChartBounds(w, sets)
	if min != 0 || max != 10 {
		t.Fatalf("fixed chart bounds = (%v,%v), want (0,10)", min, max)
	}
	if got := rtuiChartRatio(50, min, max); got != 1 {
		t.Fatalf("clamped chart ratio = %v, want 1", got)
	}
	w = &rtuiWidget{}
	min, max = rtuiChartBounds(w, sets)
	if min != 0 || max != 50 {
		t.Fatalf("auto chart bounds = (%v,%v), want (0,50)", min, max)
	}
	cols := rtuiChartColumns([]float64{1, 9, 2, 3}, 2)
	if len(cols) != 2 || cols[0] != 9 || cols[1] != 3 {
		t.Fatalf("downsampled chart columns = %#v", cols)
	}
	if rtuiBrailleBit(0, 0) != 0x01 || rtuiBrailleBit(1, 3) != 0x80 {
		t.Fatalf("unexpected braille dot mapping: %#x %#x", rtuiBrailleBit(0, 0), rtuiBrailleBit(1, 3))
	}
}

func TestRTUIProgressGradientMeterAndChartDirection(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(48, 14)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	meter, _ := rtuiSessionCreateWidget("progress")
	if err := rtuiSessionSetWidget(meter, map[string]any{
		"x": 1, "y": 1, "width": 24, "height": 1,
		"min": 0, "max": 100, "value": 58,
		"format": "none", "gradient": true,
		"gradient_roles": []any{"success", "warning", "error"},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, meter)
	chart, _ := rtuiSessionCreateWidget("chart")
	if err := rtuiSessionSetWidget(chart, map[string]any{
		"x": 1, "y": 3, "width": 20, "height": 4,
		"chart": "braille", "direction": "down",
		"values": []any{1, 4, 8, 3},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, chart)
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := fake.writes[len(fake.writes)-1]
	if !strings.Contains(out, "■") {
		t.Fatalf("gradient meter output missing meter glyph: %q", out)
	}
	if strings.Contains(out, "█") {
		t.Fatalf("gradient meter unexpectedly used plain block glyph: %q", out)
	}
	for _, partial := range []string{"▏", "▎", "▍", "▌", "▋", "▊", "▉"} {
		if strings.Contains(out, partial) {
			t.Fatalf("gradient meter unexpectedly used partial glyph %q: %q", partial, out)
		}
	}
	got, err := rtuiSessionGetWidget(chart)
	if err != nil {
		t.Fatal(err)
	}
	if got["direction"] != "ttb" {
		t.Fatalf("down chart direction = %v, want ttb", got["direction"])
	}

	coreChart, _ := rtuiSessionCreateWidget("chart")
	if err := rtuiSessionSetWidget(coreChart, map[string]any{
		"x": 1, "y": 8, "width": 20, "height": 1,
		"chart": "braille", "min": 0, "max": 100,
		"values": []any{10, 40, 80, 30, 60},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, coreChart)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out = fake.writes[len(fake.writes)-1]
	hasCoreBraille := false
	for _, r := range out {
		if r >= 0x2801 && r <= 0x28ff {
			hasCoreBraille = true
			break
		}
	}
	if !hasCoreBraille {
		t.Fatalf("height-1 core chart missing braille glyphs: %q", out)
	}
}

func TestRTUITableSortScrollAndChartPlaceholder(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(60, 14)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	chart, _ := rtuiSessionCreateWidget("chart")
	if err := rtuiSessionSetWidget(chart, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 1,
		"chart": "braille", "graph_background": true,
		"empty_role": "muted",
		"values":     []any{0, 0, 0, 0},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, chart)

	table, _ := rtuiSessionCreateWidget("table")
	rows := []any{}
	for i := 0; i < 10; i++ {
		rows = append(rows, []any{fmt.Sprintf("r%d", i), fmt.Sprintf("%d", i)})
	}
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 3, "width": 30, "height": 6,
		"headers": []any{"A", "B"}, "rows": rows,
		"sortable": true, "sort_column": 0, "sort_desc": false,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := fake.writes[len(fake.writes)-1]
	if !strings.Contains(out, "⣀") {
		t.Fatalf("chart placeholder baseline missing: %q", out)
	}
	if !strings.Contains(out, "▲") {
		t.Fatalf("sorted table header indicator missing: %q", out)
	}
	if !strings.Contains(out, "█") && !strings.Contains(out, "░") {
		t.Fatalf("table scrollbar missing: %q", out)
	}

	// Click the second column header.
	fake.feedInput("\x1b[<0;7;3M")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "sort" || ev["column"] != 1 || ev["descending"] != true {
		t.Fatalf("table header sort = %#v, %v", ev, err)
	}
	fake.feedInput("\x1b[<0;7;3M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "sort" || ev["column"] != 1 || ev["descending"] != false {
		t.Fatalf("table header sort toggle = %#v, %v", ev, err)
	}

	// Mouse wheel scrolls the table selection down.
	fake.feedInput("\x1b[<65;5;6M")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["widget"] != table || ev["index"] != 3 {
		t.Fatalf("table wheel scroll = %#v, %v", ev, err)
	}
}

func TestRTUITableTreeRowsBranchesAndExpansion(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(60, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	tree, _ := rtuiSessionCreateWidget("table")
	grand := map[string]any{
		"id": "3", "cells": []any{"3", "grand", "cmdC"},
		"cell_styles": []any{"base", "muted", "error"},
	}
	childB := map[string]any{
		"id": "2", "cells": []any{"2", "child", "cmdB"},
		"children": []any{grand},
	}
	childD := map[string]any{
		"id": "4", "cells": []any{"4", "child2", "cmdD"},
	}
	root := map[string]any{
		"id": "1", "cells": []any{"1", "root", "cmdA"},
		"children": []any{childB, childD},
	}
	if err := rtuiSessionSetWidget(tree, map[string]any{
		"x": 1, "y": 1, "width": 50, "height": 8,
		"headers": []any{"PID", "KIND", "COMMAND"},
		"rows":    []any{root},
		"tree":    true, "tree_column": 2, "tree_role": "muted",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, tree)
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := fake.writes[len(fake.writes)-1]
	ansi := regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]")
	plain := ansi.ReplaceAllString(out, "")
	for _, want := range []string{"▾ cmdA", "├─▾ cmdB", "│ └─  cmdC", "└─  cmdD", "PID", "COMMAND"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("tree table render missing %q: %q", want, plain)
		}
	}
	if !strings.Contains(out, "\x1b[") {
		t.Fatalf("tree table render missing style escapes: %q", out)
	}

	if ok, err := rtuiSessionFocus(tree); err != nil || !ok {
		t.Fatalf("focus tree table = %v, %v", ok, err)
	}
	// Default selection is the root; collapse it with Left.
	fake.feedInput("\x1b[D")
	ev, err := rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "toggle" || ev["id"] != "1" || ev["expanded"] != false {
		t.Fatalf("tree collapse = %#v, %v", ev, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out = fake.writes[len(fake.writes)-1]
	plain = ansi.ReplaceAllString(out, "")
	if strings.Contains(plain, "cmdB") || strings.Contains(plain, "cmdC") || strings.Contains(plain, "cmdD") {
		t.Fatalf("collapsed tree still rendered children: %q", plain)
	}
	// Right expands it again.
	fake.feedInput("\x1b[C")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "toggle" || ev["expanded"] != true {
		t.Fatalf("tree expand = %#v, %v", ev, err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out = fake.writes[len(fake.writes)-1]
	plain = ansi.ReplaceAllString(out, "")
	if !strings.Contains(plain, "cmdB") || !strings.Contains(plain, "cmdC") {
		t.Fatalf("expanded tree missing children: %q", plain)
	}
	// Down selects the first visible child and reports its id.
	fake.feedInput("\x1b[B")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["id"] != "2" {
		t.Fatalf("tree child select = %#v, %v", ev, err)
	}
	// Right on expanded branch moves to its first child.
	fake.feedInput("\x1b[C")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["id"] != "3" {
		t.Fatalf("tree right to grandchild = %#v, %v", ev, err)
	}
	// Left on a leaf selects its parent.
	fake.feedInput("\x1b[D")
	ev, err = rtuiSessionPoll(100)
	if err != nil || ev == nil || ev["type"] != "select" || ev["id"] != "2" {
		t.Fatalf("tree left to parent = %#v, %v", ev, err)
	}
}

func TestRTUITableLongCellClippedToBounds(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	table, _ := rtuiSessionCreateWidget("table")
	long := strings.Repeat("X", 80)
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 3,
		"headers": []any{"A", "B"},
		"rows":    []any{[]any{"a", long}},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, table)
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := fake.writes[len(fake.writes)-1]
	ansi := regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]")
	plain := ansi.ReplaceAllString(out, "")
	if strings.Contains(plain, strings.Repeat("X", 17)) {
		t.Fatalf("long table cell was not clipped to table width: %q", plain)
	}
	if !strings.Contains(plain, strings.Repeat("X", 10)) {
		t.Fatalf("long table cell missing clipped content: %q", plain)
	}
}

func TestRTUIChartWindowResampling(t *testing.T) {
	peak := rtuiChartColumnsMode([]float64{1, 2, 3, 4, 5, 6}, 3, "peak")
	if len(peak) != 3 || peak[0] != 2 || peak[1] != 4 || peak[2] != 6 {
		t.Fatalf("peak chart columns = %#v, want [2 4 6]", peak)
	}
	win := rtuiChartColumnsMode([]float64{1, 2, 3, 4, 5, 6}, 3, "window")
	if len(win) != 3 || win[0] != 4 || win[1] != 5 || win[2] != 6 {
		t.Fatalf("window chart columns = %#v, want [4 5 6]", win)
	}
	shifted := rtuiChartColumnsMode([]float64{2, 3, 4, 5, 6, 7}, 3, "window")
	if len(shifted) != 3 || shifted[0] != win[1] || shifted[1] != win[2] || shifted[2] != 7 {
		t.Fatalf("window chart did not shift stably: %#v -> %#v", win, shifted)
	}
	short := rtuiChartColumnsMode([]float64{7, 8}, 4, "window")
	if len(short) != 4 || short[0] != 0 || short[1] != 0 || short[2] != 7 || short[3] != 8 {
		t.Fatalf("short window chart columns = %#v, want [0 0 7 8]", short)
	}

	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	chart, _ := rtuiSessionCreateWidget("chart")
	if err := rtuiSessionSetWidget(chart, map[string]any{
		"x": 1, "y": 1, "width": 4, "height": 1,
		"chart": "braille", "resample": "latest",
		"graph_background": true, "empty_role": "muted",
		"min": 0, "max": 100,
		"values": []any{0, 0, 0, 100},
	}); err != nil {
		t.Fatal(err)
	}
	got, err := rtuiSessionGetWidget(chart)
	if err != nil {
		t.Fatal(err)
	}
	if got["resample"] != "window" {
		t.Fatalf("chart resample = %v, want window", got["resample"])
	}
	if err := rtuiSessionSetWidget(chart, map[string]any{"resample": "bogus"}); err == nil {
		t.Fatal("invalid chart resample mode was accepted")
	}
	if err := rtuiSessionAddWidget(0, chart); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	ansi := regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]")
	plain := ansi.ReplaceAllString(fake.writes[len(fake.writes)-1], "")
	if !strings.Contains(plain, "⣀⣀⣀⣿") {
		t.Fatalf("window braille chart = %q, want symmetric full cell at right", plain)
	}
	if strings.Contains(plain, "⣇") || strings.Contains(plain, "⣸") {
		t.Fatalf("window braille chart used half-cell peak glyphs: %q", plain)
	}
	if err := rtuiSessionSetWidget(chart, map[string]any{"values": []any{0, 0, 100, 0}}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	plain = ansi.ReplaceAllString(fake.writes[len(fake.writes)-1], "")
	if !strings.Contains(plain, "⣀⣀⣿⣀") {
		t.Fatalf("shifted window braille chart = %q, want peak shifted one full cell left", plain)
	}
	if strings.Contains(plain, "⣇") || strings.Contains(plain, "⣸") {
		t.Fatalf("shifted window braille chart used half-cell peak glyphs: %q", plain)
	}
}

func TestRTUITabsHeaderNotClipped(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(80, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	tabs, _ := rtuiSessionCreateWidget("tabs")
	if err := rtuiSessionSetWidget(tabs, map[string]any{
		"x": 2, "y": 2, "width": 78, "height": 8,
		"items": []any{"1 Overview", "2 CPU", "3 Mem", "4 Disks", "5 Net", "6 Procs", "7 System"},
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, tabs)
	if err := rtuiSessionInvalidate(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := fake.writes[len(fake.writes)-1]
	for _, want := range []string{"1 Overview", "6 Procs", "7 System"} {
		if !strings.Contains(out, want) {
			t.Fatalf("tabs header missing %q: %q", want, out)
		}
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
