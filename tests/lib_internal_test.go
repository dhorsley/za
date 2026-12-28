package main

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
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

	// Structured namespace metadata lists all RTUI functions with their details.
	expected := []string{
		"open", "close", "size", "clear", "put", "render", "invalidate",
		"color_rgb", "color_index", "theme_default", "theme_set", "theme_get",
		"create", "set", "get", "add", "remove", "poll", "focus", "focused",
		"post", "submit", "append", "from_md", "ansi_art", "ansi_art_file", "theme_from_tui", "suspend", "resume",
		"clipboard_set", "clipboard_get", "set_title", "notify", "synchronized_output",
		"bind_key", "unbind_key",
	}
	infos := sortedStdNamespaceFunctions()
	if len(infos) != len(expected) {
		t.Fatalf("namespace metadata has %d entries, want %d", len(infos), len(expected))
	}
	seen := map[string]bool{}
	for _, info := range infos {
		if info.Category != "rt" {
			t.Fatalf("unexpected namespace category %q", info.Category)
		}
		if info.Qualified != "rt::"+info.Name || info.Help.action == "" {
			t.Fatalf("incomplete namespace metadata: %+v", info)
		}
		seen[info.Name] = true
	}
	for _, name := range expected {
		if !seen[name] {
			t.Fatalf("namespace metadata missing rt::%s", name)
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
