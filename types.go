package main

//
// TYPES
//

import (
	"reflect"
	"sync"
	"unsafe"
)

// this type is for holding a complete line from statement to EOL/Semicolon
type Phrase struct {
	Tokens     []Token // each token found
	SourceLine int16
	TokenCount int16           // number of tokens generated for this phrase
	bc         *phraseBytecode // cached bytecode for expressions (nil for statements or if not compiled)
}

type phraseBytecode struct {
	code       []Instr
	pool       []any
	compiled   bool
	fallback   bool
	isAssign   bool
	assignPos  int
	vmAssigned bool
}

type OpCode uint8

const (
	OpLoadConstInt OpCode = iota
	OpLoadConstFloat
	OpLoadConstString
	OpLoadConstBool
	OpLoadLocal
	OpLoadGlobal
	OpLoadIdent
	OpStoreLocal
	OpPop
	OpDup
	OpAddInt
	OpAddFloat
	OpAddString
	OpAddGeneric
	OpSubInt
	OpSubFloat
	OpSubGeneric
	OpMulInt
	OpMulFloat
	OpMulGeneric
	OpDivInt
	OpDivFloat
	OpDivGeneric
	OpModInt
	OpModFloat
	OpModGeneric
	OpEqInt
	OpEqFloat
	OpEqString
	OpEqGeneric
	OpLtInt
	OpLtFloat
	OpLtGeneric
	OpLeInt
	OpLeFloat
	OpLeGeneric
	OpGtInt
	OpGtFloat
	OpGtGeneric
	OpGeInt
	OpGeFloat
	OpGeGeneric
	OpNeInt
	OpNeFloat
	OpNeString
	OpNeGeneric
	OpNot
	OpNegInt
	OpNegFloat
	OpNegGeneric
	OpPowInt
	OpPowFloat
	OpPowGeneric
	OpRange
	OpIn
	OpBitAnd
	OpBitOr
	OpBitXor
	OpLShift
	OpRShift
	OpStrLower
	OpStrUpper
	OpStrTrim
	OpStrTrimLeft
	OpStrTrimRight
	OpIndexGet
	OpArrayNew
	OpMapNew
	OpCallStd
	OpCallUser
	OpJumpIfFalse
	OpJump
	OpLoadConstSmallInt
	OpLoadNil
	OpLand
	OpLor
	OpToBool
	OpLorResult
	OpAddFloat32
	OpSubFloat32
	OpMulFloat32
	OpDivFloat32
	OpModFloat32
	OpNegFloat32
	OpPowFloat32
	OpEnd
)

type Instr struct {
	Op   OpCode
	Arg1 uint16
	Arg2 uint16
}

type BaseCode struct {
	Original string // entire string, unmodified for spaces
	borcmd   string // issued command if SYM_BOR present
}

func (p BaseCode) String() string {
	return p.Original
}

type bc_block struct {
	Block    []byte
	compiled bool
}

// debugger stuff:
type Debugger struct {
	breakpoints   map[uint64]string
	stepMode      bool
	nextMode      bool
	nextCallDepth int
	watchList     []string
	lock          sync.RWMutex
	activeRepl    bool
	paused        bool
	listContext   int
}

type fa_s struct { // function args struct
	module         int
	args           []string
	argTypes       []string // "" = any/untyped, non-empty = type constraint
	defaults       []any
	hasDefault     []bool
	returnTypes    []string // "" = any/untyped, non-empty = type constraint
	hasReturnTypes bool
}

// ExpressionFunction can be called from within expressions.
type ExpressionFunction = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (any, error)

// za variable
type Variable struct {
	IName         string
	IValue        any
	Kind_override string
	IKind         uint8
	ITyped        bool
	declared      bool
	readonly      bool
}

type tokenCallKind uint8

const (
	tokenCallCategory tokenCallKind = iota + 1
	tokenCallStdlib
)

// tokenCallCache memoizes a resolved function call in parser-local call-site
// cache slots. It is validated against symbolGeneration so namespace aliases,
// USE-chain changes, tags, structs, function definitions, and C declarations
// invalidate it. Stdlib entries also carry the resolving module namespace.
type tokenCallCache struct {
	gen        uint64
	sourceName string
	callName   string
	namespace  string
	kind       tokenCallKind
	fn         ExpressionFunction
	skipCMatch bool
}

// holds a Token which forms part of a Phrase.
type Token struct {
	tokType          int64 // token type from list in constants.go
	bindpos          uint64
	tokText          string // the content of the token
	tokVal           any    // raw value storage
	la_else_distance int16  // look ahead markers
	la_end_distance  int16
	subtype          uint8 // sub type of identifiers
	bound            bool
	la_done          bool
	la_has_else      bool
}

