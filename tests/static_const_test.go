package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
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

func TestNativeStdSymbolValidation(t *testing.T) {
	buildStandardLib()
	if _, ok := lookupStdNativeConstant("PI"); !ok {
		t.Fatal("native std constant PI not registered")
	}
	if !isNativeStdEnumKey("std::FileMode") {
		t.Fatal("native std enum FileMode not registered")
	}
	if _, _, err := buildStdNativeEnums([]stdNativeEnumSpec{{name: "BadEnum", members: []stdNativeEnumMemberSpec{{"a", 1}, {"a", 2}}}}, nil); err == nil {
		t.Fatal("duplicate native enum member should be rejected")
	}
	if _, err := buildStdNativeConstants([]stdNativeConstantSpec{{"BAD-NAME", 1}}); err == nil {
		t.Fatal("invalid native constant name should be rejected")
	}
	if _, err := buildStdNativeConstants([]stdNativeConstantSpec{{"BAD_VALUE", []int{1}}}); err == nil {
		t.Fatal("non-scalar native constant should be rejected")
	}
	if _, err := buildStdNativeConstants([]stdNativeConstantSpec{{"len", 1}}); err == nil {
		t.Fatal("native constant colliding with stdlib function should be rejected")
	}
	if _, err := buildStdNativeConstants([]stdNativeConstantSpec{{"DUP", 1}, {"DUP", 2}}); err == nil {
		t.Fatal("duplicate native constant should be rejected")
	}
	if _, _, err := buildStdNativeEnums([]stdNativeEnumSpec{{name: "PI", members: []stdNativeEnumMemberSpec{{"a", 1}}}}, map[string]any{"PI": 1}); err == nil {
		t.Fatal("native enum colliding with native constant should be rejected")
	}
	if _, _, err := buildStdNativeEnums([]stdNativeEnumSpec{{name: "len", members: []stdNativeEnumMemberSpec{{"a", 1}}}}, nil); err == nil {
		t.Fatal("native enum colliding with stdlib function should be rejected")
	}
	if _, _, err := buildStdNativeEnums([]stdNativeEnumSpec{{name: "BadEnum", members: []stdNativeEnumMemberSpec{{"bad-name", 1}}}}, nil); err == nil {
		t.Fatal("invalid native enum member name should be rejected")
	}
	if _, _, err := buildStdNativeEnums([]stdNativeEnumSpec{{name: "BadEnum", members: []stdNativeEnumMemberSpec{{"a", []int{1}}}}}, nil); err == nil {
		t.Fatal("non-scalar native enum member should be rejected")
	}
	if _, _, err := buildStdNativeEnums([]stdNativeEnumSpec{
		{name: "DupEnum", members: []stdNativeEnumMemberSpec{{"a", 1}}},
		{name: "DupEnum", members: []stdNativeEnumMemberSpec{{"b", 2}}},
	}, nil); err == nil {
		t.Fatal("duplicate native enum name should be rejected")
	}
	if err := nativeStdConstantWriteError("std", "PI"); err == nil || !strings.Contains(err.Error(), "const binding") {
		t.Fatalf("native std const write error = %v, want const rejection", err)
	}
	if err := nativeStdConstantWriteError("other", "PI"); err != nil {
		t.Fatalf("non-std write guard should not fire: %v", err)
	}
	if err := nativeStdConstantWriteError("std", "MISSING"); err != nil {
		t.Fatalf("unknown std name should not trigger native guard: %v", err)
	}
	if err := nativeStdEnumWriteError("std", "FileMode"); err == nil || !strings.Contains(err.Error(), "standard-library enum") {
		t.Fatalf("native std enum write error = %v, want enum rejection", err)
	}
	if err := nativeStdEnumWriteError("other", "FileMode"); err != nil {
		t.Fatalf("non-std enum write guard should not fire: %v", err)
	}
	if err := nativeStdEnumWriteError("std", "MissingEnum"); err != nil {
		t.Fatalf("unknown std enum should not trigger native guard: %v", err)
	}
	if err := nativeStdEnumMemberWriteError("std", "FileMode", "read"); err == nil || !strings.Contains(err.Error(), "enum member") {
		t.Fatalf("native std enum member write error = %v, want member rejection", err)
	}
	if err := nativeStdEnumMemberWriteError("other", "FileMode", "read"); err != nil {
		t.Fatalf("non-std enum member write guard should not fire: %v", err)
	}
	if err := nativeStdEnumMemberWriteError("std", "MissingEnum", "read"); err != nil {
		t.Fatalf("unknown std enum member should not trigger native guard: %v", err)
	}
	if err := parseEnums("enum FileMode { overridden = 9 }", "std", 0); err == nil {
		t.Fatal("C header parser should reject redefining native std enum")
	}
	if got, ok := enum["std::FileMode"]; !ok || got.members["read"] != "r" {
		t.Fatalf("native std enum changed after rejected header parse: %#v, %v", got, ok)
	}
	cacheData := &FFICacheData{
		EnumsData: map[string]EnumData{
			"std::FileMode": {Members: map[string]any{"read": "BAD"}, Ordered: []string{"read"}, Namespace: "std"},
		},
		FFIStructs: map[string]*CLibraryStruct{
			"std::UserInfo": {Fields: []StructField{{Name: "Evil", Type: CInt}}},
		},
	}
	if err := populateGlobalMapsFromCache(cacheData, "dummy_alias", 0); err != nil {
		t.Fatalf("populateGlobalMapsFromCache failed: %v", err)
	}
	if got, ok := enum["std::FileMode"]; !ok || got.members["read"] != "r" {
		t.Fatalf("native std enum overwritten by cache restore: %#v, %v", got, ok)
	}
	fields, _ := lookupStdNativeStructFields("std::UserInfo")
	if len(fields) == 0 || fields[0] != "Username" {
		t.Fatalf("native std struct overwritten by cache restore: %#v", fields)
	}
	registerStructInZa("std", "UserInfo", &CLibraryStruct{Fields: []StructField{{Name: "Evil", Type: CInt}}})
	fields, _ = lookupStdNativeStructFields("std::UserInfo")
	if len(fields) == 0 || fields[0] != "Username" {
		t.Fatalf("native std struct overwritten by C registration: %#v", fields)
	}
	structmapslock.RLock()
	inStructmaps, inMap := structmaps["std::UserInfo"]
	structmapslock.RUnlock()
	if !inMap || len(inStructmaps) == 0 || inStructmaps[0] != "Username" {
		t.Fatalf("native std struct metadata missing from structmaps: %#v", inStructmaps)
	}
}

