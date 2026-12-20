//go:build !test

package main

import (
    "errors"
    "fmt"
    "math"
    "math/big"
    "math/rand"
    "reflect"
    "strconv"
    "time"
)

func buildMathLib() {

    features["math"] = Feature{version: 1, category: "math"}
    categories["math"] = []string{
        "seed", "rand", "randf", "pow", "abs",
        "sin", "cos", "tan", "asin", "acos", "atan", "atan2",
        "sinh", "cosh", "tanh", "asinh", "acosh", "atanh",
        "floor", "ln", "logn", "log2", "log10", "round", "rad2deg", "deg2rad",
        "e", "pi", "phi", "ln2", "ln10", "ibase",
        "ubin8", "uhex32", "numcomma", "prec",
    }

    slhelp["e"] = LibHelp{in: "", out: "float", action: "Returns the value of e."}
    stdlib["e"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        return 2.71828182845904523536028747135266249775724709369995957496696763, nil
    }
    slhelp["pi"] = LibHelp{in: "", out: "float", action: "Returns the value of pi."}
    stdlib["pi"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        return 3.14159265358979323846264338327950288419716939937510582097494459, nil
    }
    slhelp["phi"] = LibHelp{in: "", out: "float", action: "Returns the value of phi."}
    stdlib["phi"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        return 1.61803398874989484820458683436563811772030917980576286213544862, nil
    }
    slhelp["ln2"] = LibHelp{in: "", out: "float", action: "Returns the value of ln2."}
    stdlib["ln2"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        return 0.693147180559945309417232121458176568075500134360255254120680009, nil
    }
    slhelp["ln10"] = LibHelp{in: "", out: "float", action: "Returns the value of ln10."}
    stdlib["ln10"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        return 2.30258509299404568401799145468436420760110148862877297603332790, nil
    }

    slhelp["numcomma"] = LibHelp{in: "number[,precision]", out: "string", action: "Returns formatted number. This does not work with big ints or floats."}
    stdlib["numcomma"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("numcomma", args, 6,
            "2", "float64", "number",
            "2", "int64", "number",
            "2", "int", "number",
            "1", "float64",
            "1", "int64",
            "1", "int"); !ok {
            return nil, err
        }

        var precString string
        switch len(args) {
        case 1:
            precString = ".######"
        case 2:
            precString = "."
            if gai, er := GetAsInt(args[1]); !er {
                for e := gai; e > 0; e-- {
                    precString = precString + "#"
                }
            } else {
                return nil, errors.New("Invalid precision parameter in numcomma()")
            }
        }

        switch args[0].(type) {
        case float64:
            return RenderFloat("#,###"+precString, args[0].(float64)), nil
        case float32:
            return RenderFloat("#,###"+precString, float64(args[0].(float32))), nil
        case int:
        case int64:
        default:
            return math.NaN, errors.New(sf("type '%T' is not supported by numcomma", args[0]))
        }
        r, invalid := GetAsFloat(args[0])
        if invalid {
            return math.NaN, errors.New(sf("could not evaluate numcomma(%v)", args[0]))
        }
        return RenderFloat("#,###"+precString, r), nil
    }

    slhelp["ln"] = LibHelp{in: "number", out: "float", action: "Calculate natural logarithm of [#i1]number[#i0]."}
    stdlib["ln"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("ln", args, 1, "1", "number"); !ok {
            return nil, err
        }

        var n float64
        switch args[0].(type) {
        case float64, int, int64, float32:
            n, _ = GetAsFloat(args[0])
            n = math.Log(n)
        }
        return n, nil
    }

    slhelp["log10"] = LibHelp{in: "number", out: "float", action: "Calculate logarithm (base 10) of [#i1]number[#i0]."}
    stdlib["log10"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("log10", args, 3, "1", "number"); !ok {
            return nil, err
        }
        var n float64
        switch args[0].(type) {
        case float64, int, int64, float32:
            n, _ = GetAsFloat(args[0])
            n = math.Log10(n)
        }
        return n, nil
    }

    slhelp["log2"] = LibHelp{in: "number", out: "float", action: "Calculate logarithm (base 2) of [#i1]number[#i0]."}
    stdlib["log2"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("log2", args, 3, "1", "number"); !ok {
            return nil, err
        }
        var n float64
        switch args[0].(type) {
        case float64, int, int64, float32:
            n, _ = GetAsFloat(args[0])
            n = math.Log2(n)
        }
        return n, nil
    }

    slhelp["logn"] = LibHelp{in: "number,base", out: "float", action: "Calculate logarithm (base [#i1]base[#i0]) of [#i1]number[#i0]. FP results may be fuzzy. logn(0,x) is reported as 0f."}
    stdlib["logn"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("logn", args, 3,
            "2", "float64", "number",
            "2", "int64", "number",
            "2", "int", "number"); !ok {
            return nil, err
        }

        var n, b float64
        switch args[0].(type) {
        case float64, int, int64, float32:
            n, _ = GetAsFloat(args[0])
        }
        switch args[1].(type) {
        case float64, int, int64, float32:
            b, _ = GetAsFloat(args[1])
            if b <= 0 {
                return 0, errors.New("Base must be positive in log()")
            }
        default:
            return 0, errors.New("Data type not supported.")
        }
        n = math.Log(n) / math.Log(b)
        if math.IsInf(n, 0) {
            n = 0
        }
        return n, nil
    }

    slhelp["deg2rad"] = LibHelp{in: "number", out: "float", action: "Convert degrees to radians."}
    stdlib["deg2rad"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("deg2rad", args, 1, "1", "number"); !ok {
            return nil, err
        }
        var radians float64
        switch args[0].(type) {
        case float64, int, int64, float32:
            deg, _ := GetAsFloat(args[0])
            radians = deg * (math.Pi / 180)
        default:
            return 0, errors.New("Data type not supported.")
        }
        return radians, nil
    }

    slhelp["rad2deg"] = LibHelp{in: "number", out: "float", action: "Convert radians to degrees."}
    stdlib["rad2deg"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("rad2deg", args, 1, "1", "number"); !ok {
            return nil, err
        }
        var degrees float64
        switch args[0].(type) {
        case float64, int, int64, float32:
            rad, _ := GetAsFloat(args[0])
            degrees = rad * (180 / math.Pi)
        default:
            return 0, errors.New("Data type not supported.")
        }
        return degrees, nil
    }

    slhelp["asin"] = LibHelp{in: "number", out: "float", action: "Calculate arc sine of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["asin"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("asin", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Asin(float64(v))), err
        case float64:
            return math.Asin(v), err
        case float32:
            return float32(math.Asin(float64(v))), err
        }
        return nil, err
    }

    slhelp["acos"] = LibHelp{in: "number", out: "float", action: "Calculate arc cosine of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["acos"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("acos", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Acos(float64(v))), err
        case float64:
            return math.Acos(v), err
        case float32:
            return float32(math.Acos(float64(v))), err
        }
        return nil, err
    }

    slhelp["atan"] = LibHelp{in: "number", out: "float", action: "Calculate arc tangent of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["atan"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("atan", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Atan(float64(v))), err
        case float64:
            return math.Atan(v), err
        case float32:
            return float32(math.Atan(float64(v))), err
        }
        return nil, err
    }

    slhelp["atan2"] = LibHelp{in: "number,number", out: "float", action: "Calculate arc tangent of [#i1]y[#i0]/[#i1]x[#i0], using the signs of both to determine the quadrant of the return value, in radians. float32 inputs return float32."}
    stdlib["atan2"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("atan2", args, 9,
            "2", "int", "int",
            "2", "int", "float64",
            "2", "int", "float32",
            "2", "float64", "float64",
            "2", "float64", "float32",
            "2", "float32", "float32",
            "2", "float32", "float64",
            "2", "float64", "int",
            "2", "float32", "int"); !ok {
            return nil, err
        }

        y, _ := GetAsFloat(args[0])
        x, _ := GetAsFloat(args[1])
        _, yIsFloat32 := args[0].(float32)
        _, xIsFloat32 := args[1].(float32)
        if yIsFloat32 && xIsFloat32 {
            return float32(math.Atan2(y, x)), err
        }
        return math.Atan2(y, x), err
    }

    slhelp["sinh"] = LibHelp{in: "number", out: "float", action: "Calculate hyberbolic sine of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["sinh"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("sinh", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Sinh(float64(v))), err
        case float64:
            return math.Sinh(v), err
        case float32:
            return float32(math.Sinh(float64(v))), err
        }
        return nil, err
    }

    slhelp["asinh"] = LibHelp{in: "number", out: "float", action: "Calculate hyberbolic arc sine of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["asinh"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("asinh", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Asinh(float64(v))), err
        case float64:
            return math.Asinh(v), err
        case float32:
            return float32(math.Asinh(float64(v))), err
        }
        return nil, err
    }

    slhelp["cosh"] = LibHelp{in: "number", out: "float", action: "Calculate hyberbolic cosine of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["cosh"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("cosh", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Cosh(float64(v))), err
        case float64:
            return math.Cosh(v), err
        case float32:
            return float32(math.Cosh(float64(v))), err
        }
        return nil, err
    }

    slhelp["acosh"] = LibHelp{in: "number", out: "float", action: "Calculate hyberbolic arc cosine of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["acosh"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("acosh", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Acosh(float64(v))), err
        case float64:
            return math.Acosh(v), err
        case float32:
            return float32(math.Acosh(float64(v))), err
        }
        return nil, err
    }

    slhelp["tanh"] = LibHelp{in: "number", out: "float", action: "Calculate hyberbolic tangent of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["tanh"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("tanh", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Tanh(float64(v))), err
        case float64:
            return math.Tanh(v), err
        case float32:
            return float32(math.Tanh(float64(v))), err
        }
        return nil, err
    }

    slhelp["atanh"] = LibHelp{in: "number", out: "float", action: "Calculate hyberbolic arc tangent of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["atanh"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("atanh", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Atanh(float64(v))), err
        case float64:
            return math.Atanh(v), err
        case float32:
            return float32(math.Atanh(float64(v))), err
        }
        return nil, err
    }

    slhelp["sin"] = LibHelp{in: "number", out: "float", action: "Calculate sine of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["sin"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("sin", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Sin(float64(v))), err
        case float64:
            return math.Sin(v), err
        case float32:
            return float32(math.Sin(float64(v))), err
        }
        return nil, err
    }

    slhelp["cos"] = LibHelp{in: "number", out: "float", action: "Calculate cosine of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["cos"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("cos", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Cos(float64(v))), err
        case float64:
            return math.Cos(v), err
        case float32:
            return float32(math.Cos(float64(v))), err
        }
        return nil, err
    }

    slhelp["tan"] = LibHelp{in: "number", out: "float", action: "Calculate tangent of [#i1]number[#i0]. float32 inputs return float32."}
    stdlib["tan"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("tan", args, 3, "1", "int", "1", "float64", "1", "float32"); !ok {
            return nil, err
        }
        switch v := args[0].(type) {
        case int:
            return float64(math.Tan(float64(v))), err
        case float64:
            return math.Tan(v), err
        case float32:
            return float32(math.Tan(float64(v))), err
        }
        return nil, err
    }

    slhelp["pow"] = LibHelp{in: "number,n", out: "float", action: "Calculate [#i1]number[#i0] raised to the power [#i1]n[#i0]."}
    stdlib["pow"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("pow", args, 4,
            "2", "int", "int",
            "2", "int", "float64",
            "2", "float64", "int",
            "2", "float64", "float64"); !ok {
            return nil, err
        }

        var p1, p2 float64
        switch args[0].(type) {
        case int:
            p1 = float64(args[0].(int))
        case float64:
            p1 = args[0].(float64)
        case float32:
            p1 = float64(args[0].(float32))
        }
        switch args[1].(type) {
        case int:
            p2 = float64(args[1].(int))
        case float64:
            p2 = args[1].(float64)
        case float32:
            p2 = float64(args[1].(float32))
        }
        return math.Pow(p1, p2), err
    }

    slhelp["prec"] = LibHelp{in: "bigfloat,prec", out: "bigfloat", action: "Returns a big float with a set precision ([#i1]prec[#i0] bits)."}
    stdlib["prec"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("prec", args, 1,
            "2", "bignumber", "number"); !ok {
            return nil, err
        }
        prec, invalid := GetAsUint(args[1])
        if invalid {
            return nil, errors.New("argument 2 to prec() must be a positive integer.")
        }
        switch args[0].(type) {
        case *big.Float:
            n := big.NewFloat(0)
            n.SetMode(big.ToZero)
            n.SetPrec(prec)
            n.Set(args[0].(*big.Float))
            return n, nil
        default:
            return nil, errors.New("argument 1 to prec() must be a big float.")
        }
    }

    slhelp["abs"] = LibHelp{in: "number", out: "positive_number", action: "Calculate absolute value of [#i1]number[#i0]."}
    stdlib["abs"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("abs", args, 2,
            "1", "bignumber",
            "1", "number"); !ok {
            return nil, err
        }
        switch args[0].(type) {
        case *big.Int:
            n := big.NewInt(0)
            n.Abs(args[0].(*big.Int))
            return n, nil
        case *big.Float:
            n := big.NewFloat(0)
            n.Abs(args[0].(*big.Float))
            return n, nil
        case int:
            n := args[0].(int)
            y := n >> 63
            return (n ^ y) - y, nil
        case int64:
            n := args[0].(int64)
            y := n >> 63
            return (n ^ y) - y, nil
        case float64:
            return math.Abs(args[0].(float64)), nil
        case float32:
            return math.Abs(float64(args[0].(float32))), nil
        default:
            return -1, errors.New("argument to abs() must be a number.")
        }
    }

    slhelp["round"] = LibHelp{in: "float", out: "float", action: "Round float to nearest integer."}
    stdlib["round"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("round", args, 2, "1", "float64", "1", "int"); !ok {
            return nil, err
        }
        switch args[0].(type) {
        case float64:
            switch len(args) {
            case 1:
                return math.Round(args[0].(float64)), nil
            }
        case float32:
            switch len(args) {
            case 1:
                return math.Round(float64(args[0].(float32))), nil
            }
        case int:
            switch len(args) {
            case 1:
                return math.Round(float64(args[0].(int))), nil
            }
        }
        return math.NaN(), err
    }

    slhelp["floor"] = LibHelp{in: "float", out: "float", action: "Round float down to nearest integer."}
    stdlib["floor"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("floor", args, 2, "1", "float64", "1", "int"); !ok {
            return nil, err
        }
        switch args[0].(type) {
        case float64:
            switch len(args) {
            case 1:
                return math.Floor(args[0].(float64)), nil
            }
        case float32:
            switch len(args) {
            case 1:
                return math.Floor(float64(args[0].(float32))), nil
            }
        case int:
            switch len(args) {
            case 1:
                return math.Floor(float64(args[0].(int))), nil
            }
        }
        return math.NaN(), err
    }

    slhelp["ubin8"] = LibHelp{in: "unsigned_binary_string", out: "int", action: "unsigned binary to decimal. (8-bit)"}
    stdlib["ubin8"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("ubin8", args, 1, "1", "string"); !ok {
            return nil, err
        }
        if i, err := strconv.ParseUint(args[0].(string), 2, 8); err == nil {
            return int(i), nil
        } else {
            return int(0), errors.New(sf("could not convert %s", args[0].(string)))
        }
    }

    slhelp["uhex32"] = LibHelp{in: "unsigned_hex_string", out: "int", action: "unsigned hexadecimal to decimal. (16-bit)"}
    stdlib["uhex32"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("uhex32", args, 1, "1", "string"); !ok {
            return nil, err
        }
        if i, err := strconv.ParseUint(args[0].(string), 16, 16); err == nil {
            return int(i), nil
        } else {
            return int(0), errors.New(sf("could not convert %s", args[0].(string)))
        }
    }

    slhelp["ibase"] = LibHelp{in: "n,int", out: "string", action: "Returns a string holding a conversion of [#i1]int[#i0] to base [#i1]n[#i0]"}
    stdlib["ibase"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("ibase", args, 1, "2", "number", "number"); !ok {
            return nil, err
        }
        var i int64
        var n int
        var e bool
        if n, e = GetAsInt(args[0]); e == true {
            return "", errors.New("invalid base specified in ibase()")
        }
        if i, e = GetAsInt64(args[1]); e == true {
            return "", errors.New("invalid number specified in ibase()")
        }
        if n > 36 {
            return "", errors.New("specified base is beyond our limit of 36 in ibase()")
        }
        return strconv.FormatInt(i, n), nil
    }

    slhelp["rand"] = LibHelp{in: "positive_max_int", out: "int", action: "Generate a random integer between 1 and [#i1]positive_max_int[#i0] inclusive."}
    stdlib["rand"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("rand", args, 1, "1", "int"); !ok {
            return nil, err
        }
        if args[0].(int) <= 0 {
            pf("Error: Argument to rand() must be a positive integer.\n")
            finish(false, ERR_SYNTAX)
            return nil, err
        }
        return 1 + rand.Intn(args[0].(int)), err
    }

    slhelp["randf"] = LibHelp{in: "?number", out: "float", action: "Generate a random float. With no argument, returns a float between 0 and 1. With a number argument, returns a float between 0 and that value."}
    stdlib["randf"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("randf", args, 2,
            "1", "number",
            "0"); !ok {
            return nil, err
        }
        if len(args) == 1 {
            var scale float64
            switch v := args[0].(type) {
            case int:
                scale = float64(v)
            case int64:
                scale = float64(v)
            case uint:
                scale = float64(v)
            case uint64:
                scale = float64(v)
            case float64:
                scale = v
            }
            return rand.Float64() * scale, nil
        }
        return rand.Float64(), nil
    }

    slhelp["randf32"] = LibHelp{in: "?number", out: "float32", action: "Generate a random float32. With no argument, returns a float32 between 0 and 1. With a number argument, returns a float32 between 0 and that value."}
    stdlib["randf32"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("randf32", args, 2,
            "1", "number",
            "0"); !ok {
            return nil, err
        }
        if len(args) == 1 {
            var scale float32
            switch v := args[0].(type) {
            case int:
                scale = float32(v)
            case int64:
                scale = float32(v)
            case uint:
                scale = float32(v)
            case uint64:
                scale = float32(v)
            case float32:
                scale = v
            case float64:
                scale = float32(v)
            }
            return rand.Float32() * scale, nil
        }
        return rand.Float32(), nil
    }

    slhelp["seed"] = LibHelp{in: "number", out: "", action: "Set the random seed. [#i1]number[#i0] of -1 sets the seed using current nano-second time."}
    stdlib["seed"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("seed", args, 2, "1", "int64", "1", "int"); !ok {
            return nil, err
        }
        var r int64
        switch args[0].(type) {
        case int:
            r = int64(args[0].(int))
        case int64:
            r = args[0].(int64)
        }
        if r == -1 {
            r = time.Now().UnixNano()
        }
        rand.Seed(r)
        return nil, err
    }

    // Matrix and tensor operations
    slhelp["matmul"] = LibHelp{in: "matrix_a, matrix_b", out: "matrix", action: "Perform classic matrix multiplication on two 2‑D arrays."}
    stdlib["matmul"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("matmul", args, 2, "2", "any", "any"); !ok {
            return nil, err
        }

        // Convert to 2-D slices and validate using TypeOf
        a, b := args[0], args[1]

        // Handle case where arrays are []interface{} (each element is a row)
        var matrixA, matrixB [][]any
        if sliceA, okA := a.([]interface{}); okA {
            // Convert []interface{} to [][]interface{}
            matrixA = make([][]any, len(sliceA))
            for i, val := range sliceA {
                matrixA[i] = val.([]any)
            }
        } else {
            // Already [][]interface{}
            matrixA = a.([][]any)
        }

        if sliceB, okB := b.([]interface{}); okB {
            // Convert []interface{} to [][]interface{}
            matrixB = make([][]any, len(sliceB))
            for i, val := range sliceB {
                matrixB[i] = val.([]any)
            }
        } else {
            // Already [][]interface{}
            matrixB = b.([][]any)
        }

        // Use TypeOf for more reliable type checking
        if reflect.TypeOf(matrixA).Kind() != reflect.Slice || reflect.TypeOf(matrixB).Kind() != reflect.Slice {
            return nil, errors.New("matmul: both arguments must be 2-D arrays")
        }

        // Check if we have 2-D arrays (not 1-D or 3-D+)
        if len(matrixA) == 0 || len(matrixB) == 0 {
            return nil, errors.New("matmul: empty matrices not allowed")
        }

        // Get dimensions
        rowsA := len(matrixA)
        colsA := len(matrixA[0])
        rowsB := len(matrixB)
        colsB := len(matrixB[0])

        // Validate inner dimensions match
        if colsA != rowsB {
            return nil, errors.New(sf("matmul: inner dimensions do not match (%d vs %d)", colsA, rowsB))
        }

        // Validate all rows have consistent column counts
        for i := 0; i < rowsA; i++ {
            if len(matrixA[i]) != colsA {
                return nil, errors.New("matmul: first matrix has inconsistent row lengths")
            }
        }
        for i := 0; i < rowsB; i++ {
            if len(matrixB[i]) != colsB {
                return nil, errors.New("matmul: second matrix has inconsistent row lengths")
            }
        }

        // Create result matrix
        result := make([][]any, rowsA)
        for i := range result {
            result[i] = make([]any, colsB)
        }

        // Perform matrix multiplication
        for i := 0; i < rowsA; i++ {
            for j := 0; j < colsB; j++ {
                sum := 0.0
                for k := 0; k < colsA; k++ {
                    aVal, _ := GetAsFloat(matrixA[i][k])
                    bVal, _ := GetAsFloat(matrixB[k][j])
                    sum += aVal * bVal
                }
                result[i][j] = sum
            }
        }

        return result, nil
    }

    slhelp["dot"] = LibHelp{in: "a, b", out: "scalar_or_vector", action: "Compute inner product (dot product) of vectors or matrices."}
    stdlib["dot"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("dot", args, 2, "2", "any", "any"); !ok {
            return nil, err
        }

        a, b := args[0], args[1]
        ra := reflect.ValueOf(a)
        rb := reflect.ValueOf(b)

        if ra.Kind() != reflect.Slice || rb.Kind() != reflect.Slice {
            return nil, errors.New("dot: both arguments must be arrays")
        }

        // Determine dimensions
        dimsA := getSliceDimensions(a)
        dimsB := getSliceDimensions(b)

        // Vector · Vector → scalar
        if len(dimsA) == 1 && len(dimsB) == 1 {
            if dimsA[0] != dimsB[0] {
                return nil, errors.New("dot: vectors must have same length")
            }

            // Check for big.Float arrays first
            if bigA, okA := a.([]*big.Float); okA {
                if bigB, okB := b.([]*big.Float); okB {
                    // Both are big.Float arrays - preserve precision
                    result := new(big.Float)
                    for i := 0; i < dimsA[0]; i++ {
                        product := new(big.Float).Mul(bigA[i], bigB[i])
                        result.Add(result, product)
                    }
                    return result, nil
                }
            }

            // Fall back to float64 for other types
            sum := 0.0
            for i := 0; i < dimsA[0]; i++ {
                aVal, _ := GetAsFloat(ra.Index(i).Interface())
                bVal, _ := GetAsFloat(rb.Index(i).Interface())
                sum += aVal * bVal
            }
            return sum, nil
        }

        // Matrix · Vector → vector
        if len(dimsA) == 2 && len(dimsB) == 1 {
            if dimsA[1] != dimsB[0] {
                return nil, errors.New("dot: matrix columns must match vector length")
            }
            result := make([]float64, dimsA[0])
            for i := 0; i < dimsA[0]; i++ {
                sum := 0.0
                for j := 0; j < dimsA[1]; j++ {
                    aVal, _ := GetAsFloat(ra.Index(i).Index(j).Interface())
                    bVal, _ := GetAsFloat(rb.Index(j).Interface())
                    sum += aVal * bVal
                }
                result[i] = sum
            }
            return result, nil
        }

        // Vector · Matrix → vector (less common but supported)
        if len(dimsA) == 1 && len(dimsB) == 2 {
            if dimsA[0] != dimsB[0] {
                return nil, errors.New("dot: vector length must match matrix rows")
            }
            result := make([]float64, dimsB[1])
            for j := 0; j < dimsB[1]; j++ {
                sum := 0.0
                for i := 0; i < dimsA[0]; i++ {
                    aVal, _ := GetAsFloat(ra.Index(i).Interface())
                    bVal, _ := GetAsFloat(rb.Index(i).Index(j).Interface())
                    sum += aVal * bVal
                }
                result[j] = sum
            }
            return result, nil
        }

        // Matrix · Matrix → scalar (flattened inner product)
        if len(dimsA) == 2 && len(dimsB) == 2 {
            if dimsA[0] != dimsB[0] || dimsA[1] != dimsB[1] {
                return nil, errors.New("dot: matrices must have same dimensions for flattened inner product")
            }
            sum := 0.0
            for i := 0; i < dimsA[0]; i++ {
                for j := 0; j < dimsA[1]; j++ {
                    aVal, _ := GetAsFloat(ra.Index(i).Index(j).Interface())
                    bVal, _ := GetAsFloat(rb.Index(i).Index(j).Interface())
                    sum += aVal * bVal
                }
            }
            return sum, nil
        }

        return nil, errors.New("dot: unsupported operand dimensions")
    }

    slhelp["transpose"] = LibHelp{in: "matrix", out: "matrix", action: "Transpose a 2‑D matrix (swap rows and columns)."}
    stdlib["transpose"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
        if ok, err := expect_args("transpose", args, 1, "1", "any"); !ok {
            return nil, err
        }

        a := args[0]

        // Handle case where array is []interface{} (each element is a row)
        var matrix [][]any
        if slice, ok := a.([]interface{}); ok {
            // Convert []interface{} to [][]interface{}
            matrix = make([][]any, len(slice))
            for i, val := range slice {
                matrix[i] = val.([]any)
            }
        } else {
            // Already [][]interface{}
            matrix = a.([][]any)
        }

        // Use TypeOf for type checking
        if reflect.TypeOf(matrix).Kind() != reflect.Slice {
            return nil, errors.New("transpose: argument must be a 2-D array")
        }

        if len(matrix) == 0 {
            return make([][]float64, 0), nil
        }

        // Check if we have a 2-D array
        if len(matrix[0]) == 0 {
            return nil, errors.New("transpose: argument must be a 2-D array")
        }

        rows := len(matrix)
        cols := len(matrix[0])

        // Validate all rows have consistent column counts
        for i := 0; i < rows; i++ {
            if len(matrix[i]) != cols {
                return nil, errors.New("transpose: matrix has inconsistent row lengths")
            }
        }

        // Create transposed matrix
        result := make([][]float64, cols)
        for i := range result {
            result[i] = make([]float64, rows)
        }

        // Perform transpose
        for i := 0; i < rows; i++ {
            for j := 0; j < cols; j++ {
                val, _ := GetAsFloat(matrix[i][j])
                result[j][i] = val
            }
        }

        return result, nil
    }

    installNumericMathOverrides()
}

