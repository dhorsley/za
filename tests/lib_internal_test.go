package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestCheckShape(t *testing.T) {
	// Test matching 2D slices
	a := [][]int{{1, 2}, {3, 4}}
	b := [][]int{{5, 6}, {7, 8}}
	ra := reflect.ValueOf(a)
	rb := reflect.ValueOf(b)

	if err := checkShape(ra, rb); err != nil {
		t.Errorf("checkShape failed for matching 2D slices: %v", err)
	}

	// Test mismatched 2D slices
	c := [][]int{{1, 2, 3}, {4, 5, 6}}
	rc := reflect.ValueOf(c)
	if err := checkShape(ra, rc); err == nil {
		t.Error("checkShape should have failed for mismatched 2D slices")
	}

	// Test matching 3D slices
	d := [][][]int{{{1}, {2}}, {{3}, {4}}}
	e := [][][]int{{{5}, {6}}, {{7}, {8}}}
	rd := reflect.ValueOf(d)
	re := reflect.ValueOf(e)

	if err := checkShape(rd, re); err != nil {
		t.Errorf("checkShape failed for matching 3D slices: %v", err)
	}
}

func TestApplyElementwiseBinaryOp(t *testing.T) {
	// Test scalar addition
	result := ApplyElementwiseBinaryOp(2, 3, func(x, y any) any {
		return x.(int) + y.(int)
	})
	if result != 5 {
		t.Errorf("Expected 5, got %v", result)
	}

	// Test 1D slice addition
	a := []int{1, 2, 3}
	b := []int{4, 5, 6}
	result = ApplyElementwiseBinaryOp(a, b, func(x, y any) any {
		return x.(int) + y.(int)
	})
	expected := []int{5, 7, 9}
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}

	// Test 2D slice addition
	c := [][]int{{1, 2}, {3, 4}}
	d := [][]int{{5, 6}, {7, 8}}
	result = ApplyElementwiseBinaryOp(c, d, func(x, y any) any {
		return x.(int) + y.(int)
	})
	expected2D := [][]int{{6, 8}, {10, 12}}
	if !reflect.DeepEqual(result, expected2D) {
		t.Errorf("Expected %v, got %v", expected2D, result)
	}

	// Test scalar broadcasting
	e := []int{1, 2, 3}
	result = ApplyElementwiseBinaryOp(5, e, func(x, y any) any {
		return x.(int) + y.(int)
	})
	expectedBroadcast := []int{6, 7, 8}
	if !reflect.DeepEqual(result, expectedBroadcast) {
		t.Errorf("Expected %v, got %v", expectedBroadcast, result)
	}
}

func TestIsSlice(t *testing.T) {
	if isSlice(5) {
		t.Error("isSlice should return false for scalar")
	}
	if !isSlice([]int{1, 2, 3}) {
		t.Error("isSlice should return true for slice")
	}
	if !isSlice([][]int{{1, 2}, {3, 4}}) {
		t.Error("isSlice should return true for nested slice")
	}
}

func TestGetSliceDimensions(t *testing.T) {
	// Test 1D slice
	a := []int{1, 2, 3}
	dims := getSliceDimensions(a)
	expected := []int{3}
	if !reflect.DeepEqual(dims, expected) {
		t.Errorf("Expected %v, got %v", expected, dims)
	}

	// Test 2D slice
	b := [][]int{{1, 2}, {3, 4}}
	dims = getSliceDimensions(b)
	expected = []int{2, 2}
	if !reflect.DeepEqual(dims, expected) {
		t.Errorf("Expected %v, got %v", expected, dims)
	}

	// Test 3D slice
	c := [][][]int{{{1}, {2}}, {{3}, {4}}}
	dims = getSliceDimensions(c)
	expected = []int{2, 2, 1}
	if !reflect.DeepEqual(dims, expected) {
		t.Errorf("Expected %v, got %v", expected, dims)
	}
}

var testCSIRe = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]")

func stripTestCSI(s string) string {
	return testCSIRe.ReplaceAllString(s, "")
}