func (t Token) String() string {
	if t.tokType == StringLiteral {
		return sf("\"%s\"", Strip(t.tokText))
	}
	return t.tokText
}

// holds the details of a function call.
type call_s struct {
	caller     uint32 // the thing which made the call
	base       uint32 // the original functionspace location of the source
	retvals    any    // returned values from the call
	fs         string // the text name of the calling party
	gcShyness  uint32 // how many turns of the allocator before final disposal
	prepared   bool   // some fields pre-filled by caller
	gc         bool   // marked by Call() when disposable
	disposable bool
	filename   string // source file name
	callLine   int32  // atomic: source line number where this call was made
	isTryBlock bool   // true if this function space is a try block
	// Exception state - async-safe per-call exception context
	activeException          unsafe.Pointer // atomic pointer to exceptionInfo - current exception in this call context
	currentCatchMatched      int32          // atomic: 1 if current exception was caught, 0 if not
	defaultExceptionCategory any            // default exception category from try throws clause (can be string or enum value)
	// sourceBase holds the original functionspace index where the bytecode was parsed,
	// used to look up fnTypeHints at the correct parse-time index.
	sourceBase   uint32
	parentBindFS uint32          // MODE_TRY: parent call slot whose bindings are inherited
	namespace    string          // optional call-local module namespace override
	tryCache     *tryCacheHolder // shared parser try-source cache for nested try calls
	active       bool            // true while owned by a live call/consumer; prevents slot reuse
}

func (cs call_s) String() string {
	return sf("~{ fs %v - caller %v }~", cs.fs, cs.caller)
}

type Funcdef struct {
	name   string
	module string
	fs     uint32
	parent string // "" or namespace::structname of owner
	// add extra fields here later. could maybe move fargs in
}

// chainInfo : used for passing debug info to error functions
type chainInfo struct {
	loc        uint32
	name       string
	line       int16
	filename   string
	registrant uint8
	// Enhanced error handling: argument capture (only populated when enhancedErrorsEnabled)
	argNames       []string
	argValues      []any
	namespace      string // Add namespace for enhanced stack traces
	calledFunction string // Name of the function that was called
}

// holds mappings for feature->category in the standard library.
type Feature struct {
	version  int    // for standard library and REQUIRE statement support.
	category string // for stdlib funcs() output splitting
}

// holds internal state for the CASE command
type caseCarton struct {
	endLine   int16 // where is the endcase, so that we can break or skip to it
	performed bool  // set to true by the matching clause
	dodefault bool  // set false when another clause has been active
	value     any   // the value should only ever be a string, int or float. IN only works with numbers.

	// enum exhaustiveness tracking
	isExhaustive   bool     // true if "full" modifier was used
	enumName       string   // full enum name (namespace::EnumName)
	coveredMembers []string // members covered by IS clauses
}

// holds an expression to be evaluated and its result
type ExpressionCarton struct {
	assignVar string // name of var to assign to
	text      string // total expression
	result    any    // result of evaluation
	errVal    error
	assignPos int
	assign    bool // is this an assignment expression
	evalError bool // did the evaluation succeed
}

// struct for enum members
type enum_s struct {
	members   map[string]any
	ordered   []string
	namespace string
}

// struct for loop internals
type s_loop struct {
	loopVar           string           // name of counter
	loopVarBinding    uint64           // name binding lookup from loop name token
	keyVar            string           // index/key name in loop - saves recalc on every iteration
	counter           int              // current position in loop
	condEnd           int              // terminating position value
	repeatActionStep  int              // size of repeatAction
	forEndPos         int16            // ENDFOR location (statement number in functionspace)
	repeatFrom        int16            // line number to restart block from
	optNoUse          uint8            // for deciding if the local variable should reflect the loop counter
	loopType          uint8            // C_For, C_Foreach, C_While
	itType            string           // optional type/struct name from FOREACH
	whileContinueAt   int16            // if loop is WHILE, where is it's ENDWHILE
	repeatAction      uint8            // enum: ACT_NONE, ACT_INC, ACT_DEC
	repeatCustom      bool             // FOR loop with custom conditions
	iterOverMap       *reflect.MapIter // stored iterator
	iterOverArray     any              // stored value to iterate over from start expression
	repeatCond        []Token          // tested with wrappedEval() // used by while + custom for conditions
	repeatAmendment   []Token          // used by custom FOR conditions
	repeatCondBC      *phraseBytecode  // compiled bytecode for repeatCond (nil if not compiled)
	repeatAmendmentBC *phraseBytecode  // compiled bytecode for repeatAmendment (nil if not compiled)
}