func num_min(a any, b any) any {
    x := GetAsBigFloat(a)
    y := GetAsBigFloat(b)
    if x.Cmp(y) == -1 {
        return a
    }
    // otherwise a==b or a>b
    return b
}

func num_max(a any, b any) any {
    x := GetAsBigFloat(a)
    y := GetAsBigFloat(b)
    if x.Cmp(y) == 1 {
        return a
    }
    // otherwise a==b or a>b
    return b
}

func min_int16(s []int16) (m int16) {
    for i, e := range s {
        if i == 0 || e < m {
            m = e
        }
    }
    return m
}

func min_int(s []int) (m int) {
    for i, e := range s {
        if i == 0 || e < m {
            m = e
        }
    }
    return m
}

func min_int64(s []int64) (m int64) {
    for i, e := range s {
        if i == 0 || e < m {
            m = e
        }
    }
    return m
}

func min_uint(s []uint) (m uint) {
    for i, e := range s {
        if i == 0 || e < m {
            m = e
        }
    }
    return m
}

func min_float64(s []float64) (m float64) {
    for i, e := range s {
        if i == 0 || e < m {
            m = e
        }
    }
    return m
}

func min_float32(s []float32) (m float32) {
    for i, e := range s {
        if i == 0 || e < m {
            m = e
        }
    }
    return m
}