func TestNamespaceFunctionMetadataAndFuncs(t *testing.T) {
	buildStandardLib()
	if fairyReplacer == nil {
		setupAnsiPalette()
	}

	// Legacy flat metadata contracts stay untouched: no rt:: keys or flat rt names.
	if _, ok := slhelp["rt::open"]; ok {
		t.Fatal("slhelp must not contain namespaced rt:: keys")
	}
	if _, ok := slhelp["open"]; ok {
		t.Fatal("rt::open must not be registered as a flat stdlib name")
	}
	if _, ok := categories["rt"]; ok {
		t.Fatal("legacy flat categories must not gain an rt category")
	}
	if _, ok := slhelp["remove"]; !ok {
		t.Fatal("existing flat remove metadata missing")
	}
	flatRemove := slhelp["remove"]
	if _, ok := lookupNamespaceFunctionHelp("rt::remove"); !ok {
		t.Fatal("rt::remove namespace help missing")
	}
	if slhelp["remove"].in != flatRemove.in || slhelp["remove"].action != flatRemove.action {
		t.Fatal("namespace metadata changed flat remove metadata")
	}

	// Structured namespace metadata lists namespace-local functions with details.
	expected := []string{
		"open", "close", "size", "clear", "put", "render", "invalidate",
		"color_rgb", "color_index", "theme_default", "theme_set", "theme_get",
		"create", "set", "get", "add", "remove", "poll", "focus", "focused",
		"post", "submit", "append", "from_md", "ansi_art", "ansi_art_file", "theme_from_tui", "suspend", "resume",
		"clipboard_set", "clipboard_get", "set_title", "notify", "synchronized_output",
		"bind_key", "unbind_key",
	}
	expectedArgs := []string{"help", "parse", "run"}
	infos := sortedStdNamespaceFunctions()
	if len(infos) != len(expected)+len(expectedArgs) {
		t.Fatalf("namespace metadata has %d entries, want %d", len(infos), len(expected)+len(expectedArgs))
	}
	seen := map[string]bool{}
	for _, info := range infos {
		if info.Category != "rt" && info.Category != "args" {
			t.Fatalf("unexpected namespace category %q", info.Category)
		}
		if info.Qualified != info.Category+"::"+info.Name || info.Help.action == "" {
			t.Fatalf("incomplete namespace metadata: %+v", info)
		}
		seen[info.Qualified] = true
	}
	for _, name := range expected {
		if !seen["rt::"+name] {
			t.Fatalf("namespace metadata missing rt::%s", name)
		}
	}
	for _, name := range expectedArgs {
		if !seen["args::"+name] {
			t.Fatalf("namespace metadata missing args::%s", name)
		}
	}
	if _, ok := lookupNamespaceFunctionHelp("rt::missing"); ok {
		t.Fatal("unknown qualified namespace function resolved")
	}

	// funcs() searches both flat categories and namespace-local metadata.
	var idents []Variable
	idents = append(idents, Variable{})
	removeResult, err := stdlib["funcs"]("main", 0, &idents, "remove", true)
	if err != nil {
		t.Fatalf("funcs(remove) error: %v", err)
	}
	removeOut := stripTestCSI(removeResult.(string))
	if !strings.Contains(removeOut, "remove(list,pos)") || !strings.Contains(removeOut, "rt::remove(handle)") {
		t.Fatalf("funcs(\"remove\") did not include flat and namespace candidates:\n%s", removeOut)
	}
	if !strings.Contains(removeOut, "Category: list") || !strings.Contains(removeOut, "Category: rt") {
		t.Fatalf("funcs(\"remove\") missing category headings:\n%s", removeOut)
	}
	qualifiedResult, err := stdlib["funcs"]("main", 0, &idents, "rt::open", true)
	if err != nil {
		t.Fatalf("funcs(rt::open) error: %v", err)
	}
	qualifiedOut := stripTestCSI(qualifiedResult.(string))
	if !strings.Contains(qualifiedOut, "rt::open()") || strings.Contains(qualifiedOut, "rt::close()") {
		t.Fatalf("funcs(\"rt::open\") returned wrong matches:\n%s", qualifiedOut)
	}
	rtResult, err := stdlib["funcs"]("main", 0, &idents, "^rt$", true)
	if err != nil {
		t.Fatalf("funcs(rt) error: %v", err)
	}
	rtOut := stripTestCSI(rtResult.(string))
	for _, name := range expected {
		if !strings.Contains(rtOut, "rt::"+name+"(") {
			t.Fatalf("funcs(rt category) missing rt::%s:\n%s", name, rtOut)
		}
	}
}

func TestIHelpQualifiedAndAmbiguousNames(t *testing.T) {
	buildStandardLib()
	if fairyReplacer == nil {
		setupAnsiPalette()
	}
	capture := func(args []string) string {
		old := os.Stdout
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		os.Stdout = w
		ihelp("main", args)
		w.Close()
		os.Stdout = old
		b, _ := io.ReadAll(r)
		r.Close()
		return stripTestCSI(string(b))
	}

	// `help rt::open` is lexed as rt, ::, open.
	qualified := capture([]string{"rt", "::", "open"})
	if !strings.Contains(qualified, "rt::open()") || strings.Contains(qualified, "rt::close()") {
		t.Fatalf("qualified help output wrong:\n%s", qualified)
	}
	// Ambiguous bare name shows both flat and namespace candidates.
	ambiguous := capture([]string{"remove"})
	if !strings.Contains(ambiguous, "remove(list,pos)") || !strings.Contains(ambiguous, "rt::remove(handle)") {
		t.Fatalf("ambiguous help output wrong:\n%s", ambiguous)
	}
	// Category help lists all rt functions.
	category := capture([]string{"rt"})
	if !strings.Contains(category, "rt::open()") || !strings.Contains(category, "rt::resume()") {
		t.Fatalf("category help output missing rt functions:\n%s", category)
	}
}

func TestCompletionAndContextHelpNamespaceCandidates(t *testing.T) {
	buildStandardLib()
	if fairyReplacer == nil {
		setupAnsiPalette()
	}
	names := functionCompletionNames()
	find := func(prefix string) []string {
		out := []string{}
		for _, n := range names {
			if functionNameMatchesCompletion(n, prefix) {
				out = append(out, n)
			}
		}
		return out
	}
	has := func(list []string, want string) bool {
		for _, v := range list {
			if v == want {
				return true
			}
		}
		return false
	}
	if got := find("rt::op"); len(got) != 1 || got[0] != "rt::open" {
		t.Fatalf("rt::op completions = %v", got)
	}
	removeMatches := find("remove")
	if !has(removeMatches, "rt::remove") || !has(removeMatches, "remove") {
		t.Fatalf("remove completions missing candidates: %v", removeMatches)
	}
	if has(find("rt::remove"), "remove") {
		t.Fatalf("qualified prefix matched unqualified flat remove: %v", find("rt::remove"))
	}

	// Context/pager help distinguishes flat and namespace candidates.
	flatLines := pagerDetailLines([]string{"remove("}, []int{HELP_FUNC}, nil, 0)
	nsLines := pagerDetailLines([]string{"rt::remove("}, []int{HELP_FUNC}, nil, 0)
	flatText := strings.Join(flatLines, "\n")
	nsText := strings.Join(nsLines, "\n")
	if !strings.Contains(flatText, "remove(list,pos)") || !strings.Contains(nsText, "rt::remove(handle)") {
		t.Fatalf("detail lines mismatch:\nflat=%s\nns=%s", flatText, nsText)
	}
	if strings.Contains(nsText, "remove(list,pos)") {
		t.Fatalf("namespace detail picked flat metadata: %s", nsText)
	}

	// Qualified syntax coloring and autosuggestion.
	oldAnsi := ansiMode
	ansiMode = true
	setupAnsiPalette()
	defer func() {
		ansiMode = oldAnsi
		setupAnsiPalette()
	}()
	if got := stripTestCSI(colourSyntax("rt::open()")); got != "rt::open()" {
		t.Fatalf("colourSyntax lost qualified name: %q", got)
	}
	if out := colourSyntax("rt::open()"); !hasSub(out, "\033[96mrt::open") {
		t.Fatalf("qualified function not highlighted: %q", out)
	}
	hintFuncnames = nil
	if got := replHint("rt::op"); got != "rt::open" {
		t.Fatalf("replHint(rt::op) = %q, want rt::open", got)
	}
	if got := suggestFunction("rt::opne"); !strings.Contains(got, "rt::open") {
		t.Fatalf("suggestFunction(rt::opne) = %q, want rt::open", got)
	}
}

