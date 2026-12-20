package main

import (
	"fmt"
	"math"
	"math/big"
	"reflect"
)

// Numeric class used by the interpreter/VM arithmetic helpers. Narrow integer
// widths are promoted to int first (matching normalizeNarrowInt); uint and
// uint64 share an unsigned 64-bit class.
const (
	pnumInt = iota
	pnumInt64
	pnumUint64
	pnumFloat32
	pnumFloat64
)

func classifyPrimitiveNumber(v any) (kind int, i int64, u uint64, f float64, ok bool) {
	v = normalizeNarrowInt(v)
	switch x := v.(type) {
	case int:
		return pnumInt, int64(x), 0, 0, true
	case int64:
		return pnumInt64, x, 0, 0, true
	case uint:
		return pnumUint64, 0, uint64(x), 0, true
	case uint64:
		return pnumUint64, 0, x, 0, true
	case float32:
		return pnumFloat32, 0, 0, float64(x), true
	case float64:
		return pnumFloat64, 0, 0, x, true
	}
	return 0, 0, 0, 0, false
}

func isFloatOperand(v any) bool {
	switch v.(type) {
	case float32, float64, *big.Float:
		return true
	}
	return false
}

func isPrimitiveNumber(v any) bool {
	switch v.(type) {
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return true
	}
	return false
}

func primitiveToFloat64(kind int, i int64, u uint64, f float64) float64 {
	switch kind {
	case pnumInt, pnumInt64:
		return float64(i)
	case pnumUint64:
		return float64(u)
	default:
		return f
	}
}

func primitiveToUint64(kind int, i int64, u uint64) uint64 {
	if kind == pnumUint64 {
		return u
	}
	if i < 0 {
		panic(fmt.Errorf("type error: cannot mix negative signed and unsigned integers"))
	}
	return uint64(i)
}

func applyFloat64Arithmetic(op byte, a, b float64) any {
	switch op {
	case '+':
		return a + b
	case '-':
		return a - b
	case '*':
		return a * b
	case '/':
		if b == 0 {
			panic(fmt.Errorf("eval error: divide by zero"))
		}
		return a / b
	case '%':
		if b == 0 {
			panic(fmt.Errorf("divide by zero"))
		}
		return math.Mod(a, b)
	case 'p':
		return math.Pow(a, b)
	}
	panic(fmt.Errorf("unknown arithmetic operation %q", op))
}

func applyFloat32Arithmetic(op byte, a, b float64) any {
	fa, fb := float32(a), float32(b)
	switch op {
	case '+':
		return fa + fb
	case '-':
		return fa - fb
	case '*':
		return fa * fb
	case '/':
		if fb == 0 {
			panic(fmt.Errorf("eval error: divide by zero"))
		}
		return fa / fb
	case '%':
		if fb == 0 {
			panic(fmt.Errorf("divide by zero"))
		}
		return float32(math.Mod(float64(fa), float64(fb)))
	case 'p':
		return float32(math.Pow(float64(fa), float64(fb)))
	}
	panic(fmt.Errorf("unknown arithmetic operation %q", op))
}

func mulOverflowI64(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, false
	}
	if (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) {
		return 0, true
	}
	r := a * b
	if r/a != b {
		return 0, true
	}
	return r, false
}

func powInt64Checked(base, exp int64) (int64, bool) {
	if exp < 0 {
		return 0, false
	}
	result := int64(1)
	for exp > 0 {
		if exp&1 == 1 {
			var ov bool
			result, ov = mulOverflowI64(result, base)
			if ov {
				return 0, true
			}
		}
		exp >>= 1
		if exp > 0 {
			var ov bool
			base, ov = mulOverflowI64(base, base)
			if ov {
				return 0, true
			}
		}
	}
	return result, false
}

func powUint64Checked(base, exp uint64) (uint64, bool) {
	result := uint64(1)
	for exp > 0 {
		if exp&1 == 1 {
			if base != 0 && result > ^uint64(0)/base {
				return 0, true
			}
			result *= base
		}
		exp >>= 1
		if exp > 0 {
			if base != 0 && base > ^uint64(0)/base {
				return 0, true
			}
			base *= base
		}
	}
	return result, false
}