func min_inter(s []any) (m float64) {
    for i, e := range s {
        ee, err := GetAsFloat(sf("%v", e))
        if !err && (i == 0 || ee < m) {
            m = ee
        }
    }
    return m
}

func max_int16(s []int16) (m int16) {
    for i, e := range s {
        if i == 0 || e > m {
            m = e
        }
    }
    return m
}

func max_int(s []int) (m int) {
    for i, e := range s {
        if i == 0 || e > m {
            m = e
        }
    }
    return m
}

func max_int64(s []int64) (m int64) {
    for i, e := range s {
        if i == 0 || e > m {
            m = e
        }
    }
    return m
}

func max_uint(s []uint) (m uint) {
    for i, e := range s {
        if i == 0 || e > m {
            m = e
        }
    }
    return m
}

func max_float64(s []float64) (m float64) {
    for i, e := range s {
        if i == 0 || e > m {
            m = e
        }
    }
    return m
}

func max_float32(s []float32) (m float32) {
    for i, e := range s {
        if i == 0 || e > m {
            m = e
        }
    }
    return m
}

func max_inter(s []any) (m float64) {
    for i, e := range s {
        ee, err := GetAsFloat(sf("%v", e))
        if !err && (i == 0 || ee > m) {
            m = ee
        }
    }
    return m
}