func TestAuthSealAndOpenText(t *testing.T) {
	if stdlib["seal_text"] == nil || stdlib["open_text"] == nil {
		buildStandardLib()
	}
	sealedVal, err := stdlib["seal_text"]("", 0, nil, "secret payload", "correct horse", 1000)
	if err != nil {
		t.Fatalf("seal_text: %v", err)
	}
	sealed := sealedVal.(string)
	if strings.Contains(sealed, "secret payload") || strings.Contains(sealed, "correct horse") {
		t.Fatalf("sealed envelope leaked plaintext/password: %s", sealed)
	}
	opened, err := stdlib["open_text"]("", 0, nil, sealed, "correct horse")
	if err != nil || opened != "secret payload" {
		t.Fatalf("open_text = %#v, %v", opened, err)
	}
	if _, err := stdlib["open_text"]("", 0, nil, sealed, "wrong password"); err == nil {
		t.Fatal("open_text accepted wrong password")
	}
	sealed2Val, err := stdlib["seal_text"]("", 0, nil, "secret payload", "correct horse", 1000)
	if err != nil {
		t.Fatalf("second seal_text: %v", err)
	}
	if sealed2Val.(string) == sealed {
		t.Fatal("seal_text did not randomize salt/nonce")
	}
	var env authSealedEnvelope
	if err := json.Unmarshal([]byte(sealed), &env); err != nil {
		t.Fatalf("sealed envelope JSON: %v", err)
	}
	rawCipher, err := base64.StdEncoding.DecodeString(env.Cipher.Ciphertext)
	if err != nil || len(rawCipher) == 0 {
		t.Fatalf("decode ciphertext for tamper test: len=%d err=%v", len(rawCipher), err)
	}
	rawCipher[len(rawCipher)/2] ^= 0x01
	env.Cipher.Ciphertext = base64.StdEncoding.EncodeToString(rawCipher)
	tampered, _ := json.Marshal(env)
	if _, err := stdlib["open_text"]("", 0, nil, string(tampered), "correct horse"); err == nil {
		t.Fatal("open_text accepted tampered ciphertext")
	}
	env = authSealedEnvelope{}
	_ = json.Unmarshal([]byte(sealed), &env)
	env.KDF.Iterations++
	tamperedHeader, _ := json.Marshal(env)
	if _, err := stdlib["open_text"]("", 0, nil, string(tamperedHeader), "correct horse"); err == nil {
		t.Fatal("open_text accepted tampered KDF header")
	}
	if _, err := stdlib["seal_text"]("", 0, nil, "x", "", 1000); err == nil {
		t.Fatal("seal_text accepted empty password")
	}
	if _, err := stdlib["seal_text"]("", 0, nil, "x", "pw", -1); err == nil {
		t.Fatal("seal_text accepted negative iterations")
	}
	if _, err := stdlib["open_text"]("", 0, nil, "not json", "pw"); err == nil {
		t.Fatal("open_text accepted invalid envelope")
	}
	maxPlain := strings.Repeat("x", authMaxPlaintextBytes)
	maxSealedVal, err := stdlib["seal_text"]("", 0, nil, maxPlain, "pw", 1)
	if err != nil {
		t.Fatalf("seal_text maximum plaintext: %v", err)
	}
	maxSealed := maxSealedVal.(string)
	if len(maxSealed) > authMaxEnvelopeBytes {
		t.Fatalf("maximum plaintext envelope len = %d, limit %d", len(maxSealed), authMaxEnvelopeBytes)
	}
	maxOpenedVal, err := stdlib["open_text"]("", 0, nil, maxSealed, "pw")
	if err != nil {
		t.Fatalf("open_text maximum plaintext: %v", err)
	}
	maxOpened, _ := maxOpenedVal.(string)
	if maxOpened != maxPlain {
		t.Fatalf("maximum plaintext round-trip changed data: got len %d want %d", len(maxOpened), len(maxPlain))
	}
	if _, err := stdlib["seal_text"]("", 0, nil, maxPlain+"x", "pw", 1); err == nil {
		t.Fatal("seal_text accepted plaintext over limit")
	}
	if _, err := stdlib["open_text"]("", 0, nil, strings.Repeat(" ", authMaxEnvelopeBytes+1), "pw"); err == nil {
		t.Fatal("open_text accepted envelope over limit")
	}
}

