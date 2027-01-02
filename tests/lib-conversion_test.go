package main

import (
	"strings"
	"testing"
)

func init() {
	buildStandardLib()
}

func TestHexEncodeString(t *testing.T) {
	got, err := stdlib["hex_encode"]("", 0, nil, "Hello")
	if err != nil {
		t.Fatalf("hex_encode(Hello) failed: %v", err)
	}
	if got.(string) != "48656c6c6f" {
		t.Errorf("hex_encode(Hello) = %q, want 48656c6c6f", got.(string))
	}

	// Empty string
	got, err = stdlib["hex_encode"]("", 0, nil, "")
	if err != nil {
		t.Fatalf("hex_encode() failed: %v", err)
	}
	if got.(string) != "" {
		t.Errorf("hex_encode() = %q, want empty", got.(string))
	}

	// Special bytes
	got, err = stdlib["hex_encode"]("", 0, nil, "\x00\x01\xff")
	if err != nil {
		t.Fatalf("hex_encode(special) failed: %v", err)
	}
	if got.(string) != "0001ff" {
		t.Errorf("hex_encode(special) = %q, want 0001ff", got.(string))
	}
}

func TestHexEncodeBytes(t *testing.T) {
	bytes := []uint8{72, 101, 108, 108, 111}
	got, err := stdlib["hex_encode"]("", 0, nil, bytes)
	if err != nil {
		t.Fatalf("hex_encode(bytes) failed: %v", err)
	}
	if got.(string) != "48656c6c6f" {
		t.Errorf("hex_encode(bytes) = %q, want 48656c6c6f", got.(string))
	}

	// Empty bytes
	empty := []uint8{}
	got, err = stdlib["hex_encode"]("", 0, nil, empty)
	if err != nil {
		t.Fatalf("hex_encode(empty) failed: %v", err)
	}
	if got.(string) != "" {
		t.Errorf("hex_encode(empty) = %q, want empty", got.(string))
	}
}

func TestHexDecode(t *testing.T) {
	got, err := stdlib["hex_decode"]("", 0, nil, "48656c6c6f")
	if err != nil {
		t.Fatalf("hex_decode(48656c6c6f) failed: %v", err)
	}
	b := got.([]uint8)
	if len(b) != 5 || b[0] != 72 || b[1] != 101 || b[2] != 108 || b[3] != 108 || b[4] != 111 {
		t.Errorf("hex_decode(48656c6c6f) = %v, want [72 101 108 108 111]", b)
	}

	// Empty string
	got, err = stdlib["hex_decode"]("", 0, nil, "")
	if err != nil {
		t.Fatalf("hex_decode() failed: %v", err)
	}
	b = got.([]uint8)
	if len(b) != 0 {
		t.Errorf("hex_decode() = %v, want empty", b)
	}

	// Uppercase
	got, err = stdlib["hex_decode"]("", 0, nil, "48656C6C6F")
	if err != nil {
		t.Fatalf("hex_decode(uppercase) failed: %v", err)
	}
	b = got.([]uint8)
	if len(b) != 5 || b[0] != 72 {
		t.Errorf("hex_decode(uppercase) = %v, want [72 ...]", b)
	}

	// Odd length should error
	_, err = stdlib["hex_decode"]("", 0, nil, "abc")
	if err == nil {
		t.Errorf("hex_decode(abc) should have failed with odd length")
	}

	// Invalid hex should error
	_, err = stdlib["hex_decode"]("", 0, nil, "zzzz")
	if err == nil {
		t.Errorf("hex_decode(zzzz) should have failed with invalid hex")
	}
}

func TestHexRoundTrip(t *testing.T) {
	original := "The quick brown fox jumps over the lazy dog!"
	encoded, err := stdlib["hex_encode"]("", 0, nil, original)
	if err != nil {
		t.Fatalf("hex_encode failed: %v", err)
	}

	decoded, err := stdlib["hex_decode"]("", 0, nil, encoded.(string))
	if err != nil {
		t.Fatalf("hex_decode failed: %v", err)
	}

	b := decoded.([]uint8)
	roundTrip := string(b)
	if roundTrip != original {
		t.Errorf("round-trip failed: %q != %q", roundTrip, original)
	}
}