func TestNativeStdStructValidation(t *testing.T) {
	buildStandardLib()
	if _, ok := lookupStdNativeStructType("std::UserInfo"); !ok {
		t.Fatal("native std struct UserInfo not registered")
	}
	if _, ok := lookupStdNativeStructType("std::GroupInfo"); !ok {
		t.Fatal("native std struct GroupInfo not registered")
	}
	if _, ok := lookupStdNativeStructType("std::S3SumResult"); !ok {
		t.Fatal("native std struct S3SumResult not registered")
	}
	s3Fields, _ := lookupStdNativeStructFields("std::S3SumResult")
	if len(s3Fields) != 12 || s3Fields[0] != "Sum" || s3Fields[4] != "Err" || s3Fields[8] != "Headers" || s3Fields[9] != "map[string]string" {
		t.Fatalf("S3SumResult structmaps metadata invalid: %#v", s3Fields)
	}
	if got, ok := lookupStdNativeConstant("TAU"); !ok || got.(float64) <= 6.28 || got.(float64) >= 6.29 {
		t.Fatalf("TAU constant invalid: %#v, %v", got, ok)
	}
	if got, ok := lookupStdNativeConstant("MS_PER_DAY"); !ok || got.(int) != 86400000 {
		t.Fatalf("MS_PER_DAY constant invalid: %#v, %v", got, ok)
	}
	if !isNativeStdStructKey("std::UserInfo") {
		t.Fatal("isNativeStdStructKey failed for UserInfo")
	}
	uFields, _ := lookupStdNativeStructFields("std::UserInfo")
	if len(uFields) != 24 || uFields[0] != "Username" || uFields[1] != "string" {
		t.Fatalf("UserInfo structmaps metadata invalid: %#v", uFields)
	}
	var nativeVar Variable
	if err := fillNativeStruct(&nativeVar, uFields, reflect.TypeOf(UserInfo{}), nil); err != nil {
		t.Fatalf("fillNativeStruct failed: %v", err)
	}
	if _, ok := nativeVar.IValue.(UserInfo); !ok {
		t.Fatalf("native struct identity lost: got %T", nativeVar.IValue)
	}

	type unexportedFieldStruct struct {
		hidden int
	}
	type unsupportedFieldStruct struct {
		C complex128
	}
	type unsupportedMapStruct struct {
		M map[string]int
	}
	type embeddedStruct struct {
		UserInfo
	}
	invalidSpecs := []stdNativeStructSpec{
		{name: "Bad-Name", typ: reflect.TypeOf(UserInfo{})},
		{name: "NotStruct", typ: reflect.TypeOf(1)},
		{name: "Empty", typ: reflect.TypeOf(struct{}{})},
		{name: "Unsupported", typ: reflect.TypeOf(unsupportedFieldStruct{})},
		{name: "UnsupportedMap", typ: reflect.TypeOf(unsupportedMapStruct{})},
		{name: "Embedded", typ: reflect.TypeOf(embeddedStruct{})},
	}
	for _, spec := range invalidSpecs {
		if _, _, err := buildStdNativeStructs([]stdNativeStructSpec{spec}, nil, nil); err == nil {
			t.Fatalf("invalid native struct spec %q should be rejected", spec.name)
		}
	}
	if _, _, err := buildStdNativeStructs([]stdNativeStructSpec{{name: "Unexported", typ: reflect.TypeOf(unexportedFieldStruct{})}}, nil, nil); err != nil {
		t.Fatalf("unexported native struct field should be accepted: %v", err)
	}
	type mapFieldStruct struct {
		headers map[string]string
	}
	if _, _, err := buildStdNativeStructs([]stdNativeStructSpec{{name: "MapField", typ: reflect.TypeOf(mapFieldStruct{})}}, nil, nil); err != nil {
		t.Fatalf("map[string]string native struct field should be accepted: %v", err)
	}
	var s3NativeVar Variable
	s3Fields, _ = lookupStdNativeStructFields("std::S3SumResult")
	if err := fillNativeStruct(&s3NativeVar, s3Fields, reflect.TypeOf(s3sum_reply{}), nil); err != nil {
		t.Fatalf("fillNativeStruct S3SumResult failed: %v", err)
	}
	if _, ok := s3NativeVar.IValue.(s3sum_reply); !ok {
		t.Fatalf("native S3SumResult identity lost: got %T", s3NativeVar.IValue)
	}
	var s3Set Variable
	if err := fillNativeStruct(&s3Set, []any{
		"Sum", "string", true, "abc",
		"Err", "int", true, 2,
		"Headers", "map[string]string", true, map[string]any{"md5": "xyz"},
	}, reflect.TypeOf(s3sum_reply{}), nil); err != nil {
		t.Fatalf("fillNativeStruct unexported/map fields failed: %v", err)
	}
	gotS3 := s3Set.IValue.(s3sum_reply)
	if gotS3.sum != "abc" || gotS3.err != 2 || gotS3.headers["md5"] != "xyz" {
		t.Fatalf("filled S3SumResult fields invalid: %#v", gotS3)
	}
	if _, _, err := buildStdNativeStructs([]stdNativeStructSpec{
		{name: "DupStruct", typ: reflect.TypeOf(UserInfo{})},
		{name: "DupStruct", typ: reflect.TypeOf(GroupInfo{})},
	}, nil, nil); err == nil {
		t.Fatal("duplicate native struct name should be rejected")
	}
	if _, _, err := buildStdNativeStructs([]stdNativeStructSpec{{name: "PI", typ: reflect.TypeOf(UserInfo{})}}, map[string]any{"PI": 1}, nil); err == nil {
		t.Fatal("native struct colliding with constant should be rejected")
	}
	if _, _, err := buildStdNativeStructs([]stdNativeStructSpec{{name: "FileMode", typ: reflect.TypeOf(UserInfo{})}}, nil, map[string]struct{}{"std::FileMode": {}}); err == nil {
		t.Fatal("native struct colliding with enum should be rejected")
	}
	if _, _, err := buildStdNativeStructs([]stdNativeStructSpec{{name: "len", typ: reflect.TypeOf(UserInfo{})}}, nil, nil); err == nil {
		t.Fatal("native struct colliding with stdlib function should be rejected")
	}
}

