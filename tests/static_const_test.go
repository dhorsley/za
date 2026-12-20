package main

import (
	"context"
	"strings"
	"testing"

	"za/lexer"
)

func TestStaticConstTokensAndNames(t *testing.T) {
	if len(lexer.TokNames) != int(END_STATEMENTS) {
		t.Fatalf("len(TokNames)=%d, want END_STATEMENTS=%d", len(lexer.TokNames), END_STATEMENTS)
	}
	if C_Const <= START_STATEMENTS || C_Const >= END_STATEMENTS {
		t.Fatalf("C_Const (%d) not in statement/keyword range (%d..%d)", C_Const, START_STATEMENTS, END_STATEMENTS)
	}
	if C_Static <= START_STATEMENTS || C_Static >= END_STATEMENTS {
		t.Fatalf("C_Static (%d) not in statement/keyword range (%d..%d)", C_Static, START_STATEMENTS, END_STATEMENTS)
	}
	if lexer.TokNames[C_Const] != "CONST" {
		t.Fatalf("TokNames[C_Const]=%q, want CONST", lexer.TokNames[C_Const])
	}
	if lexer.TokNames[C_Static] != "STATIC" {
		t.Fatalf("TokNames[C_Static]=%q, want STATIC", lexer.TokNames[C_Static])
	}
}

func TestStaticConstTokenize(t *testing.T) {
	binder := func(fs uint32, name string) uint64 { return 0 }
	input := "static const X = 1\nconst Y = 2\nglobal const Z = 3\n"
	curLine := int16(0)
	start := 0
	seen := map[int64]bool{}
	for start < len(input) {
		res, err := lexer.NextToken(input, 1, &curLine, start, binder)
		if err != nil {
			t.Fatalf("lexer error: %v", err)
		}
		seen[res.Tok.TokType] = true
		if res.Eof {
			break
		}
		start = res.Pos
	}
	if !seen[C_Static] || !seen[C_Const] {
		t.Fatalf("expected STATIC and CONST tokens, got %v", seen)
	}
}

func TestModuleScopeStaticReadWriteIsolation(t *testing.T) {
	sc := &moduleScope{namespace: "m", ident: make([]Variable, identInitialSize), bindings: make(map[string]uint64)}
	xbin := sc.bindName("x")
	sc.ident[xbin] = Variable{IName: "x", IValue: 1, IKind: kint, ITyped: true, declared: true}
	cbin := sc.bindName("K")
	sc.ident[cbin] = Variable{IName: "K", IValue: 10, declared: true, readonly: true}

	if v, ok := sc.value("x", nil); !ok || v != 1 {
		t.Fatalf("initial static value = %v, %v", v, ok)
	}
	if err := sc.set("x", 2, nil); err != nil {
		t.Fatalf("set static : %v", err)
	}
	if v, _ := sc.value("x", nil); v != 2 {
		t.Fatalf("updated static value = %v", v)
	}
	if err := sc.set("K", 20, nil); err == nil || !strings.Contains(err.Error(), "const") {
		t.Fatalf("const write error = %v, want const rejection", err)
	}
	if v, _ := sc.value("K", nil); v != 10 {
		t.Fatalf("const changed to %v", v)
	}
}

func TestStaticLockIsReentrantInContext(t *testing.T) {
	ctx, st := newStaticContext(context.Background())
	if ctx == nil || st == nil {
		t.Fatal("newStaticContext returned nil")
	}
	release := staticAcquireWrite(st)
	release2 := staticAcquireWrite(st)
	r := staticAcquireRead(st)
	r.release()
	release2.release()
	release.release()
	if st.writeDepth != 0 {
		t.Fatalf("writeDepth=%d after release, want 0", st.writeDepth)
	}
}

func TestNamespaceScopeUnsetAndConstRejection(t *testing.T) {
    sc := &moduleScope{namespace: "ns", ident: make([]Variable, identInitialSize), bindings: make(map[string]uint64)}
    xbin := sc.bindName("x")
    sc.ident[xbin] = Variable{IName: "x", IValue: 1, declared: true}
    kbin := sc.bindName("K")
    sc.ident[kbin] = Variable{IName: "K", IValue: 2, declared: true, readonly: true}
    if err := sc.unset("x", nil); err != nil {
        t.Fatalf("unset mutable static: %v", err)
    }
    if v, ok := sc.value("x", nil); ok {
        t.Fatalf("unset static still visible: %v", v)
    }
    if err := sc.unset("K", nil); err == nil || !strings.Contains(err.Error(), "const") {
        t.Fatalf("unset const error = %v", err)
    }
    if v, ok := sc.value("K", nil); !ok || v != 2 {
        t.Fatalf("const changed after failed unset: %v %v", v, ok)
    }
}