func TestUrlEncode(t *testing.T) {
	got, err := stdlib["url_encode"]("", 0, nil, "hello world")
	if err != nil {
		t.Fatalf("url_encode failed: %v", err)
	}
	if got.(string) != "hello+world" {
		t.Errorf("url_encode(hello world) = %q, want hello+world", got.(string))
	}

	// No special chars
	got, err = stdlib["url_encode"]("", 0, nil, "hello")
	if err != nil {
		t.Fatalf("url_encode failed: %v", err)
	}
	if got.(string) != "hello" {
		t.Errorf("url_encode(hello) = %q, want hello", got.(string))
	}

	// Empty string
	got, err = stdlib["url_encode"]("", 0, nil, "")
	if err != nil {
		t.Fatalf("url_encode failed: %v", err)
	}
	if got.(string) != "" {
		t.Errorf("url_encode() = %q, want empty", got.(string))
	}
}

func TestUrlDecode(t *testing.T) {
	got, err := stdlib["url_decode"]("", 0, nil, "hello%20world")
	if err != nil {
		t.Fatalf("url_decode failed: %v", err)
	}
	if got.(string) != "hello world" {
		t.Errorf("url_decode(hello%%20world) = %q, want hello world", got.(string))
	}

	// Plus handling
	got, err = stdlib["url_decode"]("", 0, nil, "hello+world")
	if err != nil {
		t.Fatalf("url_decode failed: %v", err)
	}
	if got.(string) != "hello world" {
		t.Errorf("url_decode(hello+world) = %q, want hello world", got.(string))
	}

	// Special chars
	got, err = stdlib["url_decode"]("", 0, nil, "a%2Bb%3Dc%26d%3De")
	if err != nil {
		t.Fatalf("url_decode failed: %v", err)
	}
	if got.(string) != "a+b=c&d=e" {
		t.Errorf("url_decode(special) = %q, want a+b=c&d=e", got.(string))
	}

	// Empty string
	got, err = stdlib["url_decode"]("", 0, nil, "")
	if err != nil {
		t.Fatalf("url_decode failed: %v", err)
	}
	if got.(string) != "" {
		t.Errorf("url_decode() = %q, want empty", got.(string))
	}

	// Invalid encoding should error
	_, err = stdlib["url_decode"]("", 0, nil, "%zz")
	if err == nil {
		t.Errorf("url_decode(%%zz) should have failed")
	}
}

func TestUrlRoundTrip(t *testing.T) {
	originals := []string{
		"hello world",
		"a+b=c&d=e",
		"path/to/file.txt",
		"key=value&foo=bar",
	}

	for _, original := range originals {
		encoded, err := stdlib["url_encode"]("", 0, nil, original)
		if err != nil {
			t.Fatalf("url_encode(%q) failed: %v", original, err)
		}

		decoded, err := stdlib["url_decode"]("", 0, nil, encoded.(string))
		if err != nil {
			t.Fatalf("url_decode(%q) failed: %v", encoded.(string), err)
		}

		// Note: QueryEscape/QueryUnescape may not be perfectly round-trip for some chars
		if decoded.(string) != original {
			t.Errorf("round-trip failed for %q: got %q", original, decoded.(string))
		}
	}
}

func TestMarkdownLegacyBackend(t *testing.T) {
	if got := md2ansi("# Hello"); got != "[#fblue][#bold]Hello[#boff][#-]" {
		t.Fatalf("md2ansi heading = %q", got)
	}
	if got := md2ansi("plain **bold** __b__ *i* _it_ ~~s~~ `c` ^up^ ~sub~"); got != "plain [#fgreen]bold[#-] [#fgreen]b[#-] [#i1]i[#i0] [#i1]it[#i0] [#crossed]s[#-] [#1]c[#-] [#underline]up[#-] [#dim]sub[#-]" {
		t.Fatalf("md2ansi inline = %q", got)
	}
	if got := md2ansi("before\n\n- one\n- **two**\n\n> quote"); got != "before\n\n[#dim][#fred]- one[#-]\n[#dim][#fred]- [#fgreen]two[#-][#-]\n\n[#dim][#fred]> quote[#-]" {
		t.Fatalf("md2ansi blocks = %q", got)
	}
	got, err := stdlib["md2ansi"]("", 0, nil, "# Hello")
	if err != nil {
		t.Fatal(err)
	}
	if got.(string) != "\n[#fblue][#bold]Hello[#boff][#-]\n" {
		t.Fatalf("stdlib md2ansi = %q", got.(string))
	}
}