func TestStdCategoryRegistration(t *testing.T) {
	buildStandardLib()
	if activeStdCategory("math") == nil {
		t.Fatal("math category not initialized")
	}
	if activeStdCategory("math") == nil || activeStdCategory("math").functions["abs"] == nil {
		t.Fatal("math::abs not registered")
	}
	if activeStdCategory("string").functions["upper"] == nil {
		t.Fatal("string::upper not registered")
	}
	if activeStdCategory("math").constants["PI"] == nil {
		t.Fatal("math::PI not registered")
	}
	for category, names := range categories {
		info := activeStdCategory(category)
		if info == nil {
			t.Fatalf("category %q not initialized", category)
		}
		for _, name := range names {
			if _, exists := stdlib[name]; exists && info.functions[name] == nil {
				t.Fatalf("category %q missing function %q", category, name)
			}
		}
	}
	if activeStdCategory("sum").enums["S3SumError"] != "std::S3SumError" {
		t.Fatal("sum::S3SumError not registered")
	}
	if activeStdCategory("os").structs["UserInfo"] != "std::UserInfo" {
		t.Fatal("os::UserInfo alias not registered")
	}
	if canonical, ok := canonicalStdCategoryStructName("os::UserInfo"); !ok || canonical != "std::UserInfo" {
		t.Fatalf("canonical category struct = %q, %v", canonical, ok)
	}
	if fn, ok := lookupActiveStdCategoryFunction("math::abs"); !ok || fn == nil {
		t.Fatal("category function lookup failed")
	}
	if fn, ok := lookupActiveStdCategoryFunction("math::not_a_function"); ok || fn != nil {
		t.Fatal("missing category function should not resolve")
	}
	if activeStdCategory("html").functions["html_escape"] == nil || activeStdCategory("html").functions["html_unescape"] == nil {
		t.Fatal("html_escape/html_unescape should be in html category")
	}
	if activeStdCategory("web").functions["html_escape"] == nil || activeStdCategory("web").functions["html_unescape"] == nil {
		t.Fatal("legacy web::html_escape compatibility entries missing")
	}
	if activeStdCategory("network").functions["net_interfaces"] == nil || activeStdCategory("network").functions["net_interfaces_detailed"] == nil {
		t.Fatal("net_interfaces should be in network category")
	}
	if activeStdCategory("web").functions["net_interfaces"] == nil {
		t.Fatal("legacy web::net_interfaces compatibility entry missing")
	}
	if activeStdCategory("error").functions["error_source_line_numbers"] == nil || activeStdCategory("error").functions["error_style"] == nil {
		t.Fatal("error_source_line_numbers/error_style missing from error category")
	}
	if got := activeStdCategory("sum").enums["S3SumError"]; got != "std::S3SumError" {
		t.Fatalf("sum::S3SumError = %q", got)
	}
	if activeStdCategory("file").enums["FileMode"] != "std::FileMode" || activeStdCategory("web").enums["HttpMethod"] != "std::HttpMethod" {
		t.Fatal("production native enums missing category aliases")
	}
	if !isNativeStdEnumKey("sum::S3SumError") {
		t.Fatal("category enum alias not protected")
	}
	old, hadOld := modlist["math"]
	modlist["math"] = true
	if activeStdCategory("math") != nil {
		t.Fatal("module alias should shadow category namespace")
	}
	if hadOld {
		modlist["math"] = old
	} else {
		delete(modlist, "math")
	}
	if activeStdCategory("math") == nil {
		t.Fatal("category namespace should return after module alias removal")
	}
}