func avg_int(s []int) (m int) {
    c := float64(0)
    sum := float64(0)
    for _, e := range s {
        sum += float64(e)
        c++
    }
    if c != 0 {
        return int(sum / c)
    }
    panic(fmt.Errorf("divide by zero generating an average"))
}

func avg_int64(s []int64) (m int64) {
    c := float64(0)
    sum := float64(0)
    for _, e := range s {
        sum += float64(e)
        c++
    }
    if c != 0 {
        return int64(sum / c)
    }
    panic(fmt.Errorf("divide by zero generating an average"))
}

func avg_uint(s []uint) (m uint) {
    c := float64(0)
    sum := float64(0)
    for _, e := range s {
        sum += float64(e)
        c++
    }
    if c != 0 {
        return uint(sum / c)
    }
    panic(fmt.Errorf("divide by zero generating an average"))
}

func avg_float64(s []float64) (m float64) {
    c := float64(0)
    sum := float64(0)
    for _, e := range s {
        sum += float64(e)
        c++
    }
    if c != 0 {
        return sum / c
    }
    panic(fmt.Errorf("divide by zero generating an average"))
}

func avg_inter(s []any) (m float64) {
    c := float64(0)
    sum := float64(0)
    for _, e := range s {
        ee, _ := GetAsFloat(sf("%v", e))
        sum += ee
        c++
    }
    if c != 0 {
        return sum / c
    }
    panic(fmt.Errorf("divide by zero generating an average"))
}