// primitiveArithmetic implements arithmetic for the primitive numeric types
// with consistent promotion rules:
//   - float64 wins over everything primitive
//   - float32 is preserved when the other operand is not float64
//   - any unsigned operand promotes integer arithmetic to uint64
//   - int64 is preserved when either operand is int64
//   - narrow types follow normalizeNarrowInt (promoted to int)
func primitiveArithmetic(op byte, a, b any) (any, bool) {
	ka, ia, ua, fa, oka := classifyPrimitiveNumber(a)
	kb, ib, ub, fb, okb := classifyPrimitiveNumber(b)
	if !oka || !okb {
		return nil, false
	}

	if ka == pnumFloat64 || kb == pnumFloat64 || ka == pnumFloat32 || kb == pnumFloat32 {
		fa64 := primitiveToFloat64(ka, ia, ua, fa)
		fb64 := primitiveToFloat64(kb, ib, ub, fb)
		if ka == pnumFloat64 || kb == pnumFloat64 {
			return applyFloat64Arithmetic(op, fa64, fb64), true
		}
		return applyFloat32Arithmetic(op, fa64, fb64), true
	}

	if ka == pnumUint64 || kb == pnumUint64 {
		ua64 := primitiveToUint64(ka, ia, ua)
		ub64 := primitiveToUint64(kb, ib, ub)
		switch op {
		case '+':
			return ua64 + ub64, true
		case '-':
			return ua64 - ub64, true
		case '*':
			return ua64 * ub64, true
		case '/':
			if ub64 == 0 {
				panic(fmt.Errorf("eval error: divide by zero"))
			}
			return ua64 / ub64, true
		case '%':
			if ub64 == 0 {
				panic(fmt.Errorf("divide by zero"))
			}
			return ua64 % ub64, true
		case 'p':
			if r, overflow := powUint64Checked(ua64, ub64); !overflow {
				return r, true
			}
			return math.Pow(float64(ua64), float64(ub64)), true
		}
		panic(fmt.Errorf("unknown arithmetic operation %q", op))
	}

	// Both operands are signed integers.
	want64 := ka == pnumInt64 || kb == pnumInt64
	sa := ia
	sb := ib
	switch op {
	case '+':
		if want64 {
			return sa + sb, true
		}
		return int(sa) + int(sb), true
	case '-':
		if want64 {
			return sa - sb, true
		}
		return int(sa) - int(sb), true
	case '*':
		if want64 {
			return sa * sb, true
		}
		return int(sa) * int(sb), true
	case '/':
		if sb == 0 {
			panic(fmt.Errorf("eval error: divide by zero"))
		}
		if want64 {
			return sa / sb, true
		}
		return int(sa) / int(sb), true
	case '%':
		if sb == 0 {
			panic(fmt.Errorf("divide by zero"))
		}
		if want64 {
			return sa % sb, true
		}
		return int(sa) % int(sb), true
	case 'p':
		if sa == 0 && sb < 0 {
			// Preserve math.Pow behavior for negative exponents.
			return math.Pow(float64(sa), float64(sb)), true
		}
		if sb < 0 {
			return math.Pow(float64(sa), float64(sb)), true
		}
		if !want64 {
			if r, overflow := intPow(int(sa), int(sb)); !overflow {
				return r, true
			}
			return math.Pow(float64(sa), float64(sb)), true
		}
		if r, overflow := powInt64Checked(sa, sb); !overflow {
			return r, true
		}
		return math.Pow(float64(sa), float64(sb)), true
	}
	panic(fmt.Errorf("unknown arithmetic operation %q", op))
}