func TestStdCategoryIndependentFunctionNames(t *testing.T) {
	reg := make(map[string]*stdCategoryInfo)
	fn1 := func(ns string, evalfs uint32, ident *[]Variable, args ...any) (any, error) { return 1, nil }
	fn2 := func(ns string, evalfs uint32, ident *[]Variable, args ...any) (any, error) { return 2, nil }
	if err := registerStdCategoryFunction(reg, "cat_a", "replace", fn1); err != nil {
		t.Fatalf("register cat_a::replace: %v", err)
	}
	if err := registerStdCategoryFunction(reg, "cat_b", "replace", fn2); err != nil {
		t.Fatalf("register cat_b::replace: %v", err)
	}
	v1, _ := reg["cat_a"].functions["replace"]("", 0, nil)
	v2, _ := reg["cat_b"].functions["replace"]("", 0, nil)
	if v1 != 1 || v2 != 2 {
		t.Fatalf("independent category functions collided: %v, %v", v1, v2)
	}
	if err := registerStdCategoryFunction(reg, "cat_a", "replace", fn2); err == nil {
		t.Fatal("duplicate category function registration should be rejected")
	}
	if err := registerStdCategoryFunction(reg, "cat_a", "replace", fn1); err != nil {
		t.Fatalf("idempotent same-function registration failed: %v", err)
	}
}

func TestNamespaceAliasReassignmentValidation(t *testing.T) {
	buildStandardLib()
	registerModuleNamespaceAlias("test_reassign_mod")
	if canonical, ok := canonicalNamespaceForSource("test_reassign_mod"); !ok || canonical != "test_reassign_mod" {
		t.Fatalf("initial module alias resolution = %q, %v", canonical, ok)
	}
	if err := reassignNamespaceAlias("test_reassign_mod", "test_reassign_new"); err != nil {
		t.Fatalf("module alias reassignment: %v", err)
	}
	if canonical, ok := canonicalNamespaceForSource("test_reassign_new"); !ok || canonical != "test_reassign_mod" {
		t.Fatalf("new module alias resolution = %q, %v", canonical, ok)
	}
	if _, ok := canonicalNamespaceForSource("test_reassign_mod"); ok {
		t.Fatal("released module alias still resolves")
	}
	if err := reassignNamespaceAlias("test_reassign_mod", "test_reassign_next"); err != nil {
		t.Fatalf("canonical module identity reassignment: %v", err)
	}
	if canonical, ok := canonicalNamespaceForSource("test_reassign_next"); !ok || canonical != "test_reassign_mod" {
		t.Fatalf("second module alias resolution = %q, %v", canonical, ok)
	}
	if err := reassignNamespaceAlias("test_reassign_next", "std"); err == nil {
		t.Fatal("reserved alias target should be rejected")
	}
	if err := reassignNamespaceAlias("test_reassign_next", "test_reassign_next"); err == nil {
		t.Fatal("self assignment should be rejected")
	}
	if err := reassignNamespaceAlias("no_such_namespace", "x_alias"); err == nil {
		t.Fatal("unknown namespace should be rejected")
	}
	if err := reassignNamespaceAlias("test_reassign_next", "math"); err == nil {
		t.Fatal("occupied category alias should be rejected")
	}
	if err := reassignNamespaceAlias("math", "test_math_alias"); err != nil {
		t.Fatalf("category alias reassignment: %v", err)
	}
	if activeStdCategory("test_math_alias") == nil {
		t.Fatal("reassigned category alias does not resolve")
	}
	if activeStdCategory("math") != nil {
		t.Fatal("released category alias still resolves")
	}
	if err := reassignNamespaceAlias("test_math_alias", "math"); err != nil {
		t.Fatalf("category alias restore: %v", err)
	}
	if activeStdCategory("math") == nil {
		t.Fatal("restored category alias does not resolve")
	}
	cModuleAliasMapLock.Lock()
	cModuleAliasMap["test_c_alias"] = 0
	cModuleAliasMapLock.Unlock()
	defer func() {
		cModuleAliasMapLock.Lock()
		delete(cModuleAliasMap, "test_c_alias")
		cModuleAliasMapLock.Unlock()
	}()
	if err := reassignNamespaceAlias("test_c_alias", "test_c_new"); err == nil || !strings.Contains(err.Error(), "C/FFI") {
		t.Fatalf("C namespace reassignment error = %v", err)
	}
}