func sum_uint(s []uint) uint {
    sum := float64(0)
    for _, e := range s {
        sum += float64(e)
    }
    return uint(sum)
}

func sum_int(s []int) int {
    sum := float64(0)
    for _, e := range s {
        sum += float64(e)
    }
    return int(sum)
}

func sum_int64(s []int64) int64 {
    sum := float64(0)
    for _, e := range s {
        sum += float64(e)
    }
    return int64(sum)
}

func sum_float64(s []float64) float64 {
    sum := float64(0)
    for _, e := range s {
        sum += float64(e)
    }
    return sum
}

func sum_inter(s []any) float64 {
    sum := float64(0)
    for _, e := range s {
        ee, _ := GetAsFloat(sf("%v", e))
        sum += ee
    }
    return sum
}

// flattenSlice recursively flattens a multi-dimensional slice into a 1D slice of any values
func flattenSlice(v any) []any {
    rv := reflect.ValueOf(v)
    if rv.Kind() != reflect.Slice {
        return []any{v}
    }

    var result []any
    for i := 0; i < rv.Len(); i++ {
        elem := rv.Index(i).Interface()
        if reflect.TypeOf(elem).Kind() == reflect.Slice {
            result = append(result, flattenSlice(elem)...)
        } else {
            result = append(result, elem)
        }
    }
    return result
}