func TestFuncCategoriesContainsBareNamespaceNames(t *testing.T) {
	buildStandardLib()
	res, err := stdlib["func_categories"]("main", 0, nil)
	if err != nil {
		t.Fatalf("func_categories() error: %v", err)
	}
	cats, ok := res.(map[string][]string)
	if !ok {
		t.Fatalf("func_categories() returned %T, want map[string][]string", res)
	}
	if _, exists := categories["rt"]; exists {
		t.Fatal("global flat categories must not be mutated with rt")
	}

	expected := []string{
		"add", "ansi_art", "ansi_art_file", "append", "bind_key", "clear", "clipboard_get", "clipboard_set", "close",
		"color_index", "color_rgb", "create", "focus", "focused", "from_md", "get",
		"invalidate", "notify", "open", "poll", "post", "put", "remove", "render",
		"resume", "set", "set_title", "size", "submit", "suspend",
		"synchronized_output", "theme_default", "theme_from_tui", "theme_get", "theme_set",
		"unbind_key",
	}
	sort.Strings(expected)
	got, exists := cats["rt"]
	if !exists {
		t.Fatalf("func_categories() has no rt key; keys=%v", keysOfStringSliceMap(cats))
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("func_categories()[rt] = %v, want %v", got, expected)
	}
	for _, name := range got {
		if strings.Contains(name, "::") {
			t.Fatalf("func_categories()[rt] must contain bare names, got %q", name)
		}
		if stdCategoryLocalFunctions["rt"][name] == nil {
			t.Fatalf("func_categories()[rt] contains unknown local function %q", name)
		}
	}
	if len(cats["file"]) == 0 {
		t.Fatal("func_categories()[file] is empty")
	}

	// Snapshot isolation: mutating the returned map must not alter the next call.
	cats["rt"][0] = "mutated"
	cats["injected"] = []string{"x"}
	res2, _ := stdlib["func_categories"]("main", 0, nil)
	cats2 := res2.(map[string][]string)
	if _, ok := cats2["injected"]; ok {
		t.Fatal("func_categories() returned a shared/mutable global map")
	}
	if got2 := cats2["rt"]; !reflect.DeepEqual(got2, expected) {
		t.Fatalf("func_categories() snapshot was mutated: %v", got2)
	}

	// Bracket indexing through accessArray must return the []string value.
	idx := accessArray(nil, cats2, "rt")
	idxList, ok := idx.([]string)
	if !ok || !reflect.DeepEqual(idxList, expected) {
		t.Fatalf("accessArray(cats, rt) = %T %v, want []string %v", idx, idx, expected)
	}
	if gotNil := accessArray(nil, cats2, "missing_category"); gotNil != nil {
		t.Fatalf("accessArray missing key = %v, want nil", gotNil)
	}

	// Assignment on a map[string][]string variable must work (including []any -> []string).
	bin := bind_int(0, "c")
	idents := make([]Variable, int(bin)+1)
	idents[bin] = Variable{IName: "c", IValue: mergedFuncCategories(), declared: true}
	vsetElement(nil, 0, &idents, "c", "newcat", []any{"x", "y"})
	m := idents[bin].IValue.(map[string][]string)
	if !reflect.DeepEqual(m["newcat"], []string{"x", "y"}) {
		t.Fatalf("map[string][]string assignment = %v, want [x y]", m["newcat"])
	}
}