func compareCmp(cmp int, operation int64) bool {
	switch operation {
	case SYM_LT:
		return cmp < 0
	case SYM_LE:
		return cmp <= 0
	case SYM_GT:
		return cmp > 0
	case SYM_GE:
		return cmp >= 0
	case SYM_EQ:
		return cmp == 0
	case SYM_NE:
		return cmp != 0
	}
	panic(fmt.Errorf("syntax error: unsupported operation %d", operation))
}

func compareFloatsOp(a, b float64, operation int64) bool {
	switch operation {
	case SYM_LT:
		return a < b
	case SYM_LE:
		return a <= b
	case SYM_GT:
		return a > b
	case SYM_GE:
		return a >= b
	case SYM_EQ:
		return a == b
	case SYM_NE:
		return a != b
	}
	panic(fmt.Errorf("syntax error: unsupported operation %d", operation))
}

func primitiveNumericCompare(a, b any, operation int64) (bool, bool) {
	ka, ia, ua, fa, oka := classifyPrimitiveNumber(a)
	kb, ib, ub, fb, okb := classifyPrimitiveNumber(b)
	if !oka || !okb {
		return false, false
	}

	if ka == pnumFloat64 || kb == pnumFloat64 || ka == pnumFloat32 || kb == pnumFloat32 {
		fa64 := primitiveToFloat64(ka, ia, ua, fa)
		fb64 := primitiveToFloat64(kb, ib, ub, fb)
		return compareFloatsOp(fa64, fb64, operation), true
	}

	if ka == pnumUint64 || kb == pnumUint64 {
		aNeg := ka != pnumUint64 && ia < 0
		bNeg := kb != pnumUint64 && ib < 0
		if aNeg || bNeg {
			cmp := 0
			if aNeg {
				cmp = -1
			} else {
				cmp = 1
			}
			return compareCmp(cmp, operation), true
		}
		ua64 := primitiveToUint64(ka, ia, ua)
		ub64 := primitiveToUint64(kb, ib, ub)
		cmp := 0
		if ua64 < ub64 {
			cmp = -1
		} else if ua64 > ub64 {
			cmp = 1
		}
		return compareCmp(cmp, operation), true
	}

	cmp := 0
	if ia < ib {
		cmp = -1
	} else if ia > ib {
		cmp = 1
	}
	return compareCmp(cmp, operation), true
}

func primitiveNumericEqual(a, b any) bool {
	if r, ok := primitiveNumericCompare(a, b, SYM_EQ); ok {
		return r
	}
	return false
}

func numericToFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case *big.Int:
		f, _ := new(big.Float).SetInt(x).Float64()
		return f, true
	case *big.Float:
		f, _ := x.Float64()
		return f, true
	}
	if !isPrimitiveNumber(v) {
		return 0, false
	}
	f, invalid := GetAsFloat(v)
	return f, !invalid
}

func float64ValueOfBigFloat(bf *big.Float) float64 {
	if bf == nil {
		return math.NaN()
	}
	f, _ := bf.Float64()
	return f
}

func integerToInt64(v any) (int64, bool) {
	switch x := v.(type) {
	case int:
		return int64(x), true
	case int8:
		return int64(x), true
	case int16:
		return int64(x), true
	case int32:
		return int64(x), true
	case int64:
		return x, true
	case uint:
		return int64(x), true
	case uint8:
		return int64(x), true
	case uint16:
		return int64(x), true
	case uint32:
		return int64(x), true
	case uint64:
		return int64(x), true
	}
	return 0, false
}

// coerceTypedNumeric performs the implicit numeric conversion needed for
// assignments to typed scalar variables (especially compound assignments on
// narrow width variables). Non-numeric source values and float->integer
// truncation are rejected so typed variable semantics stay predictable.

func numericValueToReflectType(value any, target reflect.Type) (any, bool) {
	switch target.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if n, ok := integerToInt64(value); ok {
			v := reflect.New(target).Elem()
			v.SetInt(n)
			return v.Interface(), true
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if n, ok := integerToInt64(value); ok {
			v := reflect.New(target).Elem()
			v.SetUint(uint64(n))
			return v.Interface(), true
		}
	case reflect.Float32, reflect.Float64:
		if f, ok := numericToFloat64(value); ok {
			v := reflect.New(target).Elem()
			v.SetFloat(f)
			return v.Interface(), true
		}
	}
	return nil, false
}

