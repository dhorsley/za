//go:build !test

package main

import (
	"errors"
	"math"
	"math/big"
	"math/rand"
)

func mathNumberToFloat(v any) (float64, bool) {
	return numericToFloat64(v)
}

// installNumericMathOverrides replaces the earlier math registrations with
// versions that accept all numeric widths (including narrow integer widths,
// unsigned widths, float32, and big numbers) using one shared conversion path.
func installNumericMathOverrides() {
	unary := map[string]func(float64) float64{
		"asin":    math.Asin,
		"acos":    math.Acos,
		"atan":    math.Atan,
		"sinh":    math.Sinh,
		"asinh":   math.Asinh,
		"cosh":    math.Cosh,
		"acosh":   math.Acosh,
		"tanh":    math.Tanh,
		"atanh":   math.Atanh,
		"sin":     math.Sin,
		"cos":     math.Cos,
		"tan":     math.Tan,
		"ln":      math.Log,
		"log2":    math.Log2,
		"log10":   math.Log10,
		"deg2rad": func(v float64) float64 { return v * (math.Pi / 180) },
		"rad2deg": func(v float64) float64 { return v * (180 / math.Pi) },
	}
	preserveFloat32 := map[string]bool{
		"asin": true, "acos": true, "atan": true,
		"sinh": true, "asinh": true, "cosh": true, "acosh": true, "tanh": true, "atanh": true,
		"sin": true, "cos": true, "tan": true,
	}
	for name, fn := range unary {
		name, fn := name, fn
		keep32 := preserveFloat32[name]
		stdlib[name] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args(name, args, 1, "1", "numeric"); !ok {
				return nil, err
			}
			f, ok := mathNumberToFloat(args[0])
			if !ok {
				return nil, errors.New(name + "() requires a number")
			}
			r := fn(f)
			if keep32 {
				if _, is32 := args[0].(float32); is32 {
					return float32(r), nil
				}
			}
			return r, nil
		}
	}

	stdlib["atan2"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("atan2", args, 1, "2", "numeric", "numeric"); !ok {
			return nil, err
		}
		y, ok1 := mathNumberToFloat(args[0])
		x, ok2 := mathNumberToFloat(args[1])
		if !ok1 || !ok2 {
			return nil, errors.New("atan2() arguments must be numbers")
		}
		_, yIs32 := args[0].(float32)
		_, xIs32 := args[1].(float32)
		if yIs32 && xIs32 {
			return float32(math.Atan2(y, x)), nil
		}
		return math.Atan2(y, x), nil
	}

	stdlib["logn"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("logn", args, 1, "2", "numeric", "numeric"); !ok {
			return nil, err
		}
		n, ok1 := mathNumberToFloat(args[0])
		b, ok2 := mathNumberToFloat(args[1])
		if !ok1 || !ok2 {
			return 0, errors.New("Data type not supported.")
		}
		if b <= 0 {
			return 0, errors.New("Base must be positive in log()")
		}
		r := math.Log(n) / math.Log(b)
		if math.IsInf(r, 0) {
			r = 0
		}
		return r, nil
	}

	stdlib["pow"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("pow", args, 1, "2", "numeric", "numeric"); !ok {
			return nil, err
		}
		p1, ok1 := mathNumberToFloat(args[0])
		p2, ok2 := mathNumberToFloat(args[1])
		if !ok1 || !ok2 {
			return nil, errors.New("pow() arguments must be numbers")
		}
		return math.Pow(p1, p2), nil
	}

	stdlib["abs"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("abs", args, 1, "1", "numeric"); !ok {
			return nil, err
		}
		switch v := args[0].(type) {
		case *big.Int:
			return new(big.Int).Abs(v), nil
		case *big.Float:
			return new(big.Float).Abs(v), nil
		case int:
			y := v >> 63
			return (v ^ y) - y, nil
		case int8:
			if v < 0 {
				return -v, nil
			}
			return v, nil
		case int16:
			if v < 0 {
				return -v, nil
			}
			return v, nil
		case int32:
			if v < 0 {
				return -v, nil
			}
			return v, nil
		case int64:
			y := v >> 63
			return (v ^ y) - y, nil
		case uint, uint8, uint16, uint32, uint64:
			return v, nil
		case float32:
			return float32(math.Abs(float64(v))), nil
		case float64:
			return math.Abs(v), nil
		}
		return nil, errors.New("argument to abs() must be a number.")
	}

	roundFloor := map[string]func(float64) float64{
		"round": math.Round,
		"floor": math.Floor,
	}
	for name, fn := range roundFloor {
		name, fn := name, fn
		stdlib[name] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args(name, args, 1, "1", "numeric"); !ok {
				return nil, err
			}
			v, ok := mathNumberToFloat(args[0])
			if !ok {
				return math.NaN(), errors.New(name + "() requires a number")
			}
			return fn(v), nil
		}
	}

	stdlib["numcomma"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("numcomma", args, 2,
			"2", "number", "number",
			"1", "number"); !ok {
			return nil, err
		}
		precString := ".######"
		if len(args) == 2 {
			precString = "."
			p, invalid := GetAsInt(args[1])
			if invalid {
				return nil, errors.New("Invalid precision parameter in numcomma()")
			}
			for e := p; e > 0; e-- {
				precString += "#"
			}
		}
		r, invalid := GetAsFloat(args[0])
		if invalid {
			return math.NaN(), errors.New(sf("could not evaluate numcomma(%v)", args[0]))
		}
		return RenderFloat("#,###"+precString, r), nil
	}

	stdlib["randf"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("randf", args, 2, "1", "number", "0"); !ok {
			return nil, err
		}
		if len(args) == 1 {
			scale, _ := GetAsFloat(args[0])
			return rand.Float64() * scale, nil
		}
		return rand.Float64(), nil
	}
	stdlib["randf32"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("randf32", args, 2, "1", "number", "0"); !ok {
			return nil, err
		}
		if len(args) == 1 {
			scale, _ := GetAsFloat(args[0])
			return rand.Float32() * float32(scale), nil
		}
		return rand.Float32(), nil
	}
}
