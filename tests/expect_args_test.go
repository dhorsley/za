// expect_args_test.go
package main

import (
    "math/big"
    "os"
    "strconv"
    "strings"
    "testing"
)

func TestExpectArgsSuccess(t *testing.T) {
    // Case 1: no args, no variants → should succeed
    ok, err := expect_args("foo", []any{}, 0)
    if !ok || err != nil {
        t.Fatalf("expect_args(\"foo\", [], 0) expected (true, nil), got (%v, %v)", ok, err)
    }

    // Case 2: two numeric arguments
    args := []any{3, 4.5}
    ok, err = expect_args("add", args, 1, "2", "number", "number")
    if !ok || err != nil {
        t.Fatalf("expect_args(\"add\", [3, 4.5], 1, \"2\", \"number\", \"number\") failed: %v", err)
    }

    // Case 3: big‐int variant
    bigVal := big.NewInt(42)
    ok, err = expect_args("bigcalc", []any{bigVal}, 1, "1", "bignumber")
    if !ok || err != nil {
        t.Fatalf("expect_args(\"bigcalc\", [*big.Int], 1, \"1\", \"bignumber\") failed: %v", err)
    }

    // Case 4: slice variant
    sliceArg := []any{1, "x", true}
    ok, err = expect_args("scan", []any{sliceArg}, 1, "1", "[]any")
    if !ok || err != nil {
        t.Fatalf("expect_args(\"scan\", [[]any], 1, \"1\", \"[]any\") failed: %v", err)
    }
}

func TestExpectArgsFailure(t *testing.T) {
    // Wrong count
    ok, err := expect_args("foo", []any{1}, 1, "2", "number", "number")
    if ok || err == nil {
        t.Fatalf("expect_args should fail on wrong arg count, got (%v, %v)", ok, err)
    }

    // Nil value inside args
    args := []any{nil}
    ok, err = expect_args("foo", args, 1, "1", "number")
    if ok || err == nil {
        t.Fatalf("expect_args should reject nil value, got (%v, %v)", ok, err)
    }

    // Type mismatch
    args2 := []any{1, "not a number"}
    ok, err = expect_args("foo", args2, 1, "2", "number", "number")
    if ok || err == nil {
        t.Fatalf("expect_args should reject wrong type, got (%v, %v)", ok, err)
    }
}

func splitExpectArgsTopLevel(s string) []string {
    var out []string
    depth := 0
    start := 0
    var quote byte
    escaped := false
    for i := 0; i < len(s); i++ {
        c := s[i]
        if quote != 0 {
            if quote != '`' && escaped {
                escaped = false
                continue
            }
            if quote != '`' && c == '\\' {
                escaped = true
                continue
            }
            if c == quote {
                quote = 0
            }
            continue
        }
        switch c {
        case '"', '`':
            quote = c
        case '(', '[', '{':
            depth++
        case ')', ']', '}':
            depth--
        case ',':
            if depth == 0 {
                out = append(out, strings.TrimSpace(s[start:i]))
                start = i + 1
            }
        }
    }
    out = append(out, strings.TrimSpace(s[start:]))
    return out
}

func findExpectArgsClose(s string, start int) int {
    depth := 1
    var quote byte
    escaped := false
    for i := start; i < len(s); i++ {
        c := s[i]
        if quote != 0 {
            if quote != '`' && escaped {
                escaped = false
                continue
            }
            if quote != '`' && c == '\\' {
                escaped = true
                continue
            }
            if c == quote {
                quote = 0
            }
            continue
        }
        switch c {
        case '"', '`':
            quote = c
        case '(':
            depth++
        case ')':
            depth--
            if depth == 0 {
                return i
            }
        }
    }
    return -1
}

func stripGoComments(src string) string {
    var b strings.Builder
    var quote byte
    escaped := false
    for i := 0; i < len(src); i++ {
        c := src[i]
        if quote != 0 {
            b.WriteByte(c)
            if quote != '`' && escaped {
                escaped = false
                continue
            }
            if quote != '`' && c == '\\' {
                escaped = true
                continue
            }
            if c == quote {
                quote = 0
            }
            continue
        }
        if c == '"' || c == '`' {
            quote = c
            b.WriteByte(c)
            continue
        }
        if c == '/' && i+1 < len(src) && src[i+1] == '/' {
            i += 2
            for i < len(src) && src[i] != '\n' {
                i++
            }
            if i < len(src) {
                b.WriteByte('\n')
            }
            continue
        }
        if c == '/' && i+1 < len(src) && src[i+1] == '*' {
            i += 2
            for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
                if src[i] == '\n' {
                    b.WriteByte('\n')
                }
                i++
            }
            i++
            continue
        }
        b.WriteByte(c)
    }
    return b.String()
}

func TestExpectArgsRecipesAreConsistent(t *testing.T) {
    entries, err := os.ReadDir(".")
    if err != nil {
        t.Fatalf("read source directory: %v", err)
    }
    checked := 0
    for _, entry := range entries {
        name := entry.Name()
        if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
            continue
        }
        if !strings.HasPrefix(name, "lib-") && !strings.HasPrefix(name, "numeric_") {
            continue
        }
        data, err := os.ReadFile(name)
        if err != nil {
            t.Fatalf("read %s: %v", name, err)
        }
        src := stripGoComments(string(data))
        for pos := 0; ; {
            rel := strings.Index(src[pos:], "expect_args(")
            if rel < 0 {
                break
            }
            openStart := pos + rel + len("expect_args(")
            closeIdx := findExpectArgsClose(src, openStart)
            if closeIdx < 0 {
                t.Errorf("%s: unterminated expect_args call", name)
                break
            }
            callArgs := splitExpectArgsTopLevel(src[openStart:closeIdx])
            pos = closeIdx + 1
            if len(callArgs) < 3 || callArgs[1] != "args" {
                continue
            }
            variants, err := strconv.Atoi(callArgs[2])
            if err != nil || variants < 0 {
                t.Errorf("%s: invalid expect_args variants %q", name, callArgs[2])
                continue
            }
            var vals []string
            badLit := false
            for _, raw := range callArgs[3:] {
                if len(raw) < 2 || raw[0] != '"' {
                    t.Errorf("%s: non-string recipe token %q in %v", name, raw, callArgs[0])
                    badLit = true
                    break
                }
                v, err := strconv.Unquote(raw)
                if err != nil {
                    t.Errorf("%s: bad recipe literal %q: %v", name, raw, err)
                    badLit = true
                    break
                }
                vals = append(vals, v)
            }
            if badLit {
                continue
            }
            p := 0
            for v := 0; v < variants; v++ {
                if p >= len(vals) {
                    t.Errorf("%s: expect_args(%s) declares %d variants but recipes end at variant %d", name, callArgs[0], variants, v)
                    break
                }
                nc, err := strconv.Atoi(vals[p])
                if err != nil || nc < 0 {
                    t.Errorf("%s: expect_args(%s) variant %d has invalid count %q", name, callArgs[0], v, vals[p])
                    break
                }
                p++
                if p+nc > len(vals) {
                    t.Errorf("%s: expect_args(%s) variant %d count %d overruns %d remaining type entries", name, callArgs[0], v, nc, len(vals)-p)
                    break
                }
                p += nc
            }
            if p != len(vals) {
                t.Errorf("%s: expect_args(%s) has %d unparsed/trailing recipe entries", name, callArgs[0], len(vals)-p)
            }
            checked++
        }
    }
    if checked == 0 {
        t.Fatalf("no expect_args calls were audited")
    }
}