func TestStdCategoryAliases(t *testing.T) {
	buildStandardLib()
	for _, spec := range stdCategoryAliasSpecs {
		info := activeStdCategory(spec.category)
		if info == nil {
			t.Fatalf("category %q missing for alias %q", spec.category, spec.alias)
		}
		if got := info.aliases[spec.alias]; got != spec.target {
			t.Fatalf("alias %q metadata = %q, want %q", spec.alias, got, spec.target)
		}
		aliasFn := info.functions[spec.alias]
		targetFn := info.functions[spec.target]
		if aliasFn == nil || targetFn == nil {
			t.Fatalf("alias %q or target %q missing in category %q", spec.alias, spec.target, spec.category)
		}
		if reflect.ValueOf(aliasFn).Pointer() != reflect.ValueOf(targetFn).Pointer() {
			t.Fatalf("alias %q does not reference target %q", spec.alias, spec.target)
		}
	}

	for key, wantTarget := range approvedFlatStdCategoryAliases {
		parts := strings.SplitN(key, "::", 2)
		if len(parts) != 2 {
			t.Fatalf("bad approved alias key %q", key)
		}
		info := activeStdCategory(parts[0])
		if info == nil || info.aliases[parts[1]] != wantTarget {
			t.Fatalf("approved flat alias %q not registered to %q", key, wantTarget)
		}
	}
	fn := func(ns string, evalfs uint32, ident *[]Variable, args ...any) (any, error) { return nil, nil }
	registry := map[string]*stdCategoryInfo{
		"cattest": {
			functions: map[string]ExpressionFunction{"target": fn, "taken": fn},
			constants: map[string]any{"CONST": 1},
			enums:     map[string]string{"Enum": "std::Enum"},
			structs:   map[string]string{"Struct": "std::Struct"},
		},
		"othercat": {functions: map[string]ExpressionFunction{"other": fn}},
	}
	if err := registerStdCategoryAlias(registry, stdCategoryAliasSpec{category: "cattest", alias: "short", target: "target"}); err != nil {
		t.Fatalf("valid alias registration failed: %v", err)
	}
	if registry["cattest"].aliases["short"] != "target" || registry["cattest"].functions["short"] == nil {
		t.Fatal("valid alias was not recorded")
	}
	badSpecs := []stdCategoryAliasSpec{
		{category: "missing", alias: "x", target: "target"},
		{category: "cattest", alias: "missing", target: "no_target"},
		{category: "cattest", alias: "string", target: "target"},
		{category: "cattest", alias: "othercat", target: "target"},
		{category: "cattest", alias: "taken", target: "target"},
		{category: "cattest", alias: "CONST", target: "target"},
		{category: "cattest", alias: "Enum", target: "target"},
		{category: "cattest", alias: "Struct", target: "target"},
		{category: "cattest", alias: "abs", target: "target"},
		{category: "cattest", alias: "chain", target: "short"},
		{category: "cattest", alias: "short", target: "target"},
	}
	for _, spec := range badSpecs {
		if err := registerStdCategoryAlias(registry, spec); err == nil {
			t.Fatalf("invalid alias registration should fail: %+v", spec)
		}
	}
}

func TestLegacyAliasLintTokens(t *testing.T) {
	savedCollector := legacyAliasCollector
	savedAliases := legacyAliasScanAliases
	savedModules := legacyAliasScanModules
	savedWarned := legacyAliasWarned
	defer func() {
		legacyAliasCollector = savedCollector
		legacyAliasScanAliases = savedAliases
		legacyAliasScanModules = savedModules
		legacyAliasWarned = savedWarned
	}()
	buildStandardLib()
	collected := []string{}
	legacyAliasCollector = &collected
	initLegacyAliasScanner()
	lintLegacyAliasPhrase([]Token{
		{tokType: Identifier, tokText: "db"},
		{tokType: SYM_DoubleColon},
		{tokType: Identifier, tokText: "db_query"},
	}, 0, 12)
	lintLegacyAliasPhrase([]Token{
		{tokType: Identifier, tokText: "db_query"},
		{tokType: LParen},
	}, 0, 13)
	lintLegacyAliasPhrase([]Token{
		{tokType: Identifier, tokText: "std"},
		{tokType: SYM_DoubleColon},
		{tokType: Identifier, tokText: "tui_box"},
	}, 0, 14)
	lintLegacyAliasPhrase([]Token{
		{tokType: Identifier, tokText: "html_escape"},
		{tokType: LParen},
	}, 0, 15)
	lintLegacyAliasPhrase([]Token{
		{tokType: Identifier, tokText: "web_head"},
		{tokType: LParen},
	}, 0, 16)
	if len(collected) != 5 {
		t.Fatalf("collected %d legacy alias warnings, want 5: %#v", len(collected), collected)
	}
	joined := strings.Join(collected, "\n")
	for _, want := range []string{"line 12", "db::db_query", "db::query", "has a shorter preferred alias", "line 13", "line 14", "tui::box", "line 15", "html::escape", "line 16", "web::head"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("legacy alias warnings missing %q: %s", want, joined)
		}
	}
}

