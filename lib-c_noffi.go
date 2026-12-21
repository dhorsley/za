//go:build noffi || (linux && !cgo) || (windows && !cgo)
// +build noffi linux,!cgo windows,!cgo

package main

import (
    "context"
    "fmt"
    "unsafe"
)

// LoadCLibrary - FFI disabled in this build
func LoadCLibrary(path string) (*CLibrary, error) {
    return nil, fmt.Errorf("C FFI disabled in this build (use CGO-enabled build for FFI support)")
}

// LoadCLibraryWithAlias - FFI disabled in this build
func LoadCLibraryWithAlias(path string, alias string) (*CLibrary, error) {
    return nil, fmt.Errorf("C FFI disabled in this build (use CGO-enabled build for FFI support)")
}

// DiscoverLibrarySymbols - FFI disabled in this build
func DiscoverLibrarySymbols(lib *CLibrary, libPath string) error {
    return fmt.Errorf("C FFI disabled in this build")
}

// DiscoverSymbolsWithAlias - FFI disabled in this build
func DiscoverSymbolsWithAlias(libPath string, alias string, existingLib *CLibrary) ([]*CSymbol, error) {
    return nil, fmt.Errorf("C FFI disabled in this build")
}

// callCFunctionPlatform - FFI disabled in this build
func callCFunctionPlatform(ctx context.Context, lib *CLibrary, functionName string, args []any) (any, []string) {
    return nil, []string{"[ERROR: C FFI disabled in this build]"}
}

// shouldProcessSymbol - FFI disabled in this build
func shouldProcessSymbol(name string) bool {
    return false
}

// CanResolveSymbol - FFI disabled in this build
func CanResolveSymbol(lib *CLibrary, name string) bool {
    return false
}

// createFunctionSymbolWithAlias - FFI disabled in this build
func createFunctionSymbolWithAlias(name string, alias string) *CSymbol {
    return nil
}

// createDataSymbolWithAlias - FFI disabled in this build
func createDataSymbolWithAlias(name string, alias string) *CSymbol {
    return nil
}

// FFI helper function stubs for noffi builds

func CNull() *CPointerValue {
    return NullPointer()
}

func CFopen(path, mode string) *CPointerValue {
    return NullPointer()
}

func CFclose(fp *CPointerValue) int {
    return -1
}

func CPtrIsNull(p *CPointerValue) bool {
    return true
}

func CAllocBytes(size int) *CPointerValue {
    return NullPointer()
}

func CAllocBytesUninit(size int) *CPointerValue {
    return NullPointer()
}

func CFreePtr(p *CPointerValue) {
    if p != nil {
        p.Ptr = nil
        p.AllocSize = 0
        p.Owned = false
    }
}

func CSetByte(p *CPointerValue, offset int, value byte) {
}

// CSetInt8 writes an int8 at an offset in a buffer (stub for noffi builds)
func CSetInt8(p *CPointerValue, offset int, value int8) {
}

func CSetUint16(p *CPointerValue, offset int, value uint16) {
}

func CSetInt16(p *CPointerValue, offset int, value int16) {
}

func CSetUint32(p *CPointerValue, offset int, value uint32) {
}

func CSetInt32(p *CPointerValue, offset int, value int32) {
}

func CSetUint64(p *CPointerValue, offset int, value uint64) {
}

func CSetInt64(p *CPointerValue, offset int, value int64) {
}

func CGetByte(p *CPointerValue, offset int) byte {
    return 0
}

// CGetInt8 reads an int8 at an offset in a buffer (stub for noffi builds)
func CGetInt8(p *CPointerValue, offset int) int8 {
    return 0
}

func CGetUint16(p *CPointerValue, offset int) uint16 {
    return 0
}

func CGetUint32(p *CPointerValue, offset int) uint32 {
    return 0
}

func CGetInt16(p *CPointerValue, offset int) int16 {
    return 0
}