func keysOfStringSliceMap(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func argsTestSpec() map[string]any {
	return map[string]any{
		"program":     "demo",
		"description": "Demo tool.",
		"options": []any{
			map[string]any{"name": "verbose", "short": "v", "type": "count", "help": "Increase verbosity"},
			map[string]any{"name": "output", "short": "o", "long": "output", "type": "string", "metavar": "FILE", "help": "Output file"},
			map[string]any{"name": "jobs", "short": "j", "long": "jobs", "type": "int", "default": 1, "choices": []any{1, 2, 4}, "help": "Worker count"},
			map[string]any{"name": "tag", "long": "tag", "type": "string", "repeatable": true, "help": "Add tag"},
			map[string]any{"name": "color", "long": "color", "type": "bool", "default": true, "help": "Use colour"},
			map[string]any{"name": "need", "long": "need", "type": "string", "required": true, "help": "Required value"},
		},
		"positionals": []any{
			map[string]any{"name": "input", "type": "string", "required": true, "help": "Input path"},
			map[string]any{"name": "extra", "type": "string", "variadic": true, "help": "Extra paths"},
		},
	}
}

func TestArgsParseShortLongAndPositionals(t *testing.T) {
	specRaw := argsTestSpec()
	spec, err := argsParseSpec(specRaw)
	if err != nil {
		t.Fatal(err)
	}
	res := argsRunParse(spec, []string{
		"-vv", "-j2", "-oout.txt", "--tag=one", "--tag", "two",
		"--color=false", "--need", "value", "input.txt", "a.txt", "b.txt",
	})
	if res["ok"] != true {
		t.Fatalf("parse failed: %v", res)
	}
	opts := res["options"].(map[string]any)
	if opts["verbose"] != 2 || opts["jobs"] != 2 || opts["output"] != "out.txt" {
		t.Fatalf("parsed options = %#v", opts)
	}
	if opts["color"] != false || opts["need"] != "value" {
		t.Fatalf("parsed bool/required = %#v", opts)
	}
	tags, _ := opts["tag"].([]any)
	if len(tags) != 2 || tags[0] != "one" || tags[1] != "two" {
		t.Fatalf("repeatable tags = %#v", opts["tag"])
	}
	pos, _ := res["positionals"].([]any)
	if len(pos) != 3 || pos[0] != "input.txt" || pos[1] != "a.txt" || pos[2] != "b.txt" {
		t.Fatalf("positionals = %#v", res["positionals"])
	}
	prov := res["provided"].(map[string]any)
	if prov["verbose"] != true || prov["jobs"] != true || prov["tag"] != true {
		t.Fatalf("provided = %#v", prov)
	}
	if prov["color"] != true {
		t.Fatalf("explicit bool option not marked provided: %#v", prov)
	}
	if _, ok := prov["output"]; !ok {
		t.Fatalf("provided output missing: %#v", prov)
	}
}

func TestArgsParseDefaultsTerminatorAndErrors(t *testing.T) {
	spec, err := argsParseSpec(argsTestSpec())
	if err != nil {
		t.Fatal(err)
	}
	base := []string{"--need", "x", "in"}
	res := argsRunParse(spec, base)
	if res["ok"] != true {
		t.Fatalf("defaults parse failed: %v", res)
	}
	opts := res["options"].(map[string]any)
	if opts["jobs"] != 1 || opts["color"] != true || opts["verbose"] != 0 {
		t.Fatalf("defaults = %#v", opts)
	}
	// -- terminates option parsing, so -x is a positional.
	res = argsRunParse(spec, append(append([]string{}, base...), "--", "-x"))
	if res["ok"] != true {
		t.Fatalf("terminator parse failed: %v", res)
	}
	pos := res["positionals"].([]any)
	if len(pos) != 2 || pos[1] != "-x" {
		t.Fatalf("terminator positionals = %#v", pos)
	}
	cases := []struct {
		name string
		argv []string
		want string
	}{
		{"unknown long", []string{"--need", "x", "--bogus"}, "unknown option '--bogus'"},
		{"unknown short", []string{"--need", "x", "-q"}, "unknown option '-q'"},
		{"missing value", []string{"--need", "x", "--output"}, "requires a value"},
		{"invalid choice", []string{"--need", "x", "--jobs", "3"}, "expected one of"},
		{"duplicate", []string{"--need", "x", "--output", "a", "--output", "b"}, "more than once"},
		{"missing required option", []string{"in"}, "missing required option --need"},
		{"missing positional", []string{"--need", "x"}, "missing required argument INPUT"},
		{"unknown command", []string{"--need", "x"}, "missing required argument"},
	}
	for _, tc := range cases {
		r := argsRunParse(spec, tc.argv)
		if r["ok"] != false || !strings.Contains(r["error"].(string), tc.want) {
			t.Fatalf("%s: res=%#v want %q", tc.name, r, tc.want)
		}
	}
}

func TestArgsHelpTextMarkupMultilineAndColor(t *testing.T) {
	specRaw := argsTestSpec()
	specRaw["description"] = "First line\nSecond line[#SOL]Third [#bold]bold[#-] line"
	specRaw["footer"] = "Footer [i]line[/i]"
	spec, err := argsParseSpec(specRaw)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := argsBuildContext(spec, "")
	if err != nil {
		t.Fatal(err)
	}
	out, err := argsRenderHelp(ctx, "", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "[#4][#bold]demo[#-]") || !strings.Contains(out, "[#6][#bold]Usage:[#-]") {
		t.Fatalf("text help missing generated styling: %q", out)
	}
	if !strings.Contains(out, "First line\nSecond line\nThird [#bold]bold[#-] line") {
		t.Fatalf("text help did not preserve multiline/markup: %q", out)
	}
	if !strings.Contains(out, "-h, --help") || !strings.Contains(out, "--output FILE") || !strings.Contains(out, "INPUT") {
		t.Fatalf("text help missing rows: %q", out)
	}
	plainOverride := false
	plain, err := argsRenderHelp(ctx, "text", &plainOverride, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain, "[#") || !strings.Contains(plain, "Usage:") || !strings.Contains(plain, "Third bold line") {
		t.Fatalf("plain help still contains markup or lost text: %q", plain)
	}
}

func TestArgsMarkdownHelpAndFormatOverrides(t *testing.T) {
	specRaw := argsTestSpec()
	specRaw["help_format"] = "markdown"
	specRaw["description"] = "A **markdown** description."
	spec, err := argsParseSpec(specRaw)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := argsBuildContext(spec, "")
	if err != nil {
		t.Fatal(err)
	}
	out, err := argsRenderHelp(ctx, "", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "[#bold]") || strings.Contains(out, "## Options") {
		t.Fatalf("markdown help was not rendered through md2ansi: %q", out)
	}
	plainOverride := false
	plain, err := argsRenderHelp(ctx, "markdown", &plainOverride, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain, "[#") || !strings.Contains(plain, "Options") || !strings.Contains(plain, "A markdown description.") {
		t.Fatalf("plain markdown help = %q", plain)
	}
	text, err := argsRenderHelp(ctx, "text", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "[#6][#bold]Options:[#-]") {
		t.Fatalf("text override failed: %q", text)
	}
}

func TestArgsParseAutoHelpAndCommands(t *testing.T) {
	specRaw := map[string]any{
		"program": "tool",
		"options": []any{
			map[string]any{"name": "verbose", "short": "v", "type": "bool"},
		},
		"commands": map[string]any{
			"build": map[string]any{
				"help":        "Build artifacts",
				"description": "Build description\nwith detail",
				"options": []any{
					map[string]any{"name": "target", "short": "t", "type": "string", "required": true},
				},
				"positionals": []any{
					map[string]any{"name": "dir", "type": "string", "required": true},
				},
			},
			"run": map[string]any{
				"help": "Run service",
				"options": []any{
					map[string]any{"name": "port", "short": "p", "type": "int", "default": 8080},
				},
			},
		},
	}
	spec, err := argsParseSpec(specRaw)
	if err != nil {
		t.Fatal(err)
	}
	res := argsRunParse(spec, []string{"--help"})
	if res["ok"] != true || res["help"] != true || res["help_context"] != "" {
		t.Fatalf("global help = %#v", res)
	}
	if !strings.Contains(res["help_text"].(string), "Commands:") || !strings.Contains(res["help_text"].(string), "build") {
		t.Fatalf("global help text = %q", res["help_text"])
	}
	res = argsRunParse(spec, []string{"build", "--help"})
	if res["ok"] != true || res["help"] != true || res["help_context"] != "build" {
		t.Fatalf("command help = %#v", res)
	}
	helpText := res["help_text"].(string)
	if !strings.Contains(helpText, "tool build") || !strings.Contains(helpText, "-t") || !strings.Contains(helpText, "Build description") {
		t.Fatalf("command help text = %q", helpText)
	}
	res = argsRunParse(spec, []string{"-v", "build", "-t", "release", "dist"})
	if res["ok"] != true || res["command"] != "build" {
		t.Fatalf("command parse = %#v", res)
	}
	opts := res["options"].(map[string]any)
	if opts["verbose"] != true || opts["target"] != "release" {
		t.Fatalf("command options = %#v", opts)
	}
	if pos := res["positionals"].([]any); len(pos) != 1 || pos[0] != "dist" {
		t.Fatalf("command positionals = %#v", res["positionals"])
	}
	res = argsRunParse(spec, []string{"bogus"})
	if res["ok"] != false || !strings.Contains(res["error"].(string), "unknown command") {
		t.Fatalf("unknown command = %#v", res)
	}
	res = argsRunParse(spec, []string{})
	if res["ok"] != false || !strings.Contains(res["error"].(string), "missing command") {
		t.Fatalf("missing command = %#v", res)
	}
	// A command option may override auto-help for its short spelling.
	specRaw["commands"].(map[string]any)["build"].(map[string]any)["options"] = []any{
		map[string]any{"name": "host", "short": "h", "type": "string"},
	}
	spec2, err := argsParseSpec(specRaw)
	if err != nil {
		t.Fatal(err)
	}
	res = argsRunParse(spec2, []string{"build", "-h", "localhost", "dist"})
	if res["ok"] != true || res["options"].(map[string]any)["host"] != "localhost" {
		t.Fatalf("short help conflict = %#v", res)
	}
	_ = argsStdHelp
}

func TestArgsHelpViewOption(t *testing.T) {
	specRaw := map[string]any{
		"program":     "tool",
		"help_format": "markdown",
		"options": []any{
			map[string]any{
				"name": "plain-help", "long": "plain-help", "type": "bool",
				"help_view": "text", "help": "Show plain text help",
			},
			map[string]any{
				"name": "md-help", "long": "md-help", "type": "bool",
				"help_view": "markdown", "help": "Show markdown help",
			},
		},
		"commands": map[string]any{
			"build": map[string]any{
				"help": "Build",
				"options": []any{
					map[string]any{"name": "target", "short": "t", "type": "string", "required": true},
				},
				"positionals": []any{
					map[string]any{"name": "dir", "type": "string", "required": true},
				},
			},
		},
	}
	spec, err := argsParseSpec(specRaw)
	if err != nil {
		t.Fatal(err)
	}
	// Custom help options bypass required option/positional validation.
	res := argsRunParse(spec, []string{"build", "--plain-help"})
	if res["ok"] != true || res["help"] != true || res["help_context"] != "build" {
		t.Fatalf("plain help_view result = %#v", res)
	}
	plain := res["help_text"].(string)
	if strings.Contains(plain, "## Options") || !strings.Contains(plain, "[#6][#bold]Usage:[#-]") || !strings.Contains(plain, "--target") {
		t.Fatalf("plain help_view text = %q", plain)
	}
	res = argsRunParse(spec, []string{"--md-help"})
	if res["ok"] != true || res["help"] != true || res["help_context"] != "" {
		t.Fatalf("markdown help_view result = %#v", res)
	}
	md := res["help_text"].(string)
	if !strings.Contains(md, "[#bold]") || strings.Contains(md, "## Options") {
		t.Fatalf("markdown help_view text = %q", md)
	}
	// Normal parsing still validates required arguments.
	res = argsRunParse(spec, []string{"build"})
	if res["ok"] != false || !strings.Contains(res["error"].(string), "missing required option") {
		t.Fatalf("normal validation changed: %#v", res)
	}
	bad := argsTestSpec()
	bad["options"].([]any)[0].(map[string]any)["help_view"] = "text" // count option
	if _, err := argsParseSpec(bad); err == nil || !strings.Contains(err.Error(), "only valid for bool") {
		t.Fatalf("invalid help_view type error = %v", err)
	}
	bad = argsTestSpec()
	bad["options"].([]any)[0].(map[string]any)["help_view"] = "xml"
	if _, err := argsParseSpec(bad); err == nil || !strings.Contains(err.Error(), "help_view must be") {
		t.Fatalf("invalid help_view format error = %v", err)
	}
}

func TestArgsRunInternalPolicyAndHelpErrors(t *testing.T) {
	specRaw := map[string]any{
		"program": "tool",
		"options": []any{
			map[string]any{"name": "verbose", "short": "v", "type": "bool"},
		},
		"commands": map[string]any{
			"build": map[string]any{
				"help": "Build",
				"positionals": []any{
					map[string]any{"name": "dir", "type": "string", "required": true},
				},
			},
		},
	}
	// Success returns parsed result and does not exit.
	res, exit, code, outText, errText := argsRunInternal(specRaw, []string{"build", "dist"}, nil)
	if exit || code != 0 || outText != "" || errText != "" || res["ok"] != true {
		t.Fatalf("run success = exit %v code %d out %q err %q res %#v", exit, code, outText, errText, res)
	}
	// Help prints help and exits with configured/default code.
	res, exit, code, outText, errText = argsRunInternal(specRaw, []string{"build", "--help"}, nil)
	if !exit || code != 0 || !strings.Contains(outText, "Usage:") || errText != "" || res["help"] != true {
		t.Fatalf("run help = exit %v code %d out %q err %q res %#v", exit, code, outText, errText, res)
	}
	// Missing required positional prints error + hint and exits 2.
	res, exit, code, outText, errText = argsRunInternal(specRaw, []string{"build"}, nil)
	if !exit || code != 2 || outText != "" || !strings.Contains(errText, "error:") || !strings.Contains(errText, "Try '--help'") {
		t.Fatalf("run error = exit %v code %d out %q err %q res %#v", exit, code, outText, errText, res)
	}
	// Options override exits and suppress hint.
	opts := map[string]any{"error_exit": 7, "help_exit": 3, "hint": false}
	_, exit, code, _, errText = argsRunInternal(specRaw, []string{"build"}, opts)
	if !exit || code != 7 || strings.Contains(errText, "Try '--help'") {
		t.Fatalf("run custom error = exit %v code %d err %q", exit, code, errText)
	}
	_, exit, code, outText, _ = argsRunInternal(specRaw, []string{"--help"}, opts)
	if !exit || code != 3 || !strings.Contains(outText, "Usage:") {
		t.Fatalf("run custom help = exit %v code %d out %q", exit, code, outText)
	}
	// Stale errors before --help are cleared in the help result.
	spec, err := argsParseSpec(specRaw)
	if err != nil {
		t.Fatal(err)
	}
	res = argsRunParse(spec, []string{"--bogus", "--help"})
	if res["ok"] != true || res["help"] != true || res["error"] != "" {
		t.Fatalf("help stale error not cleared: %#v", res)
	}
	if errs, ok := res["errors"].([]any); !ok || len(errs) != 0 {
		t.Fatalf("help stale errors not cleared: %#v", res["errors"])
	}
}

func TestArgsValidationAndMissingValues(t *testing.T) {
	parseSpec := func(spec map[string]any) map[string]any {
		parsed, err := argsParseSpec(spec)
		if err != nil {
			t.Fatalf("unexpected spec error: %v", err)
		}
		return argsRunParse(parsed, nil)
	}
	_ = parseSpec
	// Count defaults accept non-negative integers and increment.
	countSpec := map[string]any{
		"program": "t",
		"options": []any{
			map[string]any{"name": "verbose", "short": "v", "type": "count", "default": 2},
		},
	}
	parsed, err := argsParseSpec(countSpec)
	if err != nil {
		t.Fatalf("count default 2: %v", err)
	}
	res := argsRunParse(parsed, nil)
	if res["ok"] != true || res["options"].(map[string]any)["verbose"] != 2 {
		t.Fatalf("count default result = %#v", res)
	}
	res = argsRunParse(parsed, []string{"-v"})
	if res["ok"] != true || res["options"].(map[string]any)["verbose"] != 3 {
		t.Fatalf("count increment from default = %#v", res)
	}
	for _, bad := range []any{-1, 1.5, "2", true} {
		badSpec := map[string]any{
			"program": "t",
			"options": []any{
				map[string]any{"name": "verbose", "type": "count", "default": bad},
			},
		}
		if _, err := argsParseSpec(badSpec); err == nil {
			t.Fatalf("count default %#v should fail", bad)
		}
	}
	countChoices := map[string]any{
		"program": "t",
		"options": []any{
			map[string]any{"name": "verbose", "type": "count", "choices": []any{1, 2}},
		},
	}
	if _, err := argsParseSpec(countChoices); err == nil || !strings.Contains(err.Error(), "choices are not valid for count") {
		t.Fatalf("count choices error = %v", err)
	}
	// Boolean choices are enforced for explicit and implicit values.
	boolChoices := map[string]any{
		"program": "t",
		"options": []any{
			map[string]any{"name": "enabled", "long": "enabled", "type": "bool", "choices": []any{true}},
		},
	}
	parsed, err = argsParseSpec(boolChoices)
	if err != nil {
		t.Fatal(err)
	}
	res = argsRunParse(parsed, []string{"--enabled=false"})
	if res["ok"] != false || !strings.Contains(res["error"].(string), "expected one of true") {
		t.Fatalf("bool choice false accepted: %#v", res)
	}
	res = argsRunParse(parsed, []string{"--enabled"})
	if res["ok"] != true || res["options"].(map[string]any)["enabled"] != true {
		t.Fatalf("bool choice true rejected: %#v", res)
	}
	boolChoices["options"].([]any)[0].(map[string]any)["choices"] = []any{false}
	parsed, err = argsParseSpec(boolChoices)
	if err != nil {
		t.Fatal(err)
	}
	res = argsRunParse(parsed, []string{"--enabled"})
	if res["ok"] != false || !strings.Contains(res["error"].(string), "expected one of false") {
		t.Fatalf("implicit bool true violated choices: %#v", res)
	}
	// Option-looking separate values are rejected; attached/equals and negative numbers work.
	valueSpec := map[string]any{
		"program": "t",
		"options": []any{
			map[string]any{"name": "output", "short": "o", "long": "output", "type": "string"},
			map[string]any{"name": "verbose", "short": "v", "long": "verbose", "type": "bool"},
			map[string]any{"name": "jobs", "short": "j", "long": "jobs", "type": "int"},
			map[string]any{"name": "ratio", "long": "ratio", "type": "number"},
		},
	}
	parsed, err = argsParseSpec(valueSpec)
	if err != nil {
		t.Fatal(err)
	}
	missingCases := [][]string{
		{"--output", "--verbose"},
		{"-o", "-v"},
		{"--jobs", "--verbose"},
		{"--output", "--"},
	}
	for _, argv := range missingCases {
		res = argsRunParse(parsed, argv)
		if res["ok"] != false || !strings.Contains(res["error"].(string), "requires a value") {
			t.Fatalf("missing value %v = %#v", argv, res)
		}
	}
	res = argsRunParse(parsed, []string{"--output=-x"})
	if res["ok"] != true || res["options"].(map[string]any)["output"] != "-x" {
		t.Fatalf("equals option value = %#v", res)
	}
	res = argsRunParse(parsed, []string{"-o-x"})
	if res["ok"] != true || res["options"].(map[string]any)["output"] != "-x" {
		t.Fatalf("attached option value = %#v", res)
	}
	res = argsRunParse(parsed, []string{"--jobs", "-3"})
	if res["ok"] != true || res["options"].(map[string]any)["jobs"] != -3 {
		t.Fatalf("negative int value = %#v", res)
	}
	res = argsRunParse(parsed, []string{"--ratio", "-1.5"})
	if res["ok"] != true || res["options"].(map[string]any)["ratio"] != -1.5 {
		t.Fatalf("negative number value = %#v", res)
	}
	res = argsRunParse(parsed, []string{"--output", "-"})
	if res["ok"] != true || res["options"].(map[string]any)["output"] != "-" {
		t.Fatalf("lone dash value = %#v", res)
	}
	// Positional ordering validation.
	badPos := map[string]any{
		"program": "t",
		"positionals": []any{
			map[string]any{"name": "prefix", "required": false},
			map[string]any{"name": "filename", "required": true},
		},
	}
	if _, err := argsParseSpec(badPos); err == nil || !strings.Contains(err.Error(), "required positional cannot follow") {
		t.Fatalf("optional before required error = %v", err)
	}
	badVariadic := map[string]any{
		"program": "t",
		"positionals": []any{
			map[string]any{"name": "prefix", "required": false},
			map[string]any{"name": "rest", "variadic": true, "required": true},
		},
	}
	if _, err := argsParseSpec(badVariadic); err == nil || !strings.Contains(err.Error(), "required positional cannot follow") {
		t.Fatalf("optional before required variadic error = %v", err)
	}
	// Presence-only help flags reject attached values.
	helpSpec := map[string]any{
		"program": "t",
		"options": []any{
			map[string]any{"name": "plain-help", "long": "plain-help", "type": "bool", "help_view": "text"},
		},
	}
	parsed, err = argsParseSpec(helpSpec)
	if err != nil {
		t.Fatal(err)
	}
	for _, argv := range [][]string{{"--plain-help=false"}, {"--plain-help=true"}, {"--help=true"}} {
		res = argsRunParse(parsed, argv)
		if res["ok"] != false || res["help"] != false || !strings.Contains(res["error"].(string), "does not take a value") {
			t.Fatalf("help attached value %v = %#v", argv, res)
		}
	}
	res = argsRunParse(parsed, []string{"--plain-help"})
	if res["ok"] != true || res["help"] != true {
		t.Fatalf("plain-help presence = %#v", res)
	}
	res = argsRunParse(parsed, []string{"--help"})
	if res["ok"] != true || res["help"] != true {
		t.Fatalf("help presence = %#v", res)
	}
}

func TestArgsRunCLISubprocess(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "za-args-cli-test")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build za binary: %v\n%s", err, out)
	}
	script := filepath.Join(t.TempDir(), "cli.za")
	scriptCode := `spec = map(
    .program "argtest",
    .options [
        map(.name "output", .short "o", .long "output", .type "string", .required true),
    ]
)
res = args::run(spec, argv())
println res.options.output
`
	if err := os.WriteFile(script, []byte(scriptCode), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(argv ...string) (string, string, int) {
		cmd := exec.Command(exe, append([]string{script}, argv...)...)
		var out, errb bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errb
		err := cmd.Run()
		code := 0
		if err != nil {
			ee, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("run %v: %v", argv, err)
			}
			code = ee.ExitCode()
		}
		return out.String(), errb.String(), code
	}
	stdout, stderr, code := run("--help")
	if code != 0 || !strings.Contains(stdout, "Usage:") || stderr != "" {
		t.Fatalf("CLI help: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	stdout, stderr, code = run("-o", "out.txt")
	if code != 0 || strings.TrimSpace(stdout) != "out.txt" || stderr != "" {
		t.Fatalf("CLI success: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	stdout, stderr, code = run("--bogus")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "error:") || !strings.Contains(stderr, "Try '--help'") {
		t.Fatalf("CLI error: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestArgsShortHelpValuesCountOverflowAndImplicitChoices(t *testing.T) {
	// Short automatic and custom help flags reject attached values.
	helpSpec := map[string]any{
		"program": "t",
		"options": []any{
			map[string]any{"name": "verbose", "short": "v", "type": "bool"},
			map[string]any{"name": "plain-help", "short": "p", "long": "plain-help", "type": "bool", "help_view": "text"},
		},
	}
	parsed, err := argsParseSpec(helpSpec)
	if err != nil {
		t.Fatal(err)
	}
	for _, argv := range [][]string{{"-h=false"}, {"-h=true"}, {"-p=false"}} {
		res := argsRunParse(parsed, argv)
		if res["ok"] != false || res["help"] != false || !strings.Contains(res["error"].(string), "does not take a value") {
			t.Fatalf("short help attached value %v = %#v", argv, res)
		}
	}
	for _, argv := range [][]string{{"-h"}, {"-p"}, {"-vp"}} {
		res := argsRunParse(parsed, argv)
		if res["ok"] != true || res["help"] != true {
			t.Fatalf("short help cluster %v = %#v", argv, res)
		}
	}
	// Count increments must not overflow int.
	maxInt := int(^uint(0) >> 1)
	countSpec := map[string]any{
		"program": "t",
		"options": []any{
			map[string]any{"name": "verbose", "short": "v", "type": "count", "default": maxInt},
		},
	}
	parsed, err = argsParseSpec(countSpec)
	if err != nil {
		t.Fatal(err)
	}
	res := argsRunParse(parsed, nil)
	if res["ok"] != true || res["options"].(map[string]any)["verbose"] != maxInt {
		t.Fatalf("max count default = %#v", res)
	}
	res = argsRunParse(parsed, []string{"-v"})
	if res["ok"] != false || !strings.Contains(res["error"].(string), "count overflow") {
		t.Fatalf("count overflow = %#v", res)
	}
	// Choices constrain explicit values and declared defaults; implicit zero values stay available.
	choiceSpec := map[string]any{
		"program": "t",
		"options": []any{
			map[string]any{"name": "enabled", "long": "enabled", "type": "bool", "choices": []any{true}},
			map[string]any{"name": "level", "long": "level", "type": "int", "choices": []any{1, 2}},
		},
	}
	parsed, err = argsParseSpec(choiceSpec)
	if err != nil {
		t.Fatal(err)
	}
	res = argsRunParse(parsed, nil)
	if res["ok"] != true {
		t.Fatalf("implicit choice result failed: %#v", res)
	}
	opts := res["options"].(map[string]any)
	if opts["enabled"] != false || opts["level"] != 0 {
		t.Fatalf("implicit values = %#v", opts)
	}
	prov := res["provided"].(map[string]any)
	if len(prov) != 0 {
		t.Fatalf("implicit values marked provided: %#v", prov)
	}
	res = argsRunParse(parsed, []string{"--enabled=false"})
	if res["ok"] != false || !strings.Contains(res["error"].(string), "expected one of true") {
		t.Fatalf("explicit bool choice = %#v", res)
	}
}

func TestArgsStdlibNamespaceRegistrationAndCalls(t *testing.T) {
	buildStandardLib()
	if stdCategoryLocalFunctions["args"] == nil {
		t.Fatal("args namespace not registered")
	}
	if stdCategoryLocalFunctions["args"]["parse"] == nil || stdCategoryLocalFunctions["args"]["help"] == nil {
		t.Fatal("args::parse/help missing")
	}
	if stdlib["args::parse"] != nil {
		t.Fatal("args namespace should not register flat global names")
	}
	if _, ok := lookupNamespaceFunctionHelp("args::parse"); !ok {
		t.Fatal("args::parse help metadata missing")
	}
	out, err := argsStdHelp("", 0, nil, argsTestSpec())
	if err != nil {
		t.Fatalf("args::help error: %v", err)
	}
	if !strings.Contains(out.(string), "Usage:") {
		t.Fatalf("args::help output = %q", out)
	}
	mismatch, err := argsStdParse("", 0, nil, argsTestSpec(), []any{"-v", "--need", "x", "in"})
	if err != nil {
		t.Fatalf("args::parse error: %v", err)
	}
	if mismatch.(map[string]any)["ok"] != true {
		t.Fatalf("args::parse failed: %#v", mismatch)
	}
}