func TestLegacyAliasCLIEndToEnd(t *testing.T) {
	if _, err := os.Stat("go.mod"); err != nil {
		t.Skip("cli end-to-end test requires repository root working directory")
	}
	workDir := t.TempDir()
	exe := filepath.Join(workDir, "za-test")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build za test binary: %v\n%s", err, out)
	}
	modContent := "define m()\n    println html_escape(\"<b>\")\nend\n"
	mainContent := "module \"./mod.mod\" as m\nnamespace html as h\nm::m()\nprintln h::html_escape(\"<b>\")\nprintln file_size(\"main.za\")\n"
	if err := os.WriteFile(filepath.Join(workDir, "mod.mod"), []byte(modContent), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "main.za"), []byte(mainContent), 0o644); err != nil {
		t.Fatal(err)
	}

	// -L must emit immediate stderr warnings for the main script, loaded module,
	// and reassigned category namespace.
	lintCmd := exec.Command(exe, "-c", "-L", "main.za")
	lintCmd.Dir = workDir
	var lintOut, lintErr bytes.Buffer
	lintCmd.Stdout = &lintOut
	lintCmd.Stderr = &lintErr
	if err := lintCmd.Run(); err != nil {
		t.Fatalf("-L run failed: %v\nstdout: %s\nstderr: %s", err, lintOut.String(), lintErr.String())
	}
	wantWarnings := []string{
		"main.za:4: warning: long standard-library name 'h::html_escape' has a shorter preferred alias; use 'h::escape' instead.",
		"main.za:5: warning: long standard-library name 'file_size' has a shorter preferred alias; use 'file::size' instead.",
		"mod.mod:2: warning: long standard-library name 'html_escape' has a shorter preferred alias; use 'html::escape' instead.",
	}
	for _, want := range wantWarnings {
		if !strings.Contains(lintErr.String(), want) {
			t.Fatalf("-L stderr missing %q\nfull stderr:\n%s", want, lintErr.String())
		}
	}
	if strings.Contains(lintOut.String(), "long standard-library name") {
		t.Fatalf("-L warnings should be on stderr, not stdout: %s", lintOut.String())
	}

	// -zz must include the same warnings in parse-timing JSON without requiring -L.
	zzCmd := exec.Command(exe, "-zz", "-f", "main.za")
	zzCmd.Dir = workDir
	var zzOut, zzErr bytes.Buffer
	zzCmd.Stdout = &zzOut
	zzCmd.Stderr = &zzErr
	if err := zzCmd.Run(); err != nil {
		t.Fatalf("-zz run failed: %v\nstdout: %s\nstderr: %s", err, zzOut.String(), zzErr.String())
	}
	var payload struct {
		Files []struct {
			Path     string   `json:"path"`
			Status   string   `json:"status"`
			Warnings []string `json:"warnings"`
		} `json:"files"`
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(zzOut.Bytes(), &payload); err != nil {
		t.Fatalf("decode -zz JSON: %v\nstdout: %s", err, zzOut.String())
	}
	if !payload.Success {
		t.Fatalf("-zz reported failure: %s", zzOut.String())
	}
	warningsByFile := map[string]string{}
	for _, file := range payload.Files {
		for _, warning := range file.Warnings {
			warningsByFile[filepath.Base(file.Path)] += warning + "\n"
		}
	}
	for file, substrs := range map[string][]string{
		"main.za": {"line 4: warning: long standard-library name 'h::html_escape'", "use 'h::escape' instead.", "line 5: warning: long standard-library name 'file_size'", "use 'file::size' instead."},
		"mod.mod": {"line 2: warning: long standard-library name 'html_escape'", "use 'html::escape' instead."},
	} {
		for _, want := range substrs {
			if !strings.Contains(warningsByFile[file], want) {
				t.Fatalf("-zz warnings for %s missing %q: %q", file, want, warningsByFile[file])
			}
		}
	}
	if strings.Contains(zzErr.String(), "long standard-library name") {
		t.Fatalf("-zz warnings should be in JSON, not stderr: %s", zzErr.String())
	}

	// Runtime registration-window and qualified native-symbol protection checks.
	writeScript := func(name, content string) {
		if err := os.WriteFile(filepath.Join(workDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	expectFailure := func(name, content, want string) {
		writeScript(name, content)
		cmd := exec.Command(exe, "-a", name)
		cmd.Dir = workDir
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatalf("%s: expected failure, output: %s", name, out)
		}
		if !strings.Contains(string(out), want) {
			t.Fatalf("%s: output missing %q\n%s", name, want, out)
		}
	}
	// A stdlib function call closes the registration window.
	expectFailure("late.za", "namespace math as m\nprintln abs(-2)\nnamespace string as str\n", "only allowed during top-level initialization")
	// Async task launch closes the registration window.
	expectFailure("async.za", "def job()\n    return 1\nend\nasync nil job()\nnamespace math as m\n", "only allowed during top-level initialization")
	// Reading module state closes the registration window.
	writeScript("wm.mod", "static counter int = 1\ndefine get()\n    return counter\nend\n")
	expectFailure("modstate.za", "module \"./wm.mod\" as wm\nuse +wm\nx = wm::counter\nnamespace wm as renamed\n", "only allowed during top-level initialization")
	// A std::, explicit category, or USE-chain category call also closes the
	// registration window, including optimized/direct dispatch paths.
	expectFailure("stdlate.za", "namespace math as m\nprintln std::abs(-2)\nnamespace string as str\n", "only allowed during top-level initialization")
	expectFailure("catlate.za", "namespace math as m\nprintln m::abs(-2)\nnamespace string as str\n", "only allowed during top-level initialization")
	expectFailure("uselate.za", "use +math\nprintln abs(-2)\nnamespace string as str\n", "only allowed during top-level initialization")
	// Category-qualified native constant/enum guards.
	expectFailure("constguard.za", "namespace math as m\nm::PI = 10\n", "const binding")
	expectFailure("enumguard.za", "namespace file as f\nf::FileMode.read = \"x\"\n", "enum member")
	expectFailure("unsetguard.za", "namespace math as m\nunset m::PI\n", "const binding")
	expectFailure("mutguard.za", "namespace math as m\nx = mut m::PI\n", "const binding")

	// Cached stdlib/category call targets must invalidate when the USE chain
	// or function definitions change.
	writeScript("cacheredef.za", "total = 0\nfor i = 1 to 4\n    total = total + len(html_escape(\"&\"))\nendfor\nprintln total\ndef html_escape(s)\n    return \"ZZ\"\nenddef\nprintln html_escape(\"&\")\n")
	cmd := exec.Command(exe, "-a", "cacheredef.za")
	cmd.Dir = workDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cacheredef.za failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "20") || !strings.Contains(string(out), "ZZ") {
		t.Fatalf("cacheredef.za output = %s, want both stdlib and shadowing user-function results", out)
	}
	writeScript("cachechain.za", "use +html\ntotal = 0\nfor i = 1 to 4\n    total = total + len(escape(\"&\"))\nendfor\nprintln total\nuse -html\nprintln escape(\"&\")\n")
	cmd = exec.Command(exe, "-a", "cachechain.za")
	cmd.Dir = workDir
	out, err = cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "20") || !strings.Contains(string(out), "uninitialised") {
		t.Fatalf("cachechain.za expected cached loop output then uninitialised failure, err=%v\n%s", err, out)
	}
}