// sum_fast_1d handles common 1D array types with optimized paths
func sum_fast_1d(v any) (float64, bool) {
    switch arr := v.(type) {
    case []int:
        sum := 0.0
        for _, val := range arr {
            sum += float64(val) // Direct conversion, no intermediate steps
        }
        return sum, true
    case []int64:
        sum := 0.0
        for _, val := range arr {
            sum += float64(val) // Direct conversion, no intermediate steps
        }
        return sum, true
    case []uint:
        sum := 0.0
        for _, val := range arr {
            sum += float64(val) // Direct conversion, no intermediate steps
        }
        return sum, true
    case []float64:
        sum := 0.0
        for _, val := range arr {
            sum += val // No conversion needed
        }
        return sum, true
    case []float32:
        sum := 0.0
        for _, val := range arr {
            sum += float64(val)
        }
        return sum, true
    case []uint8:
        sum := 0.0
        for _, val := range arr {
            sum += float64(val) // Direct conversion, no intermediate steps
        }
        return sum, true
    case []uint32:
        sum := 0.0
        for _, val := range arr {
            sum += float64(val) // Direct conversion, no intermediate steps
        }
        return sum, true
    case []uint64:
        sum := 0.0
        for _, val := range arr {
            sum += float64(val) // Direct conversion, no intermediate steps
        }
        return sum, true
    }
    return 0.0, false // Not a fast-path type
}

// sum_multi handles multi-dimensional arrays by flattening them and computing sum
func sum_multi(v any) float64 {
    if !isSlice(v) {
        // Handle scalar case
        f, hasError := GetAsFloat(v)
        if hasError {
            return math.NaN()
        }
        return f
    }

    dims := getSliceDimensions(v)
    if len(dims) == 1 {
        // Try fast path first
        if result, ok := sum_fast_1d(v); ok {
            return result
        }

        // Fall back to existing implementations for other types
        switch v.(type) {
        case []int:
            return float64(sum_int(v.([]int)))
        case []int64:
            return float64(sum_int64(v.([]int64)))
        case []uint:
            return float64(sum_uint(v.([]uint)))
        case []float64:
            return sum_float64(v.([]float64))
        case []float32:
            sum := 0.0
            for _, val := range v.([]float32) {
                sum += float64(val)
            }
            return sum
        case []any:
            // Check if this is actually a multi-dimensional array
            anySlice := v.([]any)
            if len(anySlice) > 0 && isSlice(anySlice[0]) {
                // Multi-dimensional array - flatten and compute
                flat := flattenSlice(v)
                return sum_inter(flat)
            } else {
                // True 1D []any slice
                return sum_inter(anySlice)
            }
        default:
            // For other types, try to convert to float64
            flat := flattenSlice(v)
            return sum_inter(flat)
        }
    } else {
        // Multi-dimensional case - flatten and compute
        flat := flattenSlice(v)
        return sum_inter(flat)
    }
}