func CGetInt32(p *CPointerValue, offset int) int32 {
    return 0
}

func CGetUint64(p *CPointerValue, offset int) uint64 {
    return 0
}

func CGetInt64(p *CPointerValue, offset int) int64 {
    return 0
}

func CGetByteAtAddr(addr int64, offset int) byte {
    return 0
}

func CGetUint16AtAddr(addr int64, offset int) uint16 {
    return 0
}

func CGetInt16AtAddr(addr int64, offset int) int16 {
    return 0
}

func CGetUint32AtAddr(addr int64, offset int) uint32 {
    return 0
}

func CGetInt32AtAddr(addr int64, offset int) int32 {
    return 0
}

func CGetUint64AtAddr(addr int64, offset int) uint64 {
    return 0
}

func CGetInt64AtAddr(addr int64, offset int) int64 {
    return 0
}

func CSetByteAtAddr(addr int64, offset int, value byte) {
}

func CSetUint16AtAddr(addr int64, offset int, value uint16) {
}

func CSetInt16AtAddr(addr int64, offset int, value int16) {
}

func CSetUint32AtAddr(addr int64, offset int, value uint32) {
}

func CSetInt32AtAddr(addr int64, offset int, value int32) {
}

func CSetUint64AtAddr(addr int64, offset int, value uint64) {
}

func CSetInt64AtAddr(addr int64, offset int, value int64) {
}

func CGetFloat(p *CPointerValue, offset int) float64 {
	return 0.0
}

func CSetFloat(p *CPointerValue, offset int, value float64) {
}

func CGetFloat32(p *CPointerValue, offset int) float32 {
	return 0.0
}

func CSetFloat32(p *CPointerValue, offset int, value float32) {
}

func CGetDouble(p *CPointerValue, offset int) float64 {
	return 0.0
}

func CSetDouble(p *CPointerValue, offset int, value float64) {
}

func CGetFloatAtAddr(addr int64, offset int) float64 {
	return 0.0
}

func CSetFloatAtAddr(addr int64, offset int, value float64) {
}

func CGetFloat32AtAddr(addr int64, offset int) float32 {
	return 0.0
}

func CSetFloat32AtAddr(addr int64, offset int, value float32) {
}

func CGetDoubleAtAddr(addr int64, offset int) float64 {
	return 0.0
}

func CSetDoubleAtAddr(addr int64, offset int, value float64) {
}

func CGetDataSymbol(libName, symbolName string) (any, error) {
    return nil, fmt.Errorf("FFI disabled in this build")
}

// ============================================================================
// STRUCT/UNION MARSHALING STUBS
// ============================================================================

// unmarshalUnion - FFI disabled in this build
func unmarshalUnion(ptr unsafe.Pointer, unionDef *CLibraryStruct) (map[string]any, error) {
    return nil, fmt.Errorf("C FFI disabled in this build (struct/union unmarshaling not available)")
}

// UnmarshalStructFromC - FFI disabled in this build
func UnmarshalStructFromC(cPtr unsafe.Pointer, structDef *CLibraryStruct, zaStructName string) (any, error) {
    return nil, fmt.Errorf("C FFI disabled in this build (struct/union unmarshaling not available)")
}

// CSetString - FFI disabled in this build
func CSetString(ptr *CPointerValue, s string) error {
    return fmt.Errorf("C FFI disabled in this build (c_set_string not available)")
}

// CNewString - FFI disabled in this build
func CNewString(s string) *CPointerValue {
    return NullPointer()
}

// CPtrToString - FFI disabled in this build
func CPtrToString(ptr *CPointerValue) (string, error) {
    return "", fmt.Errorf("C FFI disabled in this build (c_ptr_to_string not available)")
}

// wcharSize - Platform-detected wchar_t size (unavailable in noffi builds)
var wcharSize uintptr = 0

// getActiveCallbackCount - stub for noffi builds (FFI callbacks not available)
func getActiveCallbackCount() int { return 0 }
