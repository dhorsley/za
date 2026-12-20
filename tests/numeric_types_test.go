// numeric_types_test.go
package main

import (
	"math"
	"math/big"
	"reflect"
	"testing"
)

func TestPrimitiveArithmeticPromotions(t *testing.T) {
	if got, _ := primitiveArithmetic('+', int64(5), 1); !reflect.DeepEqual(got, any(int64(6))) {
		t.Fatalf("int64+int = %#v (%T), want int64(6)", got, got)
	}
	if got, _ := primitiveArithmetic('-', uint64(5), 1); !reflect.DeepEqual(got, any(uint64(4))) {
		t.Fatalf("uint64-int = %#v (%T), want uint64(4)", got, got)
	}
	if got, _ := primitiveArithmetic('+', float32(1.5), 2); !reflect.DeepEqual(got, any(float32(3.5))) {
		t.Fatalf("float32+int = %#v (%T), want float32(3.5)", got, got)
	}
	if got, _ := primitiveArithmetic('+', float32(1.5), float64(2.5)); !reflect.DeepEqual(got, any(float64(4.0))) {
		t.Fatalf("float32+float64 = %#v (%T), want float64(4)", got, got)
	}
	if got, _ := primitiveArithmetic('*', uint64(5), int64(3)); !reflect.DeepEqual(got, any(uint64(15))) {
		t.Fatalf("uint64*int64 = %#v (%T), want uint64(15)", got, got)
	}
	if got, _ := primitiveArithmetic('p', int64(2), int64(10)); !reflect.DeepEqual(got, any(int64(1024))) {
		t.Fatalf("int64**int64 = %#v (%T), want int64(1024)", got, got)
	}
	if got, _ := primitiveArithmetic('p', uint64(2), uint64(10)); !reflect.DeepEqual(got, any(uint64(1024))) {
		t.Fatalf("uint64**uint64 = %#v (%T), want uint64(1024)", got, got)
	}
	if got, _ := primitiveArithmetic('p', float32(2), int64(3)); !reflect.DeepEqual(got, any(float32(8))) {
		t.Fatalf("float32**int64 = %#v (%T), want float32(8)", got, got)
	}
}

func TestNumericUnaryAndBool(t *testing.T) {
	if got := unaryMinus(int64(7)); !reflect.DeepEqual(got, any(int64(-7))) {
		t.Fatalf("unaryMinus(int64) = %#v (%T)", got, got)
	}
	if got := unaryMinus(float32(1.5)); !reflect.DeepEqual(got, any(float32(-1.5))) {
		t.Fatalf("unaryMinus(float32) = %#v (%T)", got, got)
	}
	if got := unaryMinus(int8(7)); !reflect.DeepEqual(got, any(int8(-7))) {
		t.Fatalf("unaryMinus(int8) = %#v (%T)", got, got)
	}
	if got := unaryPlus(int8(7)); !reflect.DeepEqual(got, any(int8(7))) {
		t.Fatalf("unaryPlus(int8) = %#v (%T)", got, got)
	}
	trueVals := []any{true, 1, int8(1), int64(1), uint(1), uint8(1), uint64(1), float32(1), float64(1), 1.5, big.NewInt(1), big.NewFloat(1)}
	for _, v := range trueVals {
		if !asBool(v) {
			t.Fatalf("asBool(%#v) = false, want true", v)
		}
	}
	falseVals := []any{false, 0, int8(0), int64(0), uint(0), uint8(0), uint64(0), float32(0), float64(0), big.NewInt(0), big.NewFloat(0)}
	for _, v := range falseVals {
		if asBool(v) {
			t.Fatalf("asBool(%#v) = true, want false", v)
		}
	}
}

func TestNumericCompareAndEquality(t *testing.T) {
	if !compare(-5, uint64(3), SYM_LT).(bool) {
		t.Fatalf("compare(-5, uint64(3), <) should be true")
	}
	if !compare(uint64(1)<<63, int64(math.MaxInt64), SYM_GT).(bool) {
		t.Fatalf("top-bit uint64 should be greater than MaxInt64")
	}
	if !compare(int64(-5), int64(-5), SYM_EQ).(bool) {
		t.Fatalf("negative int64 equality failed")
	}
	if !deepEqual(3, float32(3)) {
		t.Fatalf("deepEqual(int(3), float32(3)) should be true")
	}
	if !deepEqual(int8(3), uint64(3)) {
		t.Fatalf("deepEqual(int8(3), uint64(3)) should be true")
	}
	if deepEqual(3.5, big.NewInt(3)) {
		t.Fatalf("deepEqual(3.5, bigi(3)) should be false")
	}
}

