package main

import (
	"reflect"
	"testing"
)

func BenchmarkModuleScopeStaticRead(b *testing.B) {
	sc := &moduleScope{namespace: "bench", ident: make([]Variable, identInitialSize), bindings: make(map[string]uint64)}
	bin := sc.bindName("count")
	sc.ident[bin] = Variable{IName: "count", IValue: 1, declared: true}
	ctx, st := newStaticContext(nil)
	_ = ctx
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := sc.value("count", st); !ok {
			b.Fatal("missing static")
		}
	}
}

func BenchmarkStaticAssignLockUncontended(b *testing.B) {
	ctx, st := newStaticContext(nil)
	_ = ctx
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		release := staticAcquireWrite(st)
		release.release()
	}
}

func BenchmarkLocalReadNoModuleScopes(b *testing.B) {
	// With no module scopes registered, static lookup short-circuits via an atomic.
	for i := 0; i < b.N; i++ {
		if _, ok := lookupStaticCurrentOrUse("main", "x", nil); ok {
			b.Fatal("unexpected static")
		}
	}
}

func BenchmarkModuleScopeStaticConstRead(b *testing.B) {
	sc := &moduleScope{namespace: "bench", ident: make([]Variable, identInitialSize), bindings: make(map[string]uint64)}
	bin := sc.bindName("LIMIT")
	sc.ident[bin] = Variable{IName: "LIMIT", IValue: 128, declared: true, readonly: true}
	_, st := newStaticContext(nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := sc.value("LIMIT", st); !ok {
			b.Fatal("missing static const")
		}
	}
}

func BenchmarkModuleScopeStaticIncrement(b *testing.B) {
	sc := &moduleScope{namespace: "bench", ident: make([]Variable, identInitialSize), bindings: make(map[string]uint64)}
	bin := sc.bindName("count")
	sc.ident[bin] = Variable{IName: "count", IValue: 0, IKind: kint, ITyped: true, declared: true}
	_, st := newStaticContext(nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rel := staticAcquireWrite(st)
		v, _ := sc.value("count", st)
		_ = sc.set("count", v.(int)+1, st)
		rel.release()
	}
}

func BenchmarkStructMatchOrdinary(b *testing.B) {
	type benchOrdinary struct {
		A int
		B string
	}
	v := benchOrdinary{A: 1, B: "x"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = struct_match(v)
	}
}

func BenchmarkNativeStructFieldLookupOrdinary(b *testing.B) {
	type benchOrdinary struct {
		A int
		B string
	}
	v := reflect.New(reflect.TypeOf(benchOrdinary{})).Elem()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = nativeStructFieldByName(v, "A")
	}
}

func BenchmarkNativeStructFieldLookupNative(b *testing.B) {
	v := reflect.New(reflect.TypeOf(UserInfo{})).Elem()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = nativeStructFieldByName(v, "Username")
	}
}