// struct to support pseudo-windows in console
type Pane struct {
	//  bg       string // currently unused, background colour
	//  fg       string // currently unused, foreground colour
	col, row int    // top-left location in console
	w, h     int    // width and height
	boxed    string // border type
	title    string // window title
}

// stdlib types...

type dirent struct {
	Name   string
	Path   string // relative or absolute path
	Depth  int    // recursion depth
	Size   int64
	Mode   int // from uint32
	Mtime  int64
	Is_dir bool
}

type token_result struct {
	Tokens []string
	Types  []string
}

type zainfo struct {
	Version string
	Name    string
	Build   string
}

type alloc_info struct {
	Id   int
	Name string
	Size int
}

type web_info struct {
	Result string
	Code   int
}

// Enhanced error handling structures
type EnhancedExpectArgsError struct {
	OriginalError error
	FunctionName  string
	Args          []any
	Variants      int
	Types         []string
}

func (e *EnhancedExpectArgsError) Error() string {
	return e.OriginalError.Error()
}

func (e *EnhancedExpectArgsError) Unwrap() error {
	return e.OriginalError
}

// ErrorLocation represents the source location of an error
type ErrorLocation struct {
	File     string
	Line     int
	Function string
	Module   string
}

// ErrorContext holds all error information for custom error handlers
type ErrorContext struct {
	Message        string
	SourceLocation ErrorLocation
	EnhancedError  *EnhancedExpectArgsError
	Parser         *leparser
	EvalFS         uint32
	// Additional fields for compatibility with existing code
	SourceLine     int16
	FunctionName   string
	ModuleName     string
	SourceLines    []string
	CallChain      []map[string]any
	CallStack      []string
	LocalVars      map[string]any
	GlobalVars     map[string]any
	InErrorHandler bool
	CurrentErrorID string
}

// Try block metadata for exception handling
type tryBlockInfo struct {
	functionSpace uint32  // function space ID where try block code is stored
	startLine     int16   // source line where try block starts (for error reporting)
	endLine       int16   // source line where try block ends (for error reporting)
	category      string  // the "category" from throws "category"
	parentFS      uint32  // the function space that contains this try block
	nestLevel     int     // nesting level for nested try blocks
	tryArguments  []Token // arguments from try statement (e.g., throws "category")
	catchBlocks   []catchBlockInfo
	finallyBlock  *finallyBlockInfo

	// Enhanced nested context fields
	parentTryBlockID int      // ID of parent try block (-1 if none)
	tryBlockID       int      // Unique ID for this try block
	executionPath    []uint32 // Call chain when this try block was created
	relativePC       int16    // PC position relative to parent function
	childTryBlocks   []int    // IDs of nested try blocks

}

type catchBlockInfo struct {
	pattern string // "category", "contains:text", or "" for catch-all
	varName string // variable name for caught exception
}

type finallyBlockInfo struct {
	// Finally block info - execution handled by try block function space
}

// Global variables for enhanced error handling
var emergencyMemoryReserve *[]byte
var enhancedErrorsEnabled bool = false

var globalErrorContext ErrorContext

// Exception state variables for exception flow control
type exceptionInfo struct {
	category   any // Can be string or integer (for enum values)
	message    string
	line       int
	function   string
	fs         uint32
	stackTrace []stackFrame   // Automated stack trace
	source     string         // Error source ("evaluator", "try_operator", "external", etc.)
	previous   *exceptionInfo // Previous exception when rethrowing in catch (causes chain)
}

// Global exception variables removed - now using per-call state in call_s struct

// ExceptionThrow type to distinguish exception throws from regular panics
type ExceptionThrow struct {
	Category any    // Exception category (string or enum value)
	Message  string // Exception message
}

func (e ExceptionThrow) Error() string {
	return e.Message
}

// Global error style state
var (
	errorStyleMode int          = ERROR_STYLE_PANIC // Default to standard panic/recover
	errorStyleLock sync.RWMutex                     // Race protection for error style changes
)

// MutableArg wraps an argument that needs post-call unmarshaling
// When the FFI layer sees this type, it knows to unmarshal the result back
type MutableArg struct {
	Value           any             // The actual argument value (e.g., map[string]any for structs)
	Binding         uint64          // Variable binding position in ident array
	IdentPtr        *[]Variable     // Pointer to identifier array for updating
	IsGlobal        bool            // Whether this references a global variable
	CPtr            unsafe.Pointer  // C memory pointer (set during marshaling)
	StructDef       *CLibraryStruct // Struct definition (set during marshaling)
	ArrayLen        int             // Array length for mutable arrays
	ArrayElemType   string          // Element type: "int", "float64", etc.
	IsAutoAllocated bool            // Whether memory was auto-allocated for koutparam
}