// avg_multi handles multi-dimensional arrays by flattening them and computing average
func avg_multi(v any) float64 {
    if !isSlice(v) {
        // Handle scalar case
        f, hasError := GetAsFloat(v)
        if hasError {
            return math.NaN()
        }
        return f
    }

    dims := getSliceDimensions(v)
    if len(dims) == 1 {
        // Use existing 1D implementations
        switch v.(type) {
        case []int:
            return float64(avg_int(v.([]int)))
        case []int64:
            return float64(avg_int64(v.([]int64)))
        case []uint:
            return float64(avg_uint(v.([]uint)))
        case []float64:
            return avg_float64(v.([]float64))
        case []any:
            // Check if this is actually a multi-dimensional array
            anySlice := v.([]any)
            if len(anySlice) > 0 && isSlice(anySlice[0]) {
                // Multi-dimensional array - flatten and compute
                flat := flattenSlice(v)
                return avg_inter(flat)
            } else {
                // True 1D []any slice
                return avg_inter(anySlice)
            }
        default:
            // For other types, try to convert to float64
            flat := flattenSlice(v)
            return avg_inter(flat)
        }
    } else {
        // Multi-dimensional case - flatten and compute
        flat := flattenSlice(v)
        return avg_inter(flat)
    }
}

// min_multi handles multi-dimensional arrays by flattening them and finding minimum
func min_multi(v any) float64 {
    if !isSlice(v) {
        // Handle scalar case
        f, hasError := GetAsFloat(v)
        if hasError {
            return math.NaN()
        }
        return f
    }

    dims := getSliceDimensions(v)
    if len(dims) == 1 {
        // Use existing 1D implementations
        switch v.(type) {
        case []int:
            return float64(min_int(v.([]int)))
        case []int64:
            return float64(min_int64(v.([]int64)))
        case []uint:
            return float64(min_uint(v.([]uint)))
        case []float64:
            return min_float64(v.([]float64))
        case []float32:
            return float64(min_float32(v.([]float32)))
        case []any:
            // Check if this is actually a multi-dimensional array
            anySlice := v.([]any)
            if len(anySlice) > 0 && isSlice(anySlice[0]) {
                // Multi-dimensional array - flatten and compute
                flat := flattenSlice(v)
                return min_inter(flat)
            } else {
                // True 1D []any slice
                return min_inter(anySlice)
            }
        default:
            // For other types, try to convert to float64
            flat := flattenSlice(v)
            return min_inter(flat)
        }
    } else {
        // Multi-dimensional case - flatten and compute
        flat := flattenSlice(v)
        return min_inter(flat)
    }
}

// max_multi handles multi-dimensional arrays by flattening them and finding maximum
func max_multi(v any) float64 {
    if !isSlice(v) {
        // Handle scalar case
        f, hasError := GetAsFloat(v)
        if hasError {
            return math.NaN()
        }
        return f
    }

    dims := getSliceDimensions(v)
    if len(dims) == 1 {
        // Use existing 1D implementations
        switch v.(type) {
        case []int:
            return float64(max_int(v.([]int)))
        case []int64:
            return float64(max_int64(v.([]int64)))
        case []uint:
            return float64(max_uint(v.([]uint)))
        case []float64:
            return max_float64(v.([]float64))
        case []float32:
            return float64(max_float32(v.([]float32)))
        case []any:
            // Check if this is actually a multi-dimensional array
            anySlice := v.([]any)
            if len(anySlice) > 0 && isSlice(anySlice[0]) {
                // Multi-dimensional array - flatten and compute
                flat := flattenSlice(v)
                return max_inter(flat)
            } else {
                // True 1D []any slice
                return max_inter(anySlice)
            }
        default:
            // For other types, try to convert to float64
            flat := flattenSlice(v)
            return max_inter(flat)
        }
    } else {
        // Multi-dimensional case - flatten and compute
        flat := flattenSlice(v)
        return max_inter(flat)
    }
}

func floor(x float64) float64 {
    return math.Floor(x)
}

func round(x float64) float64 {
    return math.Round(x)
}

/*

Author: https://github.com/gorhill
Source: https://gist.github.com/gorhill/5285193

A Go function to render a number to a string based on
the following user-specified criteria:

* thousands separator
* decimal separator
* decimal precision

Usage: s := RenderFloat(format, n)

The format parameter tells how to render the number n.

http://play.golang.org/p/LXc1Ddm1lJ

Examples of format strings, given n = 12345.6789:

"#,###.##" => "12,345.67"
"#,###." => "12,345"
"#,###" => "12345,678"
"#\u202F###,##" => "12 345,67"
"#.###,######" => 12.345,678900
"" (aka default format) => 12,345.67

The highest precision allowed is 9 digits after the decimal symbol.
There is also a version for integer number, RenderInteger(),
which is convenient for calls within template.

I didnt feel it was worth to publish a library just for this piece
of code, hence the snippet. Feel free to reuse as you wish.

Source Modified:

*/

var renderFloatPrecisionMultipliers = [10]float64{
    1,
    10,
    100,
    1000,
    10000,
    100000,
    1000000,
    10000000,
    100000000,
    1000000000,
}

