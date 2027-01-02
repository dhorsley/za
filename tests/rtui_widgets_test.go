package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRTUITheme(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(30, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	themeMap, err := rtuiSessionThemeGet()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := themeMap["styles"].(map[string]any)["base"]; !ok {
		t.Fatalf("default theme missing base style: %#v", themeMap)
	}
	if got := themeMap["formats"].(map[string]any)["progress_percent"]; got != "{percent}%" {
		t.Fatalf("default percent format = %#v", got)
	}
	if got := themeMap["glyphs"].(map[string]any)["progress_h"].(map[string]any)["filled"]; got != "█" {
		t.Fatalf("default progress glyph = %#v", got)
	}

	err = rtuiSessionThemeSet(map[string]any{
		"styles": map[string]any{
			"accent": map[string]any{"fg": int(rtuiColorRGB(10, 20, 30)), "bold": true},
		},
		"borders":       map[string]any{"panel": "ascii"},
		"border_styles": map[string]any{"custom": map[string]any{"tl": "*", "br": "*"}},
		"glyphs": map[string]any{
			"progress_h": map[string]any{"filled": "#", "empty": "-"},
			"selection":  ">",
		},
		"formats":    map[string]any{"progress_percent": "{value}!{percent}%"},
		"color_mode": "16",
	})
	if err != nil {
		t.Fatalf("theme set: %v", err)
	}
	themeMap, err = rtuiSessionThemeGet()
	if err != nil {
		t.Fatal(err)
	}
	if themeMap["color_mode"] != "16" {
		t.Fatalf("color_mode = %#v", themeMap["color_mode"])
	}
	if themeMap["borders"].(map[string]any)["panel"] != "ascii" {
		t.Fatalf("panel border role = %#v", themeMap["borders"])
	}
	custom := themeMap["border_styles"].(map[string]any)["custom"].(map[string]any)
	if custom["tl"] != "*" || custom["br"] != "*" || custom["tr"] != "┐" {
		t.Fatalf("custom border merge wrong: %#v", custom)
	}
	if themeMap["glyphs"].(map[string]any)["selection"] != ">" {
		t.Fatalf("selection glyph not updated")
	}
	if themeMap["formats"].(map[string]any)["progress_percent"] != "{value}!{percent}%" {
		t.Fatalf("format not updated")
	}

	before, _ := rtuiSessionThemeGet()
	if err := rtuiSessionThemeSet(map[string]any{"glyphs": map[string]any{"progress_h": map[string]any{"filled": "\x1b[31m"}}}); err == nil {
		t.Fatal("control sequence glyph should be rejected")
	}
	if err := rtuiSessionThemeSet(map[string]any{"formats": map[string]any{"progress_percent": "{bogus}"}}); err == nil {
		t.Fatal("unknown format placeholder should be rejected")
	}
	if err := rtuiSessionThemeSet(map[string]any{"borders": map[string]any{"panel": "no_such_border"}}); err == nil {
		t.Fatal("unknown border style should be rejected")
	}
	after, _ := rtuiSessionThemeGet()
	if after["formats"].(map[string]any)["progress_percent"] != before["formats"].(map[string]any)["progress_percent"] {
		t.Fatal("failed theme update changed active theme")
	}

	// Color quantization helpers.
	st := rtuiStyle{fg: rtuiColorRGB(255, 0, 0), bg: rtuiColorRGB(0, 0, 255)}
	if got := rtuiQuantizeStyle(st, "mono"); got.fg != 0 || got.bg != 0 {
		t.Fatalf("mono quantization = %+v", got)
	}
	if got := rtuiQuantizeStyle(st, "16"); got.fg != rtuiColorIndexed(9) || got.bg != rtuiColorIndexed(12) {
		t.Fatalf("16-color quantization = %+v", got)
	}
	if got := rtuiQuantizeStyle(rtuiStyle{fg: rtuiColorRGB(0, 255, 0)}, "256"); got.fg != rtuiColorIndexed(46) {
		t.Fatalf("256-color quantization = %#v", got)
	}

	if err := rtuiSessionThemeDefault(); err != nil {
		t.Fatal(err)
	}
	themeMap, _ = rtuiSessionThemeGet()
	if themeMap["formats"].(map[string]any)["progress_percent"] != "{percent}%" {
		t.Fatal("theme_default did not restore defaults")
	}
}

func TestRTUIWidgetHierarchyAndLayout(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(24, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	panel, err := rtuiSessionCreateWidget("panel")
	if err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSetWidget(panel, map[string]any{
		"x": 2, "y": 2, "width": 18, "height": 9,
		"layout": "vertical", "padding": 1, "spacing": 1,
		"border": "default", "title": "Status",
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, panel); err != nil {
		t.Fatal(err)
	}
	label, err := rtuiSessionCreateWidget("label")
	if err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSetWidget(label, map[string]any{"text": "Hello", "align": "center"}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionAddWidget(panel, label); err != nil {
		t.Fatal(err)
	}
	progress, err := rtuiSessionCreateWidget("progress")
	if err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSetWidget(progress, map[string]any{
		"value": 50, "min": 0, "max": 100, "expand": true, "format": "percent",
	}); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionAddWidget(panel, progress); err != nil {
		t.Fatal(err)
	}

	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	for _, want := range []string{"╭", "╮", "Status", "Hello", "█", "░", "50%"} {
		if !strings.Contains(out, want) {
			t.Fatalf("widget render missing %q: %q", want, out)
		}
	}

	pm, err := rtuiSessionGetWidget(panel)
	if err != nil {
		t.Fatal(err)
	}
	if pm["allocated_x"] != 2 || pm["allocated_y"] != 2 || pm["allocated_width"] != 18 || pm["allocated_height"] != 9 {
		t.Fatalf("panel allocation = %#v", pm)
	}
	lm, err := rtuiSessionGetWidget(label)
	if err != nil {
		t.Fatal(err)
	}
	// Panel: 2,2 18x9 -> padding1 -> 3,3 16x7 -> border -> 4,4 14x5.
	if lm["allocated_x"] != 4 || lm["allocated_y"] != 4 || lm["allocated_width"] != 14 || lm["allocated_height"] != 1 {
		t.Fatalf("label allocation = %#v", lm)
	}
	prm, err := rtuiSessionGetWidget(progress)
	if err != nil {
		t.Fatal(err)
	}
	if prm["allocated_x"] != 4 || prm["allocated_y"] != 6 || prm["allocated_width"] != 14 || prm["allocated_height"] != 3 {
		t.Fatalf("progress allocation = %#v", prm)
	}

	// Invalid options and handles fail without corrupting state.
	if err := rtuiSessionSetWidget(progress, map[string]any{"bogus": 1}); err == nil {
		t.Fatal("unknown option should fail")
	}
	if err := rtuiSessionSetWidget(progress, map[string]any{"width": -1}); err == nil {
		t.Fatal("negative width should fail")
	}
	if got, _ := rtuiSessionGetWidget(progress); got["bogus"] != nil {
		t.Fatal("failed set mutated options")
	}
	if err := rtuiSessionAddWidget(progress, panel); err == nil {
		t.Fatal("hierarchy cycle should fail")
	}
	if err := rtuiSessionAddWidget(0, 999); err == nil {
		t.Fatal("unknown widget handle should fail")
	}
	if err := rtuiSessionRemoveWidget(0); err == nil {
		t.Fatal("removing root should fail")
	}

	// Theme switch forces full redraw and updates border/glyph/formats.
	if err := rtuiSessionThemeSet(map[string]any{
		"borders": map[string]any{"panel": "ascii"},
		"glyphs": map[string]any{
			"progress_h": map[string]any{"filled": "#", "empty": ".", "partial": ""},
		},
		"formats": map[string]any{"progress_percent": "{value}/{max}"},
	}); err != nil {
		t.Fatal(err)
	}
	beforeWrites := len(fake.writes)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if len(fake.writes) <= beforeWrites {
		t.Fatal("theme render wrote nothing")
	}
	themed := fake.writes[len(fake.writes)-1]
	for _, want := range []string{"\x1b[2J", "+", "#", ".", "50/100"} {
		if !strings.Contains(themed, want) {
			t.Fatalf("themed render missing %q: %q", want, themed)
		}
	}

	// Removing parent destroys descendants.
	if err := rtuiSessionRemoveWidget(panel); err != nil {
		t.Fatal(err)
	}
	if _, err := rtuiSessionGetWidget(label); err == nil {
		t.Fatal("descendant label survived parent removal")
	}
	if _, err := rtuiSessionGetWidget(progress); err == nil {
		t.Fatal("descendant progress survived parent removal")
	}
}

func TestRTUIWidgetHorizontalAndVerticalProgress(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(20, 8)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	cont, _ := rtuiSessionCreateWidget("container")
	if err := rtuiSessionSetWidget(cont, map[string]any{
		"x": 1, "y": 1, "width": 20, "height": 6, "layout": "horizontal",
		"spacing": 1, "border": "single",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, cont)
	a, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(a, map[string]any{"text": "A", "width": 3, "height": 4, "align": "right"})
	rtuiSessionAddWidget(cont, a)
	b, _ := rtuiSessionCreateWidget("progress")
	if err := rtuiSessionSetWidget(b, map[string]any{
		"orientation": "vertical", "value": 75, "min": 0, "max": 100,
		"width": 4, "height": 4, "format": "percent", "expand": false,
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(cont, b)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	am, _ := rtuiSessionGetWidget(a)
	if am["allocated_x"] != 2 || am["allocated_y"] != 2 || am["allocated_width"] != 3 || am["allocated_height"] != 4 {
		t.Fatalf("horizontal layout label allocation = %#v", am)
	}
	bm, _ := rtuiSessionGetWidget(b)
	if bm["allocated_x"] != 6 || bm["allocated_y"] != 2 || bm["allocated_width"] != 4 || bm["allocated_height"] != 4 {
		t.Fatalf("horizontal layout progress allocation = %#v", bm)
	}
	joined := strings.Join(fake.writes, "")
	for _, want := range []string{"A", "█", "░", "75%"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("horizontal/vertical progress output missing %q", want)
		}
	}
}

func TestRTUIWidgetThemeColorMode(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(10, 2)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	if err := rtuiSessionThemeSet(map[string]any{
		"styles":     map[string]any{"base": map[string]any{"fg": int(rtuiColorRGB(255, 0, 0)), "bg": int(rtuiColorRGB(0, 0, 255))}},
		"color_mode": "mono",
	}); err != nil {
		t.Fatal(err)
	}
	l, _ := rtuiSessionCreateWidget("label")
	rtuiSessionSetWidget(l, map[string]any{"text": "x", "x": 1, "y": 1, "width": 1, "height": 1})
	rtuiSessionAddWidget(0, l)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	if strings.Contains(out, "\x1b[31m") || strings.Contains(out, "\x1b[38;2;") {
		t.Fatalf("mono mode emitted color escapes: %q", out)
	}
}

func TestRTUIWidgetCustomThemeClearAndColorHandlers(t *testing.T) {
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(16, 5)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()

	if err := rtuiSessionThemeSet(map[string]any{
		"styles": map[string]any{
			"brand": map[string]any{"fg": int(rtuiColorRGB(255, 0, 0)), "bold": true},
		},
		"border_styles": map[string]any{
			"stars": map[string]any{
				"tl": "*", "tr": "*", "bl": "*", "br": "*",
				"tm": "-", "bm": "-", "lm": "|", "rm": "|", "iv": "+", "ih": "+",
			},
		},
		"borders": map[string]any{"panel": "stars"},
	}); err != nil {
		t.Fatal(err)
	}
	panel, _ := rtuiSessionCreateWidget("panel")
	if err := rtuiSessionSetWidget(panel, map[string]any{
		"x": 2, "y": 2, "width": 10, "height": 3,
		"border": "default", "title": "T",
	}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(0, panel)
	label, _ := rtuiSessionCreateWidget("label")
	if err := rtuiSessionSetWidget(label, map[string]any{"text": "Hi", "style_role": "brand"}); err != nil {
		t.Fatal(err)
	}
	rtuiSessionAddWidget(panel, label)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	out := strings.Join(fake.writes, "")
	for _, want := range []string{"*", "|", "-", "T", "Hi", "\x1b[1;38;2;255;0;0m"} {
		if !strings.Contains(out, want) {
			t.Fatalf("custom theme output missing %q: %q", want, out)
		}
	}

	// Removing the last widget switches to an empty composed frame rather than
	// leaving the old widget tree on screen.
	if err := rtuiSessionRemoveWidget(panel); err != nil {
		t.Fatal(err)
	}
	before := len(fake.writes)
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if len(fake.writes) <= before {
		t.Fatal("clearing the last widget wrote nothing")
	}
	cleared := fake.writes[len(fake.writes)-1]
	if strings.Contains(cleared, "Hi") || strings.Contains(cleared, "T") {
		t.Fatalf("cleared frame retained widget text: %q", cleared)
	}

	// Exercise the public color helper handlers through the rt namespace.
	rgbFn, ok := lookupActiveStdCategoryFunction("rt::color_rgb")
	if !ok || rgbFn == nil {
		t.Fatal("rt::color_rgb not registered")
	}
	ret, err := rgbFn("rt", 0, nil, 1, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if ret != int(rtuiColorRGB(1, 2, 3)) {
		t.Fatalf("rt::color_rgb = %#v", ret)
	}
	if _, err := rgbFn("rt", 0, nil, 256, 0, 0); err == nil {
		t.Fatal("out-of-range color component should fail")
	}
	indexFn, ok := lookupActiveStdCategoryFunction("rt::color_index")
	if !ok || indexFn == nil {
		t.Fatal("rt::color_index not registered")
	}
	ret, err = indexFn("rt", 0, nil, 200)
	if err != nil {
		t.Fatal(err)
	}
	if ret != int(rtuiColorIndexed(200)) {
		t.Fatalf("rt::color_index = %#v", ret)
	}
	if _, err := indexFn("rt", 0, nil, 256); err == nil {
		t.Fatal("out-of-range color index should fail")
	}
}

func TestRTUIMicroCompatibleSyntaxHighlighting(t *testing.T) {
	syntaxYAML := `
filetype: sql
rules:
  - statement: "(?i)\\b(SELECT|FROM|WHERE)\\b"
  - constant.string: "'[^']*'"
  - comment: "--.*$"
  - constant.number: "\\b\\d+\\b"
`
	rawSpec, err := rtuiCompileSyntaxSpec(map[string]any{
		"filetype": "sql",
		"rules": []any{
			map[string]any{"statement": `(?i)\b(SELECT|FROM|WHERE)\b`},
			map[string]any{"constant.string": `'[^']*'`},
			map[string]any{"comment": `--.*$`},
			map[string]any{"constant.number": `\b\d+\b`},
		},
	})
	if err != nil {
		t.Fatalf("compile map syntax: %v", err)
	}
	line := "SELECT 'FROM' 42 -- WHERE SELECT"
	spans := rtuiSyntaxTokenizeFlatLine(rawSpec, line)
	roles := map[string]string{}
	for _, sp := range spans {
		roles[string([]rune(line)[sp.start:sp.end])] = sp.role
	}
	if roles["SELECT"] != "accent" {
		t.Fatalf("keyword role = %q, spans=%#v", roles["SELECT"], spans)
	}
	if roles["'FROM'"] != "warning" {
		t.Fatalf("string overrides keyword: roles=%#v spans=%#v", roles, spans)
	}
	if roles["42"] != "success" {
		t.Fatalf("number role = %q, spans=%#v", roles["42"], spans)
	}
	if roles["-- WHERE SELECT"] != "muted" {
		t.Fatalf("comment role = %q, spans=%#v", roles["-- WHERE SELECT"], spans)
	}

	// Region rules carry state across lines and nested rules override region style.
	regionSpec, err := rtuiCompileSyntaxSpec(map[string]any{
		"filetype": "test",
		"rules": []any{
			map[string]any{"statement": `(?i)\bSELECT\b|\bFROM\b`},
			map[string]any{"constant.string": map[string]any{
				"start": `"`,
				"end":   `"`,
				"rules": []any{
					map[string]any{"constant.escape": `\\.`},
				},
			}},
		},
		"roles": map[string]any{"constant.escape": "error"},
	})
	if err != nil {
		t.Fatalf("compile region syntax: %v", err)
	}
	text := "SELECT \"hello\\n\nworld\" FROM x"
	lines := strings.Split(text, "\n")
	docSpans := rtuiSyntaxTokenizeDocument(regionSpec, text, lines)
	if got := rtuiSyntaxRoleAt(docSpans[0], 0); got != "accent" {
		t.Fatalf("line1 SELECT role=%q spans=%#v", got, docSpans)
	}
	quotePos := strings.Index(lines[0], "\"")
	if got := rtuiSyntaxRoleAt(docSpans[0], len([]rune(lines[0][:quotePos]))); got != "warning" {
		t.Fatalf("line1 string region role=%q spans=%#v", got, docSpans[0])
	}
	if got := rtuiSyntaxRoleAt(docSpans[1], 0); got != "warning" {
		t.Fatalf("line2 region continuation role=%q spans=%#v", got, docSpans[1])
	}
	if got := rtuiSyntaxRoleAt(docSpans[1], len([]rune("world\" FROM"))-2); got != "accent" {
		t.Fatalf("line2 FROM after region role=%q spans=%#v", got, docSpans[1])
	}

	// Widget option accepts YAML directly, exposes metadata, and rejects bad regexes.
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(40, 12)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	editor, _ := rtuiSessionCreateWidget("text_area")
	if err := rtuiSessionSetWidget(editor, map[string]any{
		"x": 2, "y": 2, "width": 30, "height": 6, "text": "SELECT 1 -- hi", "syntax": syntaxYAML,
	}); err != nil {
		t.Fatalf("set syntax yaml: %v", err)
	}
	if err := rtuiSessionAddWidget(0, editor); err != nil {
		t.Fatal(err)
	}
	state, err := rtuiSessionGetWidget(editor)
	if err != nil {
		t.Fatal(err)
	}
	if state["syntax_enabled"] != true || state["syntax_filetype"] != "sql" || state["syntax_rule_count"] != 4 {
		t.Fatalf("syntax metadata = %#v", state)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}
	if err := rtuiSessionSetWidget(editor, map[string]any{"syntax": "filetype: bad\nrules:\n  - statement: '(?=bad)'\n"}); err == nil {
		t.Fatal("invalid regex syntax was accepted")
	}
	if err := rtuiSessionSetWidget(editor, map[string]any{"syntax": "filetype: bad\nrules: not-an-array\n"}); err == nil {
		t.Fatal("malformed syntax was accepted")
	}
	if err := rtuiSessionSetWidget(editor, map[string]any{"syntax": nil}); err != nil {
		t.Fatalf("clear syntax: %v", err)
	}
	state, _ = rtuiSessionGetWidget(editor)
	if state["syntax_enabled"] != false {
		t.Fatalf("cleared syntax state = %#v", state)
	}
}

func TestRTUISyntaxFileLoadingRegionsAndFallback(t *testing.T) {
	oldDir := rtuiSyntaxSystemDir
	dir := t.TempDir()
	rtuiSyntaxSystemDir = dir
	defer func() { rtuiSyntaxSystemDir = oldDir }()

	sample := `filetype: sample
rules:
  - statement: 'HELLO'
  - constant.string:
      start: '"'
      end: '"'
      skip: '\\.'
      rules:
        - constant.escape: '\\.'
  - comment:
      start: '#'
      end: '$'
`
	if err := os.WriteFile(filepath.Join(dir, "sample.yaml"), []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	spec := rtuiLoadSyntaxFile("sample")
	if spec == nil || spec.filetype != "sample" || len(spec.rules) != 3 {
		t.Fatalf("loaded file syntax = %#v", spec)
	}
	text := "HELLO \"a\\\"b\" # tail\n# next\nplain \"ok\""
	lines := strings.Split(text, "\n")
	spans := rtuiSyntaxTokenizeDocument(spec, text, lines)
	roleAtText := func(lineIdx int, needle string) string {
		col := strings.Index(lines[lineIdx], needle)
		if col < 0 {
			t.Fatalf("line %d missing %q", lineIdx, needle)
		}
		return rtuiSyntaxRoleAt(spans[lineIdx], len([]rune(lines[lineIdx][:col])))
	}
	if got := rtuiSyntaxRoleAt(spans[0], 0); got != "accent" {
		t.Fatalf("statement role = %q spans=%#v", got, spans[0])
	}
	if got := roleAtText(0, `a\"b"`); got != "warning" {
		t.Fatalf("escaped string body role = %q spans=%#v", got, spans[0])
	}
	if got := roleAtText(0, "# tail"); got != "muted" {
		t.Fatalf("line comment role = %q spans=%#v", got, spans[0])
	}
	if got := roleAtText(1, "# next"); got != "muted" {
		t.Fatalf("second line comment role = %q spans=%#v", got, spans[1])
	}
	if got := roleAtText(2, "plain"); got != "" {
		t.Fatalf("plain role = %q spans=%#v", got, spans[2])
	}
	if got := roleAtText(2, `"ok"`); got != "warning" {
		t.Fatalf("string after comment role = %q spans=%#v", got, spans[2])
	}

	// Inline user-defined definitions continue to work, while a missing
	// file-based definition silently falls back to plain text.
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(50, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	view, _ := rtuiSessionCreateWidget("log_view")
	if err := rtuiSessionSetWidget(view, map[string]any{
		"x": 1, "y": 1, "width": 40, "height": 4,
		"items":  []any{"HELLO \"x\""},
		"syntax": "sample",
	}); err != nil {
		t.Fatalf("set file syntax: %v", err)
	}
	rtuiSessionAddWidget(0, view)
	state, _ := rtuiSessionGetWidget(view)
	if state["syntax_enabled"] != true || state["syntax_filetype"] != "sample" || state["syntax_rule_count"] != 3 {
		t.Fatalf("file syntax metadata = %#v", state)
	}
	if err := rtuiSessionSetWidget(view, map[string]any{"syntax": "missing-definition"}); err != nil {
		t.Fatalf("missing file syntax should fall back to plain text: %v", err)
	}
	state, _ = rtuiSessionGetWidget(view)
	if state["syntax_enabled"] != false || state["syntax_filetype"] != "" || state["syntax_rule_count"] != 0 {
		t.Fatalf("missing syntax metadata = %#v", state)
	}
	if err := rtuiSessionRender(); err != nil {
		t.Fatal(err)
	}

	// All vendored stock definitions must compile with the loader.
	rtuiSyntaxSystemDir = filepath.Join("shared", "syntax")
	for _, name := range []string{"dockerfile", "yaml", "json", "sh"} {
		stock := rtuiLoadSyntaxFile(name)
		if stock == nil || len(stock.rules) == 0 {
			t.Fatalf("stock syntax %q failed to load: %#v", name, stock)
		}
	}
}

func TestRTUISyntaxLexicalShieldingAndJSONRoles(t *testing.T) {
	oldDir := rtuiSyntaxSystemDir
	rtuiSyntaxSystemDir = filepath.Join("shared", "syntax")
	defer func() { rtuiSyntaxSystemDir = oldDir }()
	spec := rtuiLoadSyntaxFile("json")
	if spec == nil {
		t.Fatal("stock json syntax failed to load")
	}
	text := "{\n  \"url\": \"http://example.com:80/a\",\n  \"count\": 42,\n  \"ok\": true,\n  \"none\": null,\n  // comment\n}"
	lines := strings.Split(text, "\n")
	spans := rtuiSyntaxTokenizeDocument(spec, text, lines)
	checkAll := func(lineIdx int, needle, want string) {
		line := lines[lineIdx]
		bytePos := strings.Index(line, needle)
		if bytePos < 0 {
			t.Fatalf("line %d missing %q", lineIdx, needle)
		}
		start := len([]rune(line[:bytePos]))
		for i := 0; i < len([]rune(needle)); i++ {
			if got := rtuiSyntaxRoleAt(spans[lineIdx], start+i); got != want {
				t.Fatalf("line %d %q rune %d role = %q, want %q; spans=%#v", lineIdx, needle, i, got, want, spans[lineIdx])
			}
		}
	}
	checkAll(1, `"url"`, "accent")
	checkAll(1, `"http://example.com:80/a"`, "warning")
	checkAll(2, `"count"`, "accent")
	checkAll(2, `42`, "success")
	checkAll(3, `"ok"`, "accent")
	checkAll(3, `true`, "marked")
	checkAll(4, `"none"`, "accent")
	checkAll(4, `null`, "marked")
	checkAll(5, `// comment`, "muted")
}

func TestRTUILogViewSyntaxHighlighting(t *testing.T) {
	spec, err := rtuiCompileSyntaxSpec(map[string]any{
		"filetype": "docker-inspect",
		"roles": map[string]any{
			"key":     "accent",
			"env_key": "success",
			"command": "success",
			"comment": "muted",
			"number":  "warning",
		},
		"rules": []any{
			map[string]any{"number": `\b\d+\b`},
			map[string]any{"env_key": `^\s*[A-Z_][A-Z0-9_]*=`},
			map[string]any{"key": `^\s*[A-Za-z][A-Za-z0-9 ./()_-]*:`},
			map[string]any{"command": `^\s*docker .*$`},
			map[string]any{"comment": `^\s*#.*$`},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	w := newRTUIWidget(1, "log_view")
	w.items = []any{
		"State: running",
		"  PATH=/usr/bin",
		"  # note 123",
		"  docker run -p 8080:80 nginx",
	}
	w.syntax = spec
	rtuiSyntaxEnsureLogCache(w)
	if !w.syntaxCache.valid || len(w.syntaxCache.spans) != 4 {
		t.Fatalf("log syntax cache = %#v", w.syntaxCache)
	}
	if got := rtuiSyntaxRoleAt(w.syntaxCache.spans[0], 0); got != "accent" {
		t.Fatalf("key role = %q spans=%#v", got, w.syntaxCache.spans[0])
	}
	if got := rtuiSyntaxRoleAt(w.syntaxCache.spans[1], 2); got != "success" {
		t.Fatalf("env key role = %q spans=%#v", got, w.syntaxCache.spans[1])
	}
	if got := rtuiSyntaxRoleAt(w.syntaxCache.spans[2], 2); got != "muted" {
		t.Fatalf("comment role = %q spans=%#v", got, w.syntaxCache.spans[2])
	}
	if got := rtuiSyntaxRoleAt(w.syntaxCache.spans[3], 2); got != "success" {
		t.Fatalf("command role = %q spans=%#v", got, w.syntaxCache.spans[3])
	}
	// log_view accepts the generic syntax option through the session API.
	resetRTUITestState()
	defer resetRTUITestState()
	fake := newFakeRTUITerminal(60, 10)
	if err := rtuiOpenWithTerminal(fake); err != nil {
		t.Fatal(err)
	}
	defer rtuiCloseSession()
	lv, _ := rtuiSessionCreateWidget("log_view")
	if err := rtuiSessionSetWidget(lv, map[string]any{
		"x": 1, "y": 1, "width": 50, "height": 5,
		"items": []any{"State: running", "  PATH=/usr/bin"},
		"syntax": map[string]any{
			"filetype": "docker-inspect",
			"roles":    map[string]any{"key": "accent"},
			"rules":    []any{map[string]any{"key": `^\s*[A-Za-z][A-Za-z0-9 ./()_-]*:`}},
		},
	}); err != nil {
		t.Fatalf("set log_view syntax: %v", err)
	}
	rtuiSessionAddWidget(0, lv)
	state, _ := rtuiSessionGetWidget(lv)
	if state["syntax_enabled"] != true || state["syntax_filetype"] != "docker-inspect" {
		t.Fatalf("log_view syntax metadata = %#v", state)
	}
}

func TestRTUISyntaxDirEnvironmentOverride(t *testing.T) {
	oldDir := rtuiSyntaxSystemDir
	rtuiSyntaxSystemDir = ""
	defer func() { rtuiSyntaxSystemDir = oldDir }()
	missing := filepath.Join(t.TempDir(), "missing")
	dir := t.TempDir()
	def := "filetype: envsyntax\nrules:\n  - statement: 'ENV'\n"
	if err := os.WriteFile(filepath.Join(dir, "envsyntax.yaml"), []byte(def), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ZA_SYNTAX_DIR", missing+string(os.PathListSeparator)+dir)
	spec := rtuiLoadSyntaxFile("envsyntax")
	if spec == nil || spec.filetype != "envsyntax" || len(spec.rules) != 1 {
		t.Fatalf("ZA_SYNTAX_DIR lookup failed: %#v", spec)
	}
}