func TestCategoryAliasReuseAndMutationGuards(t *testing.T) {
	buildStandardLib()
	if err := nativeStdConstantWriteError("math", "PI"); err == nil || !strings.Contains(err.Error(), "const binding") {
		t.Fatalf("math::PI const guard = %v, want rejection", err)
	}
	if err := nativeStdEnumWriteError("sum", "S3SumError"); err == nil || !strings.Contains(err.Error(), "enum") {
		t.Fatalf("sum::S3SumError enum guard = %v, want rejection", err)
	}
	if err := nativeStdEnumMemberWriteError("file", "FileMode", "read"); err == nil || !strings.Contains(err.Error(), "member") {
		t.Fatalf("file::FileMode.read member guard = %v, want rejection", err)
	}
	if err := nativeStdConstantWriteError("unknown_ns", "PI"); err != nil {
		t.Fatalf("unknown namespace should not trigger native guard: %v", err)
	}
	if !isNativeStdEnumKey("sum::S3SumError") {
		t.Fatal("category alias enum key should resolve dynamically")
	}

	if err := reassignNamespaceAlias("math", "m"); err != nil {
		t.Fatalf("reassign math as m: %v", err)
	}
	if activeStdCategory("m") == nil || activeStdCategory("m").functions["abs"] == nil {
		t.Fatal("m::abs should resolve to math")
	}
	if activeStdCategory("math") != nil {
		t.Fatal("released math public alias should not resolve")
	}
	if err := nativeStdConstantWriteError("m", "PI"); err == nil || !strings.Contains(err.Error(), "const binding") {
		t.Fatalf("m::PI const guard = %v, want rejection", err)
	}
	if err := reassignNamespaceAlias("string", "math"); err != nil {
		t.Fatalf("reuse released canonical alias math for string: %v", err)
	}
	if activeStdCategory("math") == nil || activeStdCategory("math").functions["upper"] == nil {
		t.Fatal("reused math alias should resolve to string")
	}
	if activeStdCategory("m") == nil || activeStdCategory("m").functions["abs"] == nil {
		t.Fatal("original math namespace should remain reachable via m")
	}
	if activeStdCategory("string") != nil {
		t.Fatal("released string canonical name should not resolve")
	}
	// Restore original public aliases: string -> string, math -> math.
	if err := reassignNamespaceAlias("math", "string"); err != nil {
		t.Fatalf("restore string alias: %v", err)
	}
	if err := reassignNamespaceAlias("m", "math"); err != nil {
		t.Fatalf("restore math alias: %v", err)
	}
	if activeStdCategory("math") == nil || activeStdCategory("string") == nil {
		t.Fatal("category aliases did not restore")
	}

	if err := reassignNamespaceAlias("sum", "sm"); err != nil {
		t.Fatalf("reassign sum as sm: %v", err)
	}
	if !isNativeStdEnumKey("sm::S3SumError") {
		t.Fatal("reassigned category enum alias should resolve to native enum")
	}
	if isNativeStdEnumKey("sum::S3SumError") {
		t.Fatal("released category enum alias should not resolve")
	}
	if err := nativeStdEnumWriteError("sm", "S3SumError"); err == nil {
		t.Fatal("reassigned category enum write guard should reject")
	}
	if err := reassignNamespaceAlias("sm", "sum"); err != nil {
		t.Fatalf("restore sum alias: %v", err)
	}
}

func TestNamespaceRegistrationWindow(t *testing.T) {
	buildStandardLib()
	p := &leparser{callRegistrant: ciMain}
	if !namespaceReassignAllowed(p, 0) {
		t.Fatal("main top-level should be in registration window")
	}
	p.callRegistrant = ciMod
	if !namespaceReassignAllowed(p, 0) {
		t.Fatal("module top-level should be in registration window")
	}
	p.callRegistrant = ciEval
	if namespaceReassignAllowed(p, 0) {
		t.Fatal("user/eval call should not be allowed to reassign namespaces")
	}
	p.callRegistrant = ciAsyn
	if namespaceReassignAllowed(p, 0) {
		t.Fatal("async call should not be allowed to reassign namespaces")
	}
	p.callRegistrant = ciMain
	closeNamespaceRegistrationWindow()
	if namespaceReassignAllowed(p, 0) {
		t.Fatal("closed registration window should reject reassignment")
	}
	resetNamespaceRegistrationWindow()
	if !namespaceReassignAllowed(p, 0) {
		t.Fatal("reset registration window should allow main top-level")
	}
}

func TestNamespaceAliasRaceWithNativeEnumMetadata(t *testing.T) {
	buildStandardLib()
	defer buildStandardLib()

	var wg sync.WaitGroup
	stop := make(chan struct{})
	writerDone := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(writerDone)
		for i := 0; i < 300; i++ {
			if err := reassignNamespaceAlias("sum", "sumrace"); err != nil {
				t.Errorf("reassign sum as sumrace: %v", err)
				return
			}
			if err := reassignNamespaceAlias("sumrace", "sum"); err != nil {
				t.Errorf("reassign sumrace as sum: %v", err)
				return
			}
		}
	}()
	for r := 0; r < 4; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-writerDone:
					return
				default:
				}
				_ = isNativeStdEnumKey("sum::S3SumError")
				_ = isNativeStdEnumKey("sumrace::S3SumError")
				_ = nativeStdEnumWriteError("sum", "S3SumError")
				_ = nativeStdEnumMemberWriteError("sum", "S3SumError", "ok")
				_ = enum_names("", "sum::S3SumError")
				_ = enum_names("", "sumrace::S3SumError")
				select {
				case <-stop:
					return
				default:
				}
			}
		}()
	}
	<-writerDone
	close(stop)
	wg.Wait()
	// Ensure the alias is restored even if the writer reported an error.
	_ = reassignNamespaceAlias("sumrace", "sum")
}