func coerceTypedNumeric(value any, target uint8) (any, bool) {
	switch target {
	case kint:
		if v, ok := integerToInt64(value); ok {
			return int(v), true
		}
	case kint8:
		if v, ok := integerToInt64(value); ok {
			return int8(v), true
		}
	case kint16:
		if v, ok := integerToInt64(value); ok {
			return int16(v), true
		}
	case kint32:
		if v, ok := integerToInt64(value); ok {
			return int32(v), true
		}
	case kint64:
		if v, ok := integerToInt64(value); ok {
			return int64(v), true
		}
	case kuint:
		if v, ok := integerToInt64(value); ok {
			return uint(v), true
		}
	case kbyte:
		if v, ok := integerToInt64(value); ok {
			return uint8(v), true
		}
	case kuint16:
		if v, ok := integerToInt64(value); ok {
			return uint16(v), true
		}
	case kuint32:
		if v, ok := integerToInt64(value); ok {
			return uint32(v), true
		}
	case kuint64:
		if v, ok := integerToInt64(value); ok {
			return uint64(v), true
		}
	case kfloat:
		if v, ok := numericToFloat64(value); ok {
			return v, true
		}
	case kfloat32:
		if v, ok := numericToFloat64(value); ok {
			return float32(v), true
		}
	}
	return nil, false
}

func adjustNumeric(val any, delta int) (any, bool) {
	switch v := val.(type) {
	case int:
		return v + delta, true
	case int8:
		return v + int8(delta), true
	case int16:
		return v + int16(delta), true
	case int32:
		return v + int32(delta), true
	case int64:
		return v + int64(delta), true
	case uint:
		return v + uint(delta), true
	case uint8:
		return v + uint8(delta), true
	case uint16:
		return v + uint16(delta), true
	case uint32:
		return v + uint32(delta), true
	case uint64:
		return v + uint64(delta), true
	case float32:
		return v + float32(delta), true
	case float64:
		return v + float64(delta), true
	case *big.Int:
		return new(big.Int).Add(v, big.NewInt(int64(delta))), true
	case *big.Float:
		return new(big.Float).Add(v, big.NewFloat(float64(delta))), true
	}
	return nil, false
}

func ev_bitop(op byte, a, b any) any {
	_, aBigI := a.(*big.Int)
	_, bBigI := b.(*big.Int)
	_, aBigF := a.(*big.Float)
	_, bBigF := b.(*big.Float)
	if (aBigI || bBigI) && !(aBigF || bBigF) {
		ba := GetAsBigInt(a)
		bb := GetAsBigInt(b)
		switch op {
		case '&':
			return new(big.Int).And(ba, bb)
		case '|':
			return new(big.Int).Or(ba, bb)
		case '^':
			return new(big.Int).Xor(ba, bb)
		}
	}
	ka, ia, ua, _, oka := classifyPrimitiveNumber(a)
	kb, ib, ub, _, okb := classifyPrimitiveNumber(b)
	if oka && okb && ka <= pnumUint64 && kb <= pnumUint64 {
		if ka == pnumUint64 || kb == pnumUint64 {
			ua64 := ua
			if ka != pnumUint64 {
				ua64 = uint64(ia)
			}
			ub64 := ub
			if kb != pnumUint64 {
				ub64 = uint64(ib)
			}
			switch op {
			case '&':
				return ua64 & ub64
			case '|':
				return ua64 | ub64
			case '^':
				return ua64 ^ ub64
			}
		}
		if ka == pnumInt64 || kb == pnumInt64 {
			ia64 := ia
			ib64 := ib
			switch op {
			case '&':
				return ia64 & ib64
			case '|':
				return ia64 | ib64
			case '^':
				return ia64 ^ ib64
			}
		}
		switch op {
		case '&':
			return int(ia) & int(ib)
		case '|':
			return int(ia) | int(ib)
		case '^':
			return int(ia) ^ int(ib)
		}
	}
	// Preserve legacy behavior for float/big.Float operands by truncating to int.
	x := as_integer(a)
	y := as_integer(b)
	switch op {
	case '&':
		return x & y
	case '|':
		return x | y
	case '^':
		return x ^ y
	}
	panic(fmt.Errorf("unknown bitwise operation %q", op))
}