func TestNumericBitwiseAndShift(t *testing.T) {
	if got := ev_bitop('&', uint64(6), uint64(3)); !reflect.DeepEqual(got, any(uint64(2))) {
		t.Fatalf("uint64 & = %#v (%T)", got, got)
	}
	if got := ev_bitop('|', int64(6), int64(1)); !reflect.DeepEqual(got, any(int64(7))) {
		t.Fatalf("int64 | = %#v (%T)", got, got)
	}
	if got := ev_shift('l', uint64(1), int64(63)); !reflect.DeepEqual(got, any(uint64(1)<<63)) {
		t.Fatalf("uint64 << = %#v (%T)", got, got)
	}
	if got := ev_shift('r', int8(8), 1); !reflect.DeepEqual(got, any(int(4))) {
		t.Fatalf("int8 >> = %#v (%T), want int(4)", got, got)
	}
	if got := ev_shift('l', big.NewInt(1), int64(70)); got.(*big.Int).String() != "1180591620717411303424" {
		t.Fatalf("bigi << 70 = %v", got)
	}
}

func TestExpectArgsNumericWidthsAndBig(t *testing.T) {
	for _, v := range []any{int8(1), int16(1), int32(1), uint16(1), uint32(1), uint64(1), float32(1), float64(1)} {
		if ok, err := expect_args("numeric", []any{v}, 1, "1", "number"); !ok || err != nil {
			t.Fatalf("expect_args(number) rejected %T: %v", v, err)
		}
		if ok, err := expect_args("numeric", []any{v}, 1, "1", "numeric"); !ok || err != nil {
			t.Fatalf("expect_args(numeric) rejected %T: %v", v, err)
		}
	}
	for _, v := range []any{big.NewInt(1), big.NewFloat(1)} {
		if ok, err := expect_args("numeric", []any{v}, 1, "1", "numeric"); !ok || err != nil {
			t.Fatalf("expect_args(numeric) rejected %T: %v", v, err)
		}
	}
}

func TestNumericMathFunctions(t *testing.T) {
	if stdlib["sin"] == nil {
		buildStandardLib()
	}
	f32, err := stdlib["sin"]("", 0, nil, float32(1))
	if err != nil {
		t.Fatalf("sin(float32): %v", err)
	}
	if _, ok := f32.(float32); !ok {
		t.Fatalf("sin(float32) returned %T, want float32", f32)
	}
	f64, err := stdlib["sin"]("", 0, nil, int8(1))
	if err != nil {
		t.Fatalf("sin(int8): %v", err)
	}
	if _, ok := f64.(float64); !ok {
		t.Fatalf("sin(int8) returned %T, want float64", f64)
	}
	if _, err := stdlib["sin"]("", 0, nil, big.NewInt(1)); err != nil {
		t.Fatalf("sin(bigi): %v", err)
	}
	absVal, err := stdlib["abs"]("", 0, nil, int8(-5))
	if err != nil || !reflect.DeepEqual(absVal, any(int8(5))) {
		t.Fatalf("abs(int8(-5)) = %#v (%T), err=%v", absVal, absVal, err)
	}
	abs32, err := stdlib["abs"]("", 0, nil, float32(-1.5))
	if err != nil {
		t.Fatalf("abs(float32): %v", err)
	}
	if _, ok := abs32.(float32); !ok {
		t.Fatalf("abs(float32) returned %T, want float32", abs32)
	}
	if _, err := stdlib["pow"]("", 0, nil, uint64(2), int8(3)); err != nil {
		t.Fatalf("pow(uint64,int8): %v", err)
	}
}

func TestAsUintReturnsUint(t *testing.T) {
	if stdlib["as_uint"] == nil {
		buildStandardLib()
	}
	v, err := stdlib["as_uint"]("", 0, nil, 3)
	if err != nil {
		t.Fatalf("as_uint(3): %v", err)
	}
	if _, ok := v.(uint); !ok {
		t.Fatalf("as_uint(3) returned %T, want uint", v)
	}
}