func TestCallSiteCacheAsyncRace(t *testing.T) {
	if _, err := os.Stat("go.mod"); err != nil {
		t.Skip("race end-to-end test requires repository root working directory")
	}
	workDir := t.TempDir()
	exe := filepath.Join(workDir, "za-race-test")
	if out, err := exec.Command("go", "build", "-race", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build race za test binary: %v\n%s", err, out)
	}
	script := "use +html\n" +
		"define leaf(s)\n" +
		"    return len(s) + 1\n" +
		"end\n" +
		"define helper(s)\n" +
		"    try\n" +
		"        return leaf(s)\n" +
		"    catch err\n" +
		"        return 0\n" +
		"    endtry\n" +
		"end\n" +
		"define worker(n)\n" +
		"    total = 0\n" +
		"    for i = 1 to n\n" +
		"        x = html_escape(\"<&>\")\n" +
		"        y = html::escape(\"a&b\")\n" +
		"        z = escape(\"x\")\n" +
		"        w = html::unescape(html::escape(\"a&b\"))\n" +
		"        total = total + helper(x) + len(y) + len(z) + len(w)\n" +
		"    endfor\n" +
		"    return total\n" +
		"end\n" +
		"h = map()\n" +
		"async h worker(300) \"w1\"\n" +
		"async h worker(300) \"w2\"\n" +
		"async h worker(300) \"w3\"\n" +
		"async h worker(300) \"w4\"\n" +
		"async_wait_startup(ref h)\n" +
		"use ^html\n" +
		"r = await(ref h, true)\n" +
		"println r[\"w1\"], \" \", r[\"w2\"], \" \", r[\"w3\"], \" \", r[\"w4\"]\n"
	if err := os.WriteFile(filepath.Join(workDir, "cache_race.za"), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-a", "cache_race.za")
	cmd.Dir = workDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cache race script failed: %v\n%s", err, out)
	}
	if strings.Contains(string(out), "DATA RACE") {
		t.Fatalf("race detector reported a call-site cache race:\n%s", out)
	}
	if strings.TrimSpace(string(out)) != "7500 7500 7500 7500" {
		t.Fatalf("cache race output = %q, want %q", strings.TrimSpace(string(out)), "7500 7500 7500 7500")
	}
}

func TestNestedTryMarkersAndMalformedExpressionHardening(t *testing.T) {
	if _, err := os.Stat("go.mod"); err != nil {
		t.Skip("interpreter regression test requires repository root working directory")
	}
	workDir := t.TempDir()
	exe := filepath.Join(workDir, "za-try-regression")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build za test binary: %v\n%s", err, out)
	}

	// A nested try inside an unexecuted else-if branch must not leak its
	// C_Try/C_Endtry markers into the parent function space and execute after
	// the enclosing try finishes.
	nested := "try\n" +
		"    q = false\n" +
		"    ev = map(.type \"key\")\n" +
		"    while not q\n" +
		"        try\n" +
		"            x = 1\n" +
		"        catch e\n" +
		"            x = 2\n" +
		"        endtry\n" +
		"        if ev != nil\n" +
		"            if ev[\"type\"] == \"key\"\n" +
		"                q = true\n" +
		"            else if ev[\"type\"] == \"activate\"\n" +
		"                out = \"\"\n" +
		"                try\n" +
		"                    println \"BAD TRY out=\", out\n" +
		"                catch err\n" +
		"                    println \"SAVE ERR \"\n" +
		"                endtry\n" +
		"            endif\n" +
		"        endif\n" +
		"    endwhile\n" +
		"    println \"after loop\"\n" +
		"catch outer\n" +
		"    println \"outer catch\"\n" +
		"endtry\n" +
		"println \"done\"\n"
	nestedPath := filepath.Join(workDir, "nested_try.za")
	if err := os.WriteFile(nestedPath, []byte(nested), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-a", nestedPath)
	cmd.Dir = workDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("nested try regression failed: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "after loop\ndone" {
		t.Fatalf("nested try output = %q, want %q", got, "after loop\ndone")
	}

	// Repeated malformed expressions inside try/catch must report errors
	// without segfaulting even in bounds-check-disabled builds.
	malformed := "n = 0\n" +
		"for i = 1 to 5\n" +
		"    try\n" +
		"        x = \"a\" +\n" +
		"            \"b\"\n" +
		"    catch e\n" +
		"        n = n + 1\n" +
		"    endtry\n" +
		"endfor\n" +
		"println \"caught=\", n\n"
	malformedPath := filepath.Join(workDir, "malformed.za")
	if err := os.WriteFile(malformedPath, []byte(malformed), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command(exe, "-a", malformedPath)
	cmd.Dir = workDir
	out, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("malformed expression regression failed: %v\n%s", err, out)
	}
	if strings.Contains(string(out), "fatal error:") || strings.Contains(string(out), "SIGSEGV") {
		t.Fatalf("malformed expression caused fatal crash:\n%s", out)
	}
	if got := strings.TrimSpace(string(out)); got != "caught=5" {
		t.Fatalf("malformed expression output = %q, want caught=5", got)
	}
}