func bigFloatModulo(a, b *big.Float) *big.Float {
	if b.Sign() == 0 {
		panic(fmt.Errorf("divide by zero"))
	}
	quot := new(big.Float).Quo(a, b)
	qi, _ := quot.Int(nil)
	prod := new(big.Float).Mul(new(big.Float).SetInt(qi), b)
	return new(big.Float).Sub(a, prod)
}

func bigFloatPow(base *big.Float, exp *big.Int) *big.Float {
	if exp.Sign() == 0 {
		return new(big.Float).SetInt64(1)
	}
	if base.Sign() == 0 && exp.Sign() < 0 {
		panic(fmt.Errorf("eval error: divide by zero"))
	}
	e := new(big.Int).Abs(exp)
	result := new(big.Float).SetInt64(1)
	b := new(big.Float).Copy(base)
	for e.Sign() > 0 {
		if e.Bit(0) == 1 {
			result = new(big.Float).Mul(result, b)
		}
		e.Rsh(e, 1)
		if e.Sign() > 0 {
			b = new(big.Float).Mul(b, b)
		}
	}
	if exp.Sign() < 0 {
		result = new(big.Float).Quo(new(big.Float).SetInt64(1), result)
	}
	return result
}

func bigFloatExponent(v any) (*big.Int, bool) {
	v = normalizeNarrowInt(v)
	switch x := v.(type) {
	case int, int64, uint, uint64:
		return GetAsBigInt(x), true
	case *big.Int:
		return new(big.Int).Set(x), true
	case *big.Float:
		i, acc := x.Int(nil)
		if acc == big.Exact {
			return i, true
		}
		return nil, false
	case float32:
		f := float64(x)
		if math.IsNaN(f) || math.IsInf(f, 0) || math.Trunc(f) != f {
			return nil, false
		}
		i, _ := new(big.Float).SetFloat64(f).Int(nil)
		return i, true
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) || math.Trunc(x) != x {
			return nil, false
		}
		i, _ := new(big.Float).SetFloat64(x).Int(nil)
		return i, true
	}
	return nil, false
}

func ev_shift(op byte, left, right any) any {
	left = normalizeNarrowInt(left)
	right = normalizeNarrowInt(right)
	switch v := right.(type) {
	case int:
		if v < 0 {
			panic(fmt.Errorf("negative shift count"))
		}
	case int64:
		if v < 0 {
			panic(fmt.Errorf("negative shift count"))
		}
	}
	if b, ok := left.(*big.Int); ok {
		cnt, invalid := GetAsUint64(right)
		if invalid {
			panic(fmt.Errorf("shift operations only work with integers"))
		}
		var r big.Int
		if op == 'l' {
			return r.Lsh(b, uint(cnt))
		}
		return r.Rsh(b, uint(cnt))
	}
	switch right.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
	default:
		panic(fmt.Errorf("shift operations only work with integers"))
	}
	cnt, invalid := GetAsUint64(right)
	if invalid {
		panic(fmt.Errorf("shift operations only work with integers"))
	}
	switch v := left.(type) {
	case int:
		if op == 'l' {
			return v << cnt
		}
		return v >> cnt
	case int64:
		if op == 'l' {
			return v << cnt
		}
		return v >> cnt
	case uint:
		if op == 'l' {
			return v << cnt
		}
		return v >> cnt
	case uint64:
		if op == 'l' {
			return v << cnt
		}
		return v >> cnt
	}
	panic(fmt.Errorf("shift operations only work with integers"))
}