func TestMarkdownFrontendBlocks(t *testing.T) {
	src := "# Title\n\nParagraph with **bold**, *italic* and `code`.\n\n- one\n- two\n\n> quoted **text**\n\n```go\nx := 1\n```"
	blocks := parseMarkdownDocument(src)
	kinds := []mdBlockKind{}
	for _, b := range blocks {
		kinds = append(kinds, b.Kind)
	}
	if len(blocks) < 7 {
		t.Fatalf("blocks = %#v", kinds)
	}
	if blocks[0].Kind != mdBlockHeading || blocks[0].Level != 1 {
		t.Fatalf("first block not heading: %#v", blocks[0])
	}
	if blocks[2].Kind != mdBlockParagraph {
		t.Fatalf("paragraph block = %#v", blocks[2])
	}
	foundList := false
	foundQuote := false
	foundCode := false
	for _, b := range blocks {
		if b.Kind == mdBlockList && len(b.Items) == 2 && !b.Ordered {
			foundList = true
		}
		if b.Kind == mdBlockQuote && len(b.QuoteLines) == 1 {
			foundQuote = true
			hasBold := false
			for _, sp := range b.QuoteLines[0] {
				if sp.Bold {
					hasBold = true
				}
			}
			if !hasBold {
				t.Fatalf("quote lost bold span: %#v", b.QuoteLines[0])
			}
		}
		if b.Kind == mdBlockCode && b.Info == "go" && len(b.Lines) == 1 && b.Lines[0] == "x := 1" {
			foundCode = true
		}
	}
	if !foundList || !foundQuote || !foundCode {
		t.Fatalf("missing blocks: list=%v quote=%v code=%v", foundList, foundQuote, foundCode)
	}
	lines := rtuiMarkdownLines("This is a **wrapped bold** paragraph with *italic* and `code`.", 12)
	if len(lines) < 2 {
		t.Fatalf("expected wrapped lines, got %#v", lines)
	}
	for _, line := range lines {
		if line.Width > 12 {
			t.Fatalf("line exceeded width: %#v", line)
		}
	}
	foundBold, foundItalic, foundCode := false, false, false
	for _, line := range lines {
		for _, sp := range line.Spans {
			if sp.Attr&rtuiAttrBold != 0 && strings.Contains(sp.Text, "bold") {
				foundBold = true
			}
			if sp.Attr&rtuiAttrItalic != 0 {
				foundItalic = true
			}
			if sp.Role == "input" {
				foundCode = true
			}
		}
	}
	if !foundBold || !foundItalic || !foundCode {
		t.Fatalf("missing inline styles: bold=%v italic=%v code=%v lines=%#v", foundBold, foundItalic, foundCode, lines)
	}
}

func TestJSONEncodeEscapeHTMLOption(t *testing.T) {
	v := map[string]any{
		"maintainer": "Grafana Labs <hello@grafana.com>",
		"url":        "https://example.test/?a=1&b=2",
	}
	escaped, err := stdlib["json_encode"]("", 0, nil, v)
	if err != nil {
		t.Fatal(err)
	}
	es := escaped.(string)
	if !strings.Contains(es, `\u003chello@grafana.com\u003e`) || !strings.Contains(es, `a=1\u0026b=2`) {
		t.Fatalf("default json_encode did not HTML-escape: %q", es)
	}
	raw, err := stdlib["json_encode"]("", 0, nil, v, false)
	if err != nil {
		t.Fatal(err)
	}
	rs := raw.(string)
	if !strings.Contains(rs, `<hello@grafana.com>`) || !strings.Contains(rs, `a=1&b=2`) {
		t.Fatalf("json_encode(raw) lost literal characters: %q", rs)
	}
	if strings.Contains(rs, `\u003c`) || strings.Contains(rs, `\u003e`) || strings.Contains(rs, `\u0026`) {
		t.Fatalf("json_encode(raw) still HTML-escaped: %q", rs)
	}
	if strings.Contains(rs, "\n") {
		t.Fatalf("json_encode(raw) added trailing newline: %q", rs)
	}
	if _, err := stdlib["json_encode"]("", 0, nil, v, "no"); err == nil {
		t.Fatal("json_encode accepted non-bool escape option")
	}
}