var renderFloatPrecisionRounders = [10]float64{
    0.5,
    0.05,
    0.005,
    0.0005,
    0.00005,
    0.000005,
    0.0000005,
    0.00000005,
    0.000000005,
    0.0000000005,
}

func RenderFloat(format string, n float64) string {

    if math.IsNaN(n) {
        return "NaN"
    }
    if n > math.MaxFloat64 {
        return "Inf"
    }
    if n < -math.MaxFloat64 {
        return "-Inf"
    }

    // default format
    precision := 2
    decimalStr := "."
    thousandStr := ","
    positiveStr := ""
    negativeStr := "-"

    if len(format) > 0 {
        // If there is an explicit format directive,
        // then default values are these:
        precision = 9
        thousandStr = ""

        // collect indices of meaningful formatting directives
        formatDirectiveChars := []rune(format)
        formatDirectiveIndices := make([]int, 0)
        for i, char := range formatDirectiveChars {
            if char != '#' && char != '0' {
                formatDirectiveIndices = append(formatDirectiveIndices, i)
            }
        }

        if len(formatDirectiveIndices) > 0 {
            // Directive at index 0:
            //   Must be a '+'
            //   Raise an error if not the case
            // index: 0123456789
            //        +0.000,000
            //        +000,000.0
            //        +0000.00
            //        +0000
            if formatDirectiveIndices[0] == 0 {
                if formatDirectiveChars[formatDirectiveIndices[0]] != '+' {
                    panic("RenderFloat(): invalid positive sign directive")
                }
                positiveStr = "+"
                formatDirectiveIndices = formatDirectiveIndices[1:]
            }

            // Two directives:
            //   First is thousands separator
            //   Raise an error if not followed by 3-digit
            // 0123456789
            // 0.000,000
            // 000,000.00
            if len(formatDirectiveIndices) == 2 {
                if (formatDirectiveIndices[1] - formatDirectiveIndices[0]) != 4 {
                    panic("RenderFloat(): thousands separator directive must be followed by 3 digit-specifiers")
                }
                thousandStr = string(formatDirectiveChars[formatDirectiveIndices[0]])
                formatDirectiveIndices = formatDirectiveIndices[1:]
            }

            // One directive:
            //   Directive is decimal separator
            //   The number of digit-specifier following the separator indicates wanted precision
            // 0123456789
            // 0.00
            // 000,0000
            if len(formatDirectiveIndices) == 1 {
                decimalStr = string(formatDirectiveChars[formatDirectiveIndices[0]])
                precision = len(formatDirectiveChars) - formatDirectiveIndices[0] - 1
            }
        }
    }

    // generate sign part
    var signStr string
    if n >= 0.000000001 {
        signStr = positiveStr
    } else if n <= -0.000000001 {
        signStr = negativeStr
        n = -n
    } else {
        signStr = ""
        n = 0.0
    }

    // split number into integer and fractional parts
    intf, fracf := math.Modf(n + renderFloatPrecisionRounders[precision])

    // generate integer part string
    intStr := strconv.Itoa(int(intf))
    // some systems may need this instead, x32 compiles on x64, arm?
    // intStr := strconv.FormatInt(int64(intf),10)

    // add thousand separator if required
    if len(thousandStr) > 0 {
        for i := len(intStr); i > 3; {
            i -= 3
            intStr = intStr[:i] + thousandStr + intStr[i:]
        }
    }

    // no fractional part, we can leave now
    if precision == 0 {
        return signStr + intStr
    }

    // generate fractional part
    fracStr := strconv.Itoa(int(fracf * renderFloatPrecisionMultipliers[precision]))
    // may need padding
    if len(fracStr) < precision {
        fracStr = "000000000000000"[:precision-len(fracStr)] + fracStr
    }

    return signStr + intStr + decimalStr + fracStr
}

func RenderInteger(format string, n int) string {
    return RenderFloat(format, float64(n))
}

// prod_multi handles multi-dimensional arrays by flattening them and computing product
func prod_multi(v any) float64 {
    if !isSlice(v) {
        // Handle scalar case
        f, hasError := GetAsFloat(v)
        if hasError {
            return math.NaN()
        }
        return f
    }

    dims := getSliceDimensions(v)
    if len(dims) == 1 {
        // Use existing 1D implementations
        switch v.(type) {
        case []int:
            return float64(prod_int(v.([]int)))
        case []int64:
            return float64(prod_int64(v.([]int64)))
        case []uint:
            return float64(prod_uint(v.([]uint)))
        case []float64:
            return prod_float64(v.([]float64))
        case []any:
            // Check if this is actually a multi-dimensional array
            anySlice := v.([]any)
            if len(anySlice) > 0 && isSlice(anySlice[0]) {
                // Multi-dimensional array - flatten and compute
                flat := flattenSlice(v)
                return prod_inter(flat)
            } else {
                // True 1D []any slice
                return prod_inter(anySlice)
            }
        default:
            // For other types, try to convert to float64
            flat := flattenSlice(v)
            return prod_inter(flat)
        }
    } else {
        // Multi-dimensional case - flatten and compute
        flat := flattenSlice(v)
        return prod_inter(flat)
    }
}

// Helper functions for product operations
func prod_int(nums []int) int {
    result := 1
    for _, num := range nums {
        result *= num
    }
    return result
}

func prod_int64(nums []int64) int64 {
    result := int64(1)
    for _, num := range nums {
        result *= num
    }
    return result
}

func prod_uint(nums []uint) uint {
    result := uint(1)
    for _, num := range nums {
        result *= num
    }
    return result
}

func prod_float64(nums []float64) float64 {
    result := 1.0
    for _, num := range nums {
        result *= num
    }
    return result
}

func prod_inter(nums []any) float64 {
    result := 1.0
    for _, num := range nums {
        f, hasError := GetAsFloat(num)
        if hasError {
            return math.NaN()
        }
        result *= f
    }
    return result
}
