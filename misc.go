package main

import (
    "context"
    "fmt"
    "io/fs"
    "log"
    "os"
    "path/filepath"
    "reflect"
    "regexp"
    "runtime"
    "sort"
    "strings"
    str "strings"
    "sync"
    "sync/atomic"
)

// Global variable to hold current error context for library functions
var currentErrorContext *ErrorContext

func startupOptions() {
    shelltype, _ := gvget("@shelltype")
    if shelltype == "bash" {
        Copper("shopt -s expand_aliases", true)
        Copper("set -o pipefail", true)
    }
    if shelltype == "bash" || shelltype == "ash" {
        if MW != -1 {
            if runtime.GOOS == "freebsd" {
                Copper(sf(`alias ls="COLUMNS=%d ls -C"`, MW), true)
            } else {
                Copper(sf(`alias ls="ls -x -w %d"`, MW), true)
            }
        }
    }

}

type parent_and_file struct {
    Parent   string
    Depth    int
    DirEntry fs.DirEntry
}

func dirplus(path string, depth int) (flist []parent_and_file) {
    if depth < 0 {
        return
    }
    sep := "/"
    if runtime.GOOS == "windows" {
        sep = "\\"
    }
    files, err := os.ReadDir(path)
    if err != nil {
        return
    }
    for _, v := range files {
        // pf("  on path %v : cf -> %v\n",path,v.Name())
        f, err := os.Stat(path + sep + v.Name())
        if err == nil {
            flist = append(flist, parent_and_file{Parent: path, Depth: depth, DirEntry: v})
            if f.IsDir() {
                flist = append(flist, dirplus(path+sep+v.Name(), depth-1)...)
            }
        }
    }
    // pf("dp->returning list of %+v\n",flist)
    return flist
}

func dir(filter string) []dirent {

    cdir, _ := gvget("@cwd")
    f, err := os.Open(cdir.(string))
    if err != nil {
        return []dirent{}
    }
    files, err := f.Readdir(-1)
    f.Close()
    if err != nil {
        return []dirent{}
    }

    re := regexp.MustCompile(filter)

    var dl []dirent
    for _, file := range files {
        // if match, _ := regexp.MatchString(filter, file.Name()); !match { continue }
        if !re.MatchString(file.Name()) {
            continue
        }
        var fs dirent
        fs.Name = file.Name()
        fs.Size = file.Size()
        fs.Mode = int(file.Mode())
        fs.Mtime = file.ModTime().Unix()
        fs.Is_dir = file.IsDir()
        dl = append(dl, fs)
    }
    return dl

}

// does file exist?
func fexists(fp string) bool {
    f, err := os.Stat(fp)
    if err == nil {
        return f.Mode().IsRegular()
    }
    return false
}

func getReportFunctionName(ifs uint32, full bool) string {
    nl, _ := numlookup.lmget(ifs)
    if !full && str.IndexByte(nl, '@') > -1 {
        nl = nl[:str.IndexByte(nl, '@')]
    }
    return nl
}

func showCallChain(base string) {

    // show chain
    evalChainTotal := 0
    pf("[#CTE][#5]")
    calllock.RLock()
    for k, v := range errorChain {
        if k == 0 {
            continue
        }
        if v.registrant == ciEval {
            evalChainTotal++
        }
        if evalChainTotal > 5 {
            pf("-> ABORTED EVALUATION CHAIN (>5) ")
            break
        }
        v.name = getReportFunctionName(v.loc, false)
        // pf("-> %s (%d) (%s) ",v.name,v.line,lookupChainName(v.registrant))
        pf("-> %s(#%d) ", v.name, v.line)
    }
    calllock.RUnlock()
    pf("-> [#6]" + base + "[#-]\n[#CTE]")

}

func lookupChainName(n uint8) string {
    //  ciTrap ciCall ciEval ciMod ciAsyn ciRepl ciRhsb ciLnet ciMain ciErr
    return [10]string{"0-Trap Handler", "1-Call", "2-Evaluator",
        "3-Module Definition", "4-Async Handler", "5-Interactive Mode",
        "6-UDF Builder", "7-Net Library", "8-Main Function", "9-Error Handling"}[n]
}

// extractUnknownWordFromError parses error messages to find the unknown word
func extractUnknownWordFromError(errorMsg string) string {
    // Pattern 1: "Unknown statement 'word'" or similar
    if str.Contains(errorMsg, "Unknown statement") {
        start := str.Index(errorMsg, "'")
        if start != -1 {
            end := str.Index(errorMsg[start+1:], "'")
            if end != -1 {
                return errorMsg[start+1 : start+1+end]
            }
        }
    }

    // Pattern 2: "'word' is uninitialised." - potential keyword typos
    if str.Contains(errorMsg, "is uninitialised") {
        start := str.Index(errorMsg, "'")
        if start != -1 {
            end := str.Index(errorMsg[start+1:], "'")
            if end != -1 {
                return errorMsg[start+1 : start+1+end]
            }
        }
    }

    // Add more patterns as needed for different error types
    return ""
}

// Global flag to prevent recursion in suggestion system
var inSuggestionProcessing = false

func suggestFunction(unknownWord string) string {
    if len(unknownWord) < 4 {
        return "" // Skip short user inputs
    }

    // Safety check to prevent recursion in suggestion processing
    if inSuggestionProcessing {
        return "" // Don't suggest while already processing suggestions
    }
    inSuggestionProcessing = true
    defer func() { inSuggestionProcessing = false }()

    bestMatch := ""
    minDistance := 3 // Maximum useful distance

    // Check stdlib functions first
    for funcName := range slhelp {
        distance := calculateLevenshteinDistance(
            str.ToLower(unknownWord),
            str.ToLower(funcName))

        if distance <= 2 && distance < minDistance {
            minDistance = distance
            bestMatch = funcName
        }
    }

    // Check user-defined functions from numlookup
    // These are stored as "namespace::function_name", we want just the function name

    numlookup.m.Range(func(key, value interface{}) bool {
        // Check if the value is a usable string type
        fullName, ok := value.(string)
        if !ok {
            return true // continue iteration if not a string
        }

        // Skip if it doesn't contain namespace separator
        if !str.Contains(fullName, "::") {
            return true // continue iteration
        }

        // Extract function name part (after "::")
        parts := str.Split(fullName, "::")
        if len(parts) < 2 {
            return true // continue iteration
        }

        funcName := parts[len(parts)-1] // Get the last part (function name)

        // Skip if it's a generated function (contains "@")
        if str.Contains(funcName, "@") {
            return true // continue iteration
        }

        distance := calculateLevenshteinDistance(
            str.ToLower(unknownWord),
            str.ToLower(funcName))

        if distance <= 2 && distance < minDistance {
            minDistance = distance
            bestMatch = funcName
        }

        return true // continue iteration
    })

    if bestMatch != "" {
        return fmt.Sprintf(" [#6]Did you mean '%s()'?[#-]", bestMatch)
    }

    return ""
}

func suggestKeyword(unknownWord string) string {
    if len(unknownWord) < 4 {
        return "" // Skip short user inputs
    }

    // First try keywords
    bestMatch := ""
    minDistance := 3 // Maximum useful distance

    for _, keyword := range completions {
        distance := calculateLevenshteinDistance(
            str.ToLower(unknownWord),
            str.ToLower(keyword))

        if distance <= 2 && distance < minDistance {
            minDistance = distance
            bestMatch = keyword
        }
    }

    if bestMatch != "" {
        return fmt.Sprintf(" [#6]Did you mean '%s'?[#-]", str.ToLower(bestMatch))
    }

    // If no keyword match found, try functions
    return "" // suggestFunction(unknownWord)
}

func suggestVariable(unknownWord string, parser *leparser) string {
    if len(unknownWord) < 3 {
        return "" // Allow shorter names for variables than functions
    }

    // Safety check to prevent recursion in suggestion processing
    if inSuggestionProcessing {
        return ""
    }
    inSuggestionProcessing = true
    defer func() { inSuggestionProcessing = false }()

    var localMatches []string
    var globalMatches []string
    minDistance := 3

    // Check local variables
    if parser.ident != nil {
        for _, v := range *parser.ident {
            if v.declared && v.IName != "" {
                distance := calculateLevenshteinDistance(
                    str.ToLower(unknownWord),
                    str.ToLower(v.IName))

                if distance <= 2 && distance < minDistance {
                    minDistance = distance
                    localMatches = []string{v.IName}
                } else if distance <= 2 && distance == minDistance {
                    localMatches = append(localMatches, v.IName)
                }
            }
        }
    }

    // Check global variables
    if mident != nil {
        for _, v := range mident {
            if v.declared && v.IName != "" {
                distance := calculateLevenshteinDistance(
                    str.ToLower(unknownWord),
                    str.ToLower(v.IName))

                if distance <= 2 && distance < minDistance {
                    minDistance = distance
                    globalMatches = []string{v.IName}
                    // Don't reset localMatches - we want both if same distance
                } else if distance <= 2 && distance == minDistance {
                    globalMatches = append(globalMatches, v.IName)
                }
            }
        }
    }

    return formatVariableSuggestions(localMatches, globalMatches)
}

func formatVariableSuggestions(localMatches, globalMatches []string) string {
    totalLocal := len(localMatches)
    totalGlobal := len(globalMatches)

    if totalLocal == 0 && totalGlobal == 0 {
        return ""
    }

    var suggestions []string

    // Add local suggestions (prioritized)
    if totalLocal > 0 {
        if totalLocal == 1 {
            suggestions = append(suggestions, fmt.Sprintf("'%s' (local)", localMatches[0]))
        } else if totalLocal == 2 {
            suggestions = append(suggestions, fmt.Sprintf("'%s' or '%s' (local)", localMatches[0], localMatches[1]))
        } else {
            suggestions = append(suggestions, fmt.Sprintf("'%s', '%s', or %d other local variables", localMatches[0], localMatches[1], totalLocal-2))
        }
    }

    // Add global suggestions
    if totalGlobal > 0 {
        if totalGlobal == 1 {
            suggestions = append(suggestions, fmt.Sprintf("'@%s' (global)", globalMatches[0]))
        } else if totalGlobal == 2 {
            suggestions = append(suggestions, fmt.Sprintf("'@%s' or '@%s' (global)", globalMatches[0], globalMatches[1]))
        } else {
            suggestions = append(suggestions, fmt.Sprintf("'@%s', '@%s', or %d other global variables", globalMatches[0], globalMatches[1], totalGlobal-2))
        }
    }

    // Combine suggestions
    if len(suggestions) == 1 {
        return fmt.Sprintf(" [#6]Did you mean %s?[#-]", suggestions[0])
    } else {
        return fmt.Sprintf(" [#6]Did you mean %s or %s?[#-]", suggestions[0], suggestions[1])
    }
}

func (parser *leparser) report(line int16, s string) {

    // Log error to file if error logging is enabled
    if errorLoggingEnabled {
        logError(line, s, parser)
        // Continue with console output if not in quiet mode
    }

    // Simple error ID tracking to allow re-entry from error handler itself
    //currentErrorID := fmt.Sprintf("%p-%d", parser, line) // Unique ID based on parser + line

    /*
       // Check for attempted re-entry to error handler
       if enhancedErrorsEnabled && globalErrorContext.InErrorHandler {
           if globalErrorContext.CurrentErrorID != currentErrorID {
               return
           } else {
               // Allow re-entry from same error handler (recursive call)
               globalErrorContext.InErrorHandler = false // Temporarily allow processing
           }
       }
    */

    /*
       // Check if enhanced error handling is enabled and we're not already in an error handler
       if enhancedErrorsEnabled && !globalErrorContext.InErrorHandler {
           globalErrorContext.CurrentErrorID = currentErrorID
           globalErrorContext.InErrorHandler = true

           // Create a synthetic error and use enhanced error handling
           err := errors.New(strings.TrimSpace(s))
           currentCallArgs := make(map[string]any)
           currentFunctionName := "main"

           // Use enhanced error handler
           showEnhancedErrorWithCallArgs(parser, line, err, parser.fs, currentCallArgs, currentFunctionName)
           return
       }
    */

    // Original report() logic for standard error handling
    baseId := parser.fs
    if parser.fs == 2 {
        baseId = 1
    } else {
        funcName := getReportFunctionName(parser.fs, false)
        baseId, _ = fnlookup.lmget(funcName)
    }
    if execMode {
        // pf("\nexecMode : switched fs from %d to %d\n", baseId, execFs)
        baseId = execFs
    }
    baseName, _ := numlookup.lmget(baseId) //      -> name of base func

    var line_content string
    if len(functionspaces[baseId]) > 0 {
        if baseId != 0 {
            line_content = basecode[baseId][parser.pc].Original
        } else {
            line_content = "Interactive Mode"
        }
    }

    moduleName := "main"
    for _, fun := range funcmap {
        if fun.fs == baseId && fun.name == baseName {
            moduleName = fun.module
            break
        }
    }

    var submsg string
    if interactive {
        submsg = "[#7]Error (interactive) : "
    } else {
        if line < 0 {
            submsg = sf("[#7]Error in %+v/%s (line unknown) : ", moduleName, baseName)
        } else {
            submsg = sf("[#7]Error in %+v/%s (line #%d) : ", moduleName, baseName, line+1)
        }
    }

    var msg string
    if !permit_exitquiet {
        msg = sparkle("[#bred]\n[#CTE]"+submsg) +
            line_content + "\n" +
            sparkle("[##][#-][#CTE]") +
            sparkle(sf("%s\n", s)) +
            sparkle("[#CTE]")
    } else {
        msg = sparkle(sf("%s\n", s)) + sparkle("[#CTE]")
    }

    fmt.Print(msg)

    msgna := Strip(msg)
    if interactive {
        chpos := 0
        c := col
        for ; chpos < len(msgna); c++ {
            if c%MW == 0 {
                row++
                c = 0
            }
            if msgna[chpos] == '\n' {
                row++
                c = 0
            }
            chpos++
        }
    }

    if !interactive && !permit_exitquiet {
        showCallChain(baseName)
        pf("\n[#CTE]")
    }

}

func appendToTestReport(test_output_file string, ifs uint32, pos int16, s string) {

	s = sparkle(s) + "\n"

	f, err := os.OpenFile(test_output_file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0640)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := f.Write([]byte(s)); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}

}

// appendToTestReportRaw writes a plain string (no sparkle/ANSI) to the test output
// file, or to stderr if tapToStderr is set. Used for TAP 13 output.
func appendToTestReportRaw(test_output_file string, s string) {

	s = s + "\n"

	if tapToStderr {
		os.Stderr.Write([]byte(s))
		return
	}

	f, err := os.OpenFile(test_output_file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0640)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := f.Write([]byte(s)); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}

}

// I'm so lazy... snippet below for calculating byte size of interface
// DmitriyVTitov @ https://github.com/DmitriyVTitov/size/blob/master/size.go

func Of(v any) int {
    cache := make(map[uintptr]bool) // cache with every visited Pointer for recursion detection
    return sizeOf(reflect.Indirect(reflect.ValueOf(v)), cache)
}

func sizeOf(v reflect.Value, cache map[uintptr]bool) int {

    switch v.Kind() {

    case reflect.Array:
        fallthrough
    case reflect.Slice:
        // return 0 if this node has been visited already (infinite recursion)
        if v.Kind() != reflect.Array && cache[v.Pointer()] {
            return 0
        }
        if v.Kind() != reflect.Array {
            cache[v.Pointer()] = true
        }
        sum := 0
        for i := 0; i < v.Len(); i++ {
            s := sizeOf(v.Index(i), cache)
            if s < 0 {
                return -1
            }
            sum += s
        }
        return sum + int(v.Type().Size())

    case reflect.Struct:
        sum := 0
        for i, n := 0, v.NumField(); i < n; i++ {
            s := sizeOf(v.Field(i), cache)
            if s < 0 {
                return -1
            }
            sum += s
        }
        return sum

    case reflect.String:
        return len(v.String()) + int(v.Type().Size())

    case reflect.Ptr:
        // return Ptr size if this node has been visited already (infinite recursion)
        if cache[v.Pointer()] {
            return int(v.Type().Size())
        }
        cache[v.Pointer()] = true
        if v.IsNil() {
            return int(reflect.New(v.Type()).Type().Size())
        }
        s := sizeOf(reflect.Indirect(v), cache)
        if s < 0 {
            return -1
        }
        return s + int(v.Type().Size())

    case reflect.Bool,
        reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
        reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
        reflect.Int,
        reflect.Chan,
        reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
        return int(v.Type().Size())

    case reflect.Map:
        // return 0 if this node has been visited already (infinite recursion)
        if cache[v.Pointer()] {
            return 0
        }
        cache[v.Pointer()] = true
        sum := 0
        keys := v.MapKeys()
        for i := range keys {
            val := v.MapIndex(keys[i])
            // calculate size of key and value separately
            sv := sizeOf(val, cache)
            if sv < 0 {
                return -1
            }
            sum += sv
            sk := sizeOf(keys[i], cache)
            if sk < 0 {
                return -1
            }
            sum += sk
        }
        return sum + int(v.Type().Size())

    case reflect.Interface:
        return sizeOf(v.Elem(), cache) + int(v.Type().Size())
    }

    return -1
}

func version() {
    v, _ := gvget("@ct_info")
    add := ""
    if v.(string) != "glibc" {
        add = v.(string) + ", "
    }
    la, _ := gvget("@language")
    ve, _ := gvget("@version")
    cd, _ := gvget("@creation_date")
    pf("[#6][#bold]%s version %s[#boff][#-]\n", la, ve)
    pf("[#1]Last build:[#-] %s%s\n", add, cd)
}

func help_commands(ns string) {
    commands(ns)
}

func help_colour(ns string) {

    colourpage := `
Some of the codes are demonstrated below. They can be activated by placing the
code inside [# and ] in output strings.

bdefault    / bd   Return background to default colour.
[#fgray][#b0]bblack[#-]   / b0   Set background colour to black.
[#fgray][#b1]bblue[#-]    / b1   Set background colour to blue.
[#fgray][#b2]bred[#-]     / b2   Set background colour to red.
[#fgray][#b3]bmagenta[#-] / b3   Set background colour to magenta.
[#fgray][#b4]bgreen[#-]   / b4   Set background colour to green.
[#fgray][#b5]bcyan[#-]    / b5   Set background colour to cyan.
[#fgray][#b6]byellow[#-]  / b6   Set background colour to yellow.
[#fgray][#b7]bwhite[#-]   / b7   Set background colour to white.
bbgray          Set background colour to bright gray.
bgray           Set background colour to gray.
bbred           Set background colour to bright red.
bbgreen         Set background colour to bright green.
bbyellow        Set background colour to bright yellow.
bbblue          Set background colour to bright blue.
bbmagenta       Set background colour to bright magenta.
bbcyan          Set background colour to bright cyan.

fdefault   / fd   Return the foreground colour to the default.
fblack[#-]    / 0   Set foreground colour to black.
fblue           Set foreground colour to blue.
[#1]fbblue[#-]    / 1   Set foreground colour to bright blue.
fred            Set foreground colour to red.
[#2]fbred[#-]     / 2   Set foreground colour to bright red.
fmagenta        Set foreground colour to magenta.
[#3]fbmagenta[#-] / 3   Set foreground colour to bright magenta.
fgreen          Set foreground colour to green.
[#4]fbgreen[#-]   / 4   Set foreground colour to bright green.
fcyan           Set foreground colour to cyan.
[#5]fbcyan[#-]    / 5   Set foreground colour to bright cyan.
fyellow         Set foreground colour to yellow.
[#6]fbyellow[#-]  / 6   Set foreground colour to bright yellow.
fgray           Set foreground colour to gray.
[#7]fwhite[#-]    / 7   Set foreground colour to white.

-               Return foreground colour to the default.
#               Return background colour to the default.
CTE             Clear to end of line.
default         Turn off all currently raised codes.
[#bold]bold[#-]            Enable bold text.
[#dim]dim[#-]             Enable low-lighting of text.
[#i1]i1[#i0]              Enable italicised text.
i0              Disable italicised text.
[#ul]ul | underline[#-]  Enable underlined text.
[#blink]blink[#-]           Enable flashing text (where supported.)
[#invert]invert[#-]          Enable reverse video text. (where supported.)
hidden          Enable hidden text. (where supported.)
[#crossed]crossed[#-]         Enable single strike-through text. (where supported.)
[#framed]framed[#-]          Enable framed text. (where supported.)
`

    gpf(ns, colourpage)
}

func help_repl(ns string) {

    replpage := `
[#1][#bold]REPL Editing Keybindings[#boff][#-]

[#2]Cursor Movement[#-]
[#4]Left / Right[#-]          move one character
[#4]Shift-Left/Right[#-]      move one word (Ctrl/Alt + arrows too)
[#4]Home / End[#-]            move to start / end of line
[#4]Ctrl-A[#-] / [#4]Ctrl-E[#-]       start / end of line

[#2]Editing[#-]
[#4]Backspace[#-]/[#4]Del[#-]         delete a character
[#4]Ctrl-K[#-]                delete to end of line
[#4]Ctrl-U[#-]                delete to start of line
[#4]Ctrl-C[#-]                cancel the line and re-prompt
[#4]Ctrl-D[#-]                exit on an empty line (readline-style EOF)
[#4]Ctrl-Z[#-]                suspend

[#2]History[#-]
[#4]Up / Down[#-]             previous / next command
[#4]Ctrl-R[#-]                fuzzy history search (substring then subsequence)
[#4]Up/Down[#-]               cycle results   [#4]Enter[#-] accept
[#4]Ctrl-U[#-]                clear search    [#4]Ctrl-R[#-] cancel

[#2]Autosuggestion[#-]
[#4]Right / Ctrl-F[#-]        accept the suggestion
[#4]Alt-F / Alt-Right[#-]     accept the first word of the suggestion

[#2]Tab Completion[#-]
[#4]Tab[#-]                   open the pane (Tab again closes it)
[#4]Up/Down[#-]               move the selection
[#4]Left/Right[#-]            move the selection horizontally
[#4]Enter[#-]                 accept (directories append '/')
[#4]PgUp/PgDn[#-]             page results; scroll the description in '?' view
[#4]Shift-Tab[#-]             page back
[#4]?[#-]                     expand / collapse the description
[#4]typing[#-]                narrows the results

[#2]Multi-line Editor[#-]
[#4]Ctrl-O[#-]                open the multi-line editor
[#4]Ctrl-D / Esc[#-]          submit / cancel

tunables:
[#4]tabpager(bool)[#-], [#4]syntax_colours(map)[#-], [#4]autocomplete(bool)[#-], [#4]autocomplete_colours(markup)[#-]
`
    gpf(ns, replpage)
}

func help_ops(ns string) {

    opspage := `
[#1][#bold]Supported Operators[#boff][#-]

[#1]Prefix Operators[#-]
[#4]--n[#-]         pre-decrement               [#4]++n[#-]         pre-increment
[#4]sqr n[#-]       square (n*n)                [#4]sqrt n[#-]      square root
[#4]-n[#-]          unary negative              [#4]+n[#-]          unary positive
[#4]!b[#-]          boolean negation   ( or not b )

[#4]$uc s[#-]       upper case string s         [#4]$lc s[#-]       lower case string s
[#4]$lt s[#-]       left trim leading whitespace from string s [\t\ \n\r]
[#4]$rt s[#-]       right trim trailing whitespace from string s
[#4]$st s[#-]       trim whitespace from both sides of string s
[#4]$pa s[#-]       absolute path from string s  [#4]$pp s[#-]       parent path of string s
[#4]$pb s[#-]       base file name from string s [#4]$pn s[#-]       base file name without extension
[#4]$pe s[#-]       extension only from string s
[#4]$in f[#-]       read file 'f' in as string literal
[#4]b ? t : f[#-]   if expression b is true then t else f
[#4]| s[#-]         return successful command output (of s) as a string

[#1]Infix Operators[#-]
[#4]a - b[#-]       subtraction                 [#4]a + b[#-]       addition
[#4]a * b[#-]       numeric multiplication      [#4]str_a * b[#-]   string repetition
[#4]a / b[#-]       division                    [#4]a % b[#-]       modulo
[#4]a ** b[#-]      power

[#4]a -= b[#-]      subtractive assignment      [#4]a += b[#-]      additive assignment
[#4]a *= b[#-]      multiplicative assignment   [#4]a /= b[#-]      divisive assignment
[#4]a %= b[#-]      modulo assignment

[#4]a || b[#-]      boolean OR  ( or a or b  )  [#4]a && b[#-]      boolean AND ( or a and b )
[#4]a << b[#-]      bitwise left shift          [#4]a >> b[#-]      bitwise right shift
[#4]a | b[#-]       bitwise OR                  [#4]a & b[#-]       bitwise AND
[#4]a ^ b[#-]       bitwise XOR

[#4]map(a) | map(b)[#-] map set union           [#4]map(a) & map(b)[#-] map set intersection
[#4]map(a) - map(b)[#-] map set difference      [#4]map(a) ^ map(b)[#-] map set symmetric diff

[#4]a ~f b[#-]      array of matches from string a using regex b[#-]
[#4]s.f[#-]         field access                [#4]s .. e[#-]      builds an array of values in the range s to e
[#4]s $out f[#-]    write string 's' to file 'f'
[#4]ns::struct[#-]  apply namespace to struct name
[#4]ns::enum[#-]    apply namespace to enum name

[#4]array|map ?> "bool_expr"[#-]
[#4]array|map -> "expression"[#-]
  Filters (?>) or maps (->) matches of 'bool_expr' (?>) or values of 'expression' (->) against elements in
  an array/map to return a new array/map. Each # in bool_expr/expression is replaced by each array/map value in turn.

[#1]Comparisons[#-]
[#4]a == b[#-]      equality                    [#4]a != b[#-]      inequality
[#4]a < b[#-]       less than                   [#4]a > b[#-]       greater than
[#4]a <= b[#-]      less than or equal to       [#4]a >= b[#-]      greater than or equal to
[#4]a ~ b[#-]       string a matches regex b    [#4]a ~i b[#-]      string a matches regex b (case insensitive)
[#4]a in b[#-]      array b contains value a    [#4]a is <type>[#-] expression a has underlying type of:
                                                           bool|int|uint|float|bigi|bigf|number|string|map|array|nil

[#1]Postfix Operators[#-]
[#4]n--[#-]         post-decrement (local scope only, command not expression)
[#4]n++[#-]         post-increment (local scope only, command not expression)
`
    gpf(ns, opspage)
}

// cli help
func help(ns string, hargs string) {

    helppage := `
[#1]za [-v] [-h] [-i] [-b] [-m] [-c] [-C] [-Q] [-S] [-W] [-P] [-d] [-a] [-D] \
    [-s [#i1]path[#i0]] [-V [#i1]varname[#i0]]                      \
    [-t] [-O [#i1]tval[#i0]] [-N [#i1]name_filter[#i0]]             \
    [-G [#i1]group_filter[#i0]]  [-o [#i1]output_file[#i0]]         \
    [-r] [-F "[#i1]sep[#i0]"] [-e [#i1]program_string[#i0]]         \
    [-T [#i1]time-out[#i0]] [-U [#i1]sep[#i0]] [-I "[#i1]files[#i0]"]         \
    [-x] [-n [#i1]name[#i0]] [[-f] [#i1]input_file[#i0]][#-]

    [#4]-v[#-] : Version
    [#4]-h[#-] : Help
    [#4]-f[#-] : Process script [#i1]input_file[#i0]
    [#4]-e[#-] : Provide source code in a string for interpretation. Stdin becomes available for data input
    [#4]-S[#-] : Disable the co-process shell
    [#4]-s[#-] : Provide an alternative path for the co-process shell
    [#4]-i[#-] : Interactive mode (default if no script provided)
    [#4]-E[#-] : Show Za environmental variable help
    [#4]-b[#-] : Bypass startup script
    [#4]-c[#-] : Ignore colour code macros at startup
    [#4]-C[#-] : Enable colour code macros at startup
    [#4]-r[#-] : Wraps a -e argument in a loop iterating standard input. Each line is automatically split into fields
    [#4]-F[#-] : Provides a field separator character for -r
    [#4]-t[#-] : Test mode
    [#4]-O[#-] : Test override value [#i1]tval[#i0]
    [#4]-o[#-] : Name the test file [#i1]output_file[#i0]
    [#4]-G[#-] : Test group filter [#i1]group_filter[#i0]
    [#4]-N[#-] : Test name filter [#i1]name_filter[#i0]
    [#4]-a[#-] : Enable assertions. default is false, unless -t specified.
    [#4]-T[#-] : Sets the [#i1]time-out[#i0] duration, in milliseconds, for calls to the co-process shell
    [#4]-W[#-] : Emit errors when addition contains strings mixed with other types
    [#4]-L[#-] : Highlight uses of legacy long standard-library names (immediate stderr warnings)
    [#4]-V[#-] : find all references to a variable
    [#4]-I[#-] : Include additional files/directories in bundle (comma-separated)
    [#4]-x[#-] : Create a self-extracting, executable bundle file
    [#4]-xx[#-] : Create a bundle with the native libffi runtime embedded (implies -x); FFI works without a system/wine libffi
    [#4]-n[#-] : Name of bundled executable (default "exec.za")
    [#4]-m[#-] : Mark co-process command progress
    [#4]-U[#-] : Specify system command separator byte (default 30)
    [#4]-D[#-] : Enable line debug output
    [#4]-d[#-] : Enable full debugger
    [#4]-P[#-] : Enable function profiling output
    [#4]-PP[#-] : Write evented Speedscope profiling JSON to za-profile.json
    [#4]-Q[#-] : Show shell command options
    [#4]-z[#-] : Report project-source parse timing only (JSON output, no execution)
    [#4]-zz[#-] : Report parse timing with diagnostics (syntax errors, missing modules, dynamic paths, legacy long names)


`
    gpf(ns, helppage)

}

// interactive mode help
func ihelp(ns string, hargs []string) {

    switch len(hargs) {
    case 0:

        helppage := `
[#4]help command      [#-]: available statements
[#4]help op           [#-]: show operator info
[#4]help colour       [#-]: show colour codes
[#4]help repl         [#-]: REPL editing keybindings
[#4]help <string>     [#-]: show specific statement/function info
[#4]funcs([<string>]) [#-]: finds matching categories or functions
`
        gpf(ns, helppage)

    default:

        foundCommand := false
        foundFunction := false

        cmd := str.ToLower(hargs[0])
        var cmdMatchList []string
        funcMatchList := ""

        switch cmd {

        case "command":
            fallthrough
        case "commands":
            commands(ns)

        case "op":
            fallthrough
        case "ops":
            help_ops(ns)

        case "colour":
            fallthrough
        case "colours":
            help_colour(ns)

        case "repl":
            help_repl(ns)

        case "plugin":
            fallthrough
        case "plugins":
            // Pass remaining arguments (after "plugin") to ihelpPlugin
            ihelpPlugin(hargs[1:]...)

        default:

            // check for keyword first:
            re, err := regexp.Compile(`(?m)^{1}\[#[0-9]\]` + cmd + `.*?$`)

            if err == nil {
                cmdMatchList = re.FindAllString(str.ToLower(cmdpage), -1)
                if len(cmdMatchList) > 0 {
                    foundCommand = true
                }
            }

            // check for stdlib if not a keyword.
            if _, exists := slhelp[cmd]; exists {
                lhs := slhelp[cmd].out
                colour := "2"
                if slhelp[cmd].out != "" {
                    lhs += " = "
                    colour = "3"
                }
                params := slhelp[cmd].in
                funcMatchList += sf(sparkle("[#"+colour+"]%s%s(%s)[#-]\n"), lhs, cmd, params)
                funcMatchList += sparkle(sf("[#4]%s[#-]", slhelp[cmd].action))
                foundFunction = true
            } else {
                // pf("(no match):%s\n",cmd)
            }

            if foundFunction || foundCommand {
                if foundCommand {
                    remspace := regexp.MustCompile(`[ ]+`)
                    for _, nextCmd := range cmdMatchList {
                        nextCmd = sparkle(str.TrimSpace(remspace.ReplaceAllString(nextCmd, " ")))
                        pf("keyword  : %v\n", nextCmd)
                    }
                }
                if foundFunction {
                    pf("function : %v\n", funcMatchList)
                }
            }

        }

    }
}

/* bit verbose with these ones listed too:
[#6]REQUIRE [#i1]feature[#i0] [ [#i1]num[#i0] ][#-]                         - assert feature availability and optional version level, or exit.
[#7]WITH [#i1]var[#i0] AS [#i1]name[#i0][#-]                                - starts a WITH construct.
[#7]ENDWITH[#-]                                         - ends a WITH construct.
[#7]NOP[#-]                                             - no operation - dummy command.
[#7]VERSION[#-]                                         - show Za version.
[#7]HELP[#-]                                            - this page.
*/

var cmdpage string = `
Available commands:
[#5]DEFINE [#i1]name[#i0] ([#i1]arg1,...,argN[#i0])[#-]                     - create a function.
[#5]RETURN [#i1]retval[#i0][#-]                                   - return from function, with value.
[#5]END[#-]                                             - end a function definition.
[#5]ASYNC [#i1]handle_map f(...)[#i0] [[#i1]handle_id[#i0]][#-]             - run a function asynchronously.
[#5]SHOWDEF[#-]                                         - list function definitions.
[#5]MACRO [!] [-+] name ` + "`value`" + ` | macro [!] - [name][#-]- add/remove/clear macro definitions
[#5]MACRO LIST[#-]                                      - list macro definitions
[#4]ON [#i1]condition[#i0] DO [#i1]command[#i0][#-]                         - perform a single command if condition evaluates to true.
[#4]IF [#i1]condition[#i0][#-] ... [#4]ELSE IF[#-] ... [#4]ELSE[#-] ... [#4]ENDIF[#-]     - conditional execution with else-if chaining.
[#4]RETURN [#i1]retval[#i0] IF [#i1]condition[#i0][#-]                      - return value(s) only if condition is true.
[#4]WHILE [#i1]condition[#i0][#-]                                 - start while...end loop block.
[#4]ENDWHILE[#-]                                        - end of while...end loop block.
[#4]FOR [#i1]var[#i0] = [#i1]start[#i0] TO [#i1]end[#i0] [ STEP [#i1]step[#i0] ][#-]            - start FOR loop block. (integer iteration only)
[#4]FOREACH [#i1]var[#i0] IN [#i1]var[#i0] | [#i1]fn(expr)[#i0] | [#i1]"literal"[#i0][#-]       - iterate over variable content lines.
[#4]ENDFOR[#-]                                          - terminate FOR execution block.
[#4]CASE [#i1]expr[#i0][#-]                                       - switch-like structure.
[#4]IS | HAS | CONTAINS [#i1]expr[#-][#i0]                        - when [#i1]expr[#i0] matches value, expression or regex.
[#4]OR[#-]                                              - default case.
[#4]ENDCASE[#-]                                         - terminates the CASE block.
[#4]BREAK [ expr ][#-]                                  - exit a loop or CASE clause immediately.
[#4]CONTINUE[#-]                                        - proceed to next loop iteration immediately.
[#4]EXIT [#i1]code[#i0] [,[#i1]error_string[#i0] ][#-]                      - exit script with status code.
[#2]PRINT[LN] [#i1]expression [ , expression ][#i0][#-]           - local echo. (PRINTLN adds a trailing newline character.)
[#2]CLS [ [#i1]pane_id[#i0] ][#-]                                 - clear console screen/pane.
[#2]AT [#i1]row,column[#i0] [ , [#i1]expression[#i0] ][#-]                  - move cursor to [#i1]row,column[#i0]. Optionally display result of [#i1]expression[#i0].
[#2]PANE DEFINE [#i1]name,row,col,h,w[,title[,border]][#i0][#-]   - Define a new coordinate pane.
[#2]PANE SELECT [#i1]name[#i0][#-]                                - Select a defined pane as active.
[#2]PANE OFF[#-]                                        - Disable panes.
[#2]LOG [#i1]expression[#i0][#-]                                  - local echo plus pre-named destination log file.
[#2]LOGGING [WEB] OFF|ON [#i1]name[#i0][#-]                       - disable or enable logging and specify the log file name.
[#2]LOGGING ACCESSFILE|TESTFILE [#i1]filename[#i0][#-]            - option to squash console echo of LOG messages.
[#2]LOGGING QUIET | LOUD[#-]                            - option to squash console echo of LOG messages.
[#6]INPUT [#i1]id[#i0] [#i1](PARAM|OPTARG)[#i0] [#i1]position[#i0] [ IS [#i1]hint[#i0] ][#-]    - set variable [#i1]id[#i0] from argument.
[#6]INPUT [#i1]id[#i0] ENV [#i1]env_name[#i0][#-]                           - set variable [#i1]id[#i0] from environmental variable.
[#6]PROMPT [#i1]var prompt[#i0] [ [#i1]validator[#i0] ][#-]                 - set [#i1]var[#i0] from stdin. loops until [#i1]validator[#i0] satisfied.
[#3]MODULE [#i1]modname[#i0] [ AS [#i1]alias[#i0] ][#-]                     - reads in state from a module file.
[#3]TEST [#i1]name[#i0] GROUP [#i1]gname[#i0] [ ASSERT FAIL|CONTINUE ][#-]  - Define a test
[#3]ENDTEST[#-]                                         - End a test definition
[#3]ASSERT [#i1]condition[#i0][#-]                                - Confirm condition is true, or exit.
[#3]DOC [ [#i1]function_name[#i0] ] [#i1]comment[#i0][#-]                   - Create an exportable comment, for test mode.
[#7]VAR[#-] [#i1]var type[#i0]                                    - declare an optional type or dimension an array.
[#7]GLOBAL[#-] [#i1]var type[#i0]                                 - declare a global variable, persisting across scopes.
[#7]ENUM[#-] [#i1]name[#i0] ( member[=val][,...,memberN[=val]] )  - declare an enumeration.
[#7]PAUSE[#-] [#i1]timer_ms[#i0]                                  - delay [#i1]timer_ms[#i0] milliseconds.
[#7]YIELD[#-] [[#i1]value[#i0]]                                    - park async task until resumed (publishes [#i1]value[#i0] first). Async tasks only.
[#7]EMIT[#-] [[#i1]value[#i0]]                                     - publish [#i1]value[#i0] on the task stream without parking (nil heartbeat when omitted).
[#7]STRUCT[#-] [#i1]name[#i0]                                     - begin structure definition.
[#7]ENDSTRUCT[#-]                                       - end structure definition.
[#7]SHOWSTRUCT[#-]                                      - display structure definitions.
[#7]USE [-|+|^|POP|PUSH] [[#i1]name[#i0]][#-]                     - namespace chain rule configuration.
[#7]|[#-] [#i1]command[#i0]                                       - execute shell command.
[#i1]name[#i0][#i1](params)[#i0]                                    - call a function, with parameters <params>
[#i1]var[#i0] = [#i1]value[#i0]                                     - assign to variable.
[#i1]var[#i0] =| [#i1]expression[#i0]                               - store result of a local shell command to variable.
# comment                                       - comment to end of line.
#macro_name[!][(args...)]                       - operate a macro. with the ! prefix, the macro substitution is displayed.
`

func commands(ns string) {
    gpf(ns, cmdpage)
}

func showEnhancedExpectArgsError(parser *leparser, line int16, enhancedErr *EnhancedExpectArgsError, ifs uint32) {
    showEnhancedExpectArgsErrorWithCallArgs(parser, line, enhancedErr, ifs, nil, "")
}

func showEnhancedExpectArgsErrorWithCallArgs(parser *leparser, line int16, enhancedErr *EnhancedExpectArgsError, ifs uint32, currentCallArgs map[string]any, currentFunctionName string) {
    // Free emergency memory reserve immediately
    if enhancedErrorsEnabled && emergencyMemoryReserve != nil {
        *emergencyMemoryReserve = nil
        emergencyMemoryReserve = nil
        runtime.GC()
    }

    // Populate global error context for library functions
    populateErrorContext(parser, line, enhancedErr.OriginalError.Error(), ifs, currentCallArgs, currentFunctionName)

    // First show the standard error (maintain compatibility)
    parser.report(line, sf("\n%v\n", enhancedErr.OriginalError))

    // Then show enhanced context
    pf("\n[#6]Enhanced Error Context[#-]\n")

    // For stdlib functions, use the original Args array to preserve order
    if len(enhancedErr.Args) > 0 {
        showCallChainContextWithOrderedArgs(enhancedErr.Args, enhancedErr.FunctionName)
    } else {
        // Show call chain context with current call arguments (fallback)
        showCallChainContextWithCurrentCall(currentCallArgs, currentFunctionName)
    }

    // Show source context
    showSourceContext(parser, line, ifs)

    // Show function information
    showFunctionInfo(enhancedErr.FunctionName)

    // Show variable state
    showVariableState(parser, ifs)

    pf("[#CTE]")

    // Reset CLI cursor and handle debug mode (same as original error handler)
    if debugMode {
        panic(enhancedErr.OriginalError)
    }
    setEcho(true)

    // Check if we're in a deep recursive call chain - if so, exit immediately
    // to prevent corrupted state propagation
    evalChainCount := len(errorChain)
    if evalChainCount > 3 {
        os.Exit(ERR_EVAL)
    }

    // Clear error context when exiting error handler
    clearErrorContext()
}

func showEnhancedErrorWithCallArgs(parser *leparser, line int16, err error, ifs uint32, currentCallArgs map[string]any, currentFunctionName string) {
    // Free emergency memory reserve immediately
    if enhancedErrorsEnabled && emergencyMemoryReserve != nil {
        *emergencyMemoryReserve = nil
        emergencyMemoryReserve = nil
        runtime.GC()
    }

    // Add typo suggestions to error message if enabled (before setting InErrorHandler)
    errorMessage := err.Error()
    if enhancedErrorsEnabled {
        unknownWord := extractUnknownWordFromError(errorMessage)
        if suggestion := suggestKeyword(unknownWord); suggestion != "" {
            errorMessage = errorMessage + suggestion
        } else if suggestion := suggestFunction(unknownWord); suggestion != "" {
            errorMessage = errorMessage + suggestion
        } else if suggestion := suggestVariable(unknownWord, parser); suggestion != "" {
            errorMessage = errorMessage + suggestion
        }
    }

    // Populate global error context for library functions
    populateErrorContext(parser, line, errorMessage, ifs, currentCallArgs, currentFunctionName)

    // First show the standard error (maintain compatibility)
    parser.report(line, sf("\n%v\n", errorMessage))

    // Then show enhanced context
    pf("\n[#6]Enhanced Error Context[#-]\n")

    // Show call chain context with current call arguments
    evalChainCount := showCallChainContextWithCurrentCall(currentCallArgs, currentFunctionName)

    // Show source context
    showSourceContext(parser, line, ifs)

    // Show variable state
    showVariableState(parser, ifs)

    pf("[#CTE]")

    // Reset CLI cursor and handle debug mode (same as original error handler)
    if debugMode {
        panic(err)
    }
    setEcho(true)

    // Check if we're in a deep recursive call chain - if so, exit immediately
    // to prevent corrupted state propagation (this overrides permit_error_exit)
    if evalChainCount > 3 {
        os.Exit(ERR_EVAL)
    }

    // Clear error context when exiting error handler
    clearErrorContext()
}

func showSourceContext(parser *leparser, line int16, ifs uint32) {
    // Get base function space for source code (same logic as report())
    baseId := parser.fs
    if parser.fs == 2 {
        baseId = 1
    } else {
        funcName := getReportFunctionName(parser.fs, false)
        baseId, _ = fnlookup.lmget(funcName)
    }

    // Get filename from fileMap using parser.fs (the current function space)
    filename := ""
    if fileMapValue, exists := fileMap.Load(parser.fs); exists {
        storedPath := fileMapValue.(string)

        // Convert to absolute path if it's relative
        if filepath.IsAbs(storedPath) {
            filename = storedPath
        } else {
            // Get current working directory and make absolute path
            if cwd, err := os.Getwd(); err == nil {
                filename = filepath.Join(cwd, storedPath)
            } else {
                // Fallback to stored path if we can't get cwd
                filename = storedPath
            }
        }
    }

    // Show header with filename if available
    if filename != "" {
        pf("[#7]Source Context (%s):[#-]\n", filename)
    } else {
        pf("[#7]Source Context:[#-]\n")
    }

    // Show source lines using existing basecode[] and functionspaces[]
    if len(functionspaces[baseId]) > 0 && baseId != 0 {
        // Use parser.pc to index into the statement arrays, but get actual source line numbers from SourceLine
        startStmt := max(0, int(parser.pc)-2)
        endStmt := min(len(basecode[baseId])-1, int(parser.pc)+2)

        for i := startStmt; i <= endStmt; i++ {
            marker := "  "
            if i == int(parser.pc) {
                marker = "→ "
            }
            // Get the actual source line number from the phrase
            actualLineNum := functionspaces[baseId][i].SourceLine + 1 // Convert 0-based to 1-based
            pf("  %s[#b5][#7]%5d[#-] | %s\n", marker, actualLineNum, basecode[baseId][i].Original)
        }
    }
}

func showFunctionInfo(functionName string) {
    pf("\n[#7]Function Information:[#-]\n")

    // Look up function info using existing slhelp[]
    if helpInfo, exists := slhelp[functionName]; exists {
        pf("  %s(%s) -> %s\n", functionName, helpInfo.in, helpInfo.out)
        pf("  Description: %s\n", helpInfo.action)
    } else {
        pf("  %s (user-defined function)\n", functionName)
    }
}

func showVariableState(parser *leparser, ifs uint32) {
    pf("\n[#7]Variable State:[#-]\n")

    // Get the source line that failed
    var sourceLine string
    if len(functionspaces[ifs]) > 0 && ifs != 0 && int(parser.pc) < len(basecode[ifs]) {
        sourceLine = basecode[ifs][parser.pc].Original
    }

    // In interactive mode, only show variables referenced in the failing expression
    if interactive && sourceLine != "" {
        referencedVars := extractVariableNames(sourceLine)
        shown := 0

        for _, varName := range referencedVars {
            if parser.ident != nil {
                for i := 0; i < len(*parser.ident); i++ {
                    v := (*parser.ident)[i]
                    if v.declared && v.IName == varName {
                        valueStr := formatVariableValue(v.IValue)
                        pf("  • %s = %s (%T)\n", v.IName, valueStr, v.IValue)
                        shown++
                        break
                    }
                }
            }
        }

        if shown == 0 {
            pf("  (no variables referenced in failing expression)\n")
        }
    } else {
        // Non-interactive mode: show up to 3 declared variables
        if parser.ident != nil {
            shown := 0
            maxVars := 3

            // Show declared variables
            for i := 0; i < len(*parser.ident) && shown < maxVars; i++ {
                v := (*parser.ident)[i]
                if v.declared && v.IName != "" {
                    valueStr := formatVariableValue(v.IValue)
                    pf("  • %s = %s (%T)\n", v.IName, valueStr, v.IValue)
                    shown++
                }
            }

            if shown == 0 {
                pf("  (no declared variables in scope)\n")
            }
        }
    }
}

func formatVariableValue(value any) string {
    if value == nil {
        return "nil"
    }

    valueStr := sf("%v", value)

    // Truncate very long values
    if len(valueStr) > 50 {
        return valueStr[:47] + "..."
    }

    return valueStr
}

// extractVariableNames extracts variable names from a source line using Za's tokens stdlib function
func extractVariableNames(sourceLine string) []string {
    var variables []string
    seen := make(map[string]bool)

    // Call the stdlib tokens function to get parsed tokens
    if tokensFunc, exists := stdlib["tokens"]; exists {
        result, err := tokensFunc("main", 0, nil, sourceLine)
        if err == nil {
            if tokenResult, ok := result.(token_result); ok {
                // Filter for IDENTIFIER token types
                for i, tokenType := range tokenResult.Types {
                    if tokenType == "IDENTIFIER" && i < len(tokenResult.Tokens) {
                        varName := tokenResult.Tokens[i]
                        if !seen[varName] {
                            variables = append(variables, varName)
                            seen[varName] = true
                        }
                    }
                }
            }
        }
    }

    return variables
}

// cleanFunctionName cleans manufactured function names while preserving namespace info
// e.g., "main::main_func@5" -> "main_func" (strips main namespace)
// e.g., "mymodule::helper@3" -> "mymodule::helper" (keeps other namespaces)
func cleanFunctionName(manufacturedName string) string {
    // Remove the instance suffix (@number)
    if atPos := strings.LastIndex(manufacturedName, "@"); atPos != -1 {
        manufacturedName = manufacturedName[:atPos]
    }

    // Only remove "main::" prefix, keep other namespaces for clarity
    if strings.HasPrefix(manufacturedName, "main::") {
        return manufacturedName[6:] // Remove "main::" prefix
    }

    return manufacturedName
}

func showCallChainContext() {
    showCallChainContextWithCurrentCall(nil, "")
}

// showCallChainContextWithOrderedArgs displays call chain using ordered argument arrays
// This preserves the original argument order for stdlib functions
func showCallChainContextWithOrderedArgs(args []any, functionName string) {
    pf("\n[#7]Call Chain:[#-]\n")

    // Show current call with ordered arguments
    if len(args) > 0 && functionName != "" {
        cleanCurrentName := cleanFunctionName(functionName)
        pf("  [#3]Current:[#-] [#5]%s[#-]\n", cleanCurrentName)
        pf("    [#7]Arguments:[#-] ")

        // Display arguments in their original order
        for i, argValue := range args {
            if i > 0 {
                pf(", ")
            }
            valueStr := formatVariableValue(argValue)
            pf("[#2]arg%d[#-]=[#4]%s[#-]", i+1, valueStr)
        }
        pf("\n")
    }

    // Show parent calls from error chain (same as before)
    if len(errorChain) == 0 {
        if len(args) == 0 {
            pf("  (no call chain available)\n")
        }
        return
    }

    // Walk through the errorChain to show call context (with curtailment for deep recursion)
    evalChainTotal := 0
    for i, chainInfo := range errorChain {
        // Count evaluation chains and abort if too many (prevent recursion spam)
        if chainInfo.registrant == ciEval {
            evalChainTotal++
        }
        if evalChainTotal > 5 {
            indent := strings.Repeat("  ", i+1)
            pf("%s[#3]...[#-] [#5]ABORTED CALL CHAIN (>5 evaluation levels)[#-]\n", indent)
            break
        }

        calllock.RLock()

        // Get the function space name from the chain info
        caller_str, exists := numlookup.lmget(chainInfo.loc)
        if !exists {
            calllock.RUnlock()
            continue
        }

        // Get the call table entry for this location
        callEntry := calltable[chainInfo.loc]

        calllock.RUnlock()

        // Get module name
        moduleName := "main"
        if callEntry.base < uint32(len(basemodmap)) {
            if mod, modExists := basemodmap[callEntry.base]; modExists {
                moduleName = mod
            }
        }

        // Get filename for this call location - try chainInfo first, then fileMap
        filename := chainInfo.filename
        if filename == "" {
            if fileMapValue, exists := fileMap.Load(chainInfo.loc); exists {
                filename = fileMapValue.(string)
            }
        }

        // Show the call information
        indent := strings.Repeat("  ", i+1)
        cleanCallerName := cleanFunctionName(caller_str)
        pf("%s[#3]%d.[#-] [#5]%s[#-] in [#6]%s[#-]", indent, i+1, cleanCallerName, moduleName)

        // Show filename:line if available
        if filename != "" {
            if chainInfo.line > 0 {
                pf(" ([#7]%s:%d[#-])", filename, chainInfo.line+1) // Convert 0-based to 1-based
            } else {
                pf(" ([#7]%s[#-])", filename)
            }
        } else if chainInfo.line > 0 {
            pf(" (line %d)", chainInfo.line+1) // Convert 0-based to 1-based
        }

        // Show arguments if they were captured in the error chain
        if len(chainInfo.argNames) > 0 && len(chainInfo.argValues) > 0 {
            pf("\n%s    [#7]Arguments:[#-] ", indent)
            argCount := 0

            // The error chain preserves argument order in the arrays, so just iterate through them
            for j, argName := range chainInfo.argNames {
                if j < len(chainInfo.argValues) {
                    if argCount > 0 {
                        pf(", ")
                    }
                    valueStr := formatVariableValue(chainInfo.argValues[j])
                    pf("[#2]%s[#-]=[#4]%s[#-]", argName, valueStr)
                    argCount++
                }
            }
        }

        pf("\n")
    }
}

func showCallChainContextWithCurrentCall(currentCallArgs map[string]any, currentFunctionName string) int {
    pf("\n[#7]Call Chain:[#-]\n")

    // Show current call arguments from errorChain (last entry) if available
    if len(errorChain) > 0 {
        currentCall := errorChain[len(errorChain)-1]
        if len(currentCall.argNames) > 0 && len(currentCall.argValues) > 0 {
            cleanCurrentName := cleanFunctionName(currentCall.name)
            pf("  [#3]Current:[#-] [#5]%s[#-]\n", cleanCurrentName)
            pf("    [#7]Arguments:[#-] ")

            // Show arguments in their original order from argNames/argValues arrays
            for i, argName := range currentCall.argNames {
                if i < len(currentCall.argValues) {
                    if i > 0 {
                        pf(", ")
                    }
                    valueStr := formatVariableValue(currentCall.argValues[i])
                    pf("[#2]%s[#-]=[#4]%s[#-]", argName, valueStr)
                }
            }
            pf("\n")
        }
    }

    // Show parent calls from error chain
    if len(errorChain) == 0 {
        if len(currentCallArgs) == 0 {
            pf("  (no call chain available)\n")
        }
        return 0
    }

    // Walk through the errorChain to show call context (with curtailment for deep recursion)
    evalChainTotal := 0
    for i, chainInfo := range errorChain {
        // Count evaluation chains and abort if too many (prevent recursion spam)
        if chainInfo.registrant == ciEval {
            evalChainTotal++
        }
        if evalChainTotal > 5 {
            indent := strings.Repeat("  ", i+1)
            pf("%s[#3]...[#-] [#5]ABORTED CALL CHAIN (>5 evaluation levels)[#-]\n", indent)
            break
        }

        calllock.RLock()

        // Get the function space name from the chain info
        caller_str, exists := numlookup.lmget(chainInfo.loc)
        if !exists {
            calllock.RUnlock()
            continue
        }

        // Get the call table entry for this location
        callEntry := calltable[chainInfo.loc]

        calllock.RUnlock()

        // Get module name
        moduleName := "main"
        if callEntry.base < uint32(len(basemodmap)) {
            if mod, modExists := basemodmap[callEntry.base]; modExists {
                moduleName = mod
            }
        }

        // Get filename for this call location - try chainInfo first, then fileMap
        filename := chainInfo.filename
        if filename == "" {
            if fileMapValue, exists := fileMap.Load(chainInfo.loc); exists {
                filename = fileMapValue.(string)
            }
        }

        // Show the call information
        indent := strings.Repeat("  ", i+1)
        cleanCallerName := cleanFunctionName(caller_str)
        pf("%s[#3]%d.[#-] [#5]%s[#-] in [#6]%s[#-]", indent, i+1, cleanCallerName, moduleName)

        // Show filename:line if available
        if filename != "" {
            if chainInfo.line > 0 {
                pf(" ([#7]%s:%d[#-])", filename, chainInfo.line+1) // Convert 0-based to 1-based
            } else {
                pf(" ([#7]%s[#-])", filename)
            }
        } else if chainInfo.line > 0 {
            pf(" (line %d)", chainInfo.line+1) // Convert 0-based to 1-based
        }

        // Show arguments if they were captured in the error chain
        if len(chainInfo.argNames) > 0 && len(chainInfo.argValues) > 0 {
            pf("\n%s    [#7]Arguments:[#-] ", indent)
            argCount := 0

            // The error chain preserves argument order in the arrays, so just iterate through them
            for j, argName := range chainInfo.argNames {
                if j < len(chainInfo.argValues) {
                    if argCount > 0 {
                        pf(", ")
                    }
                    valueStr := formatVariableValue(chainInfo.argValues[j])
                    pf("[#2]%s[#-]=[#4]%s[#-]", argName, valueStr)
                    argCount++
                }
            }
        }

        pf("\n")
    }

    return evalChainTotal
}

// populateErrorContext gathers error information and stores it in globalErrorContext
func populateErrorContext(parser *leparser, line int16, errorMessage string, ifs uint32, currentCallArgs map[string]any, currentFunctionName string) {
    globalErrorContext.Message = errorMessage
    globalErrorContext.SourceLine = line
    globalErrorContext.FunctionName = currentFunctionName
    globalErrorContext.InErrorHandler = true

    // Get module name
    baseId := ifs
    if parser.fs == 2 {
        baseId = 1
    } else {
        funcName := getReportFunctionName(ifs, false)
        baseId, _ = fnlookup.lmget(funcName)
    }
    globalErrorContext.ModuleName = basemodmap[baseId]

    // Collect source lines
    globalErrorContext.SourceLines = []string{}
    if len(functionspaces[baseId]) > 0 && baseId != 0 {
        startLine := max(0, int(parser.pc)-2)
        endLine := min(len(basecode[baseId])-1, int(parser.pc)+2)
        for i := startLine; i <= endLine; i++ {
            globalErrorContext.SourceLines = append(globalErrorContext.SourceLines, basecode[baseId][i].Original)
        }
    }

    // Build call chain
    globalErrorContext.CallChain = []map[string]any{}
    globalErrorContext.CallStack = []string{}

    // Add current call to chain
    if currentFunctionName != "" {
        callInfo := map[string]any{
            "function": currentFunctionName,
            "args":     currentCallArgs,
        }

        // For stdlib functions with enhanced errors, store arguments as ordered array
        if len(currentCallArgs) == 0 && currentErrorContext != nil && currentErrorContext.EnhancedError != nil {
            // Store arguments as a simple ordered array with indexed keys
            orderedArgs := make([]string, 0)
            for i, arg := range currentErrorContext.EnhancedError.Args {
                orderedArgs = append(orderedArgs, sf("arg%d:%#v", i+1, arg))
            }
            callInfo["args"] = orderedArgs
        }

        globalErrorContext.CallChain = append(globalErrorContext.CallChain, callInfo)
        globalErrorContext.CallStack = append(globalErrorContext.CallStack, currentFunctionName)
    }

    // Add error chain with enhanced argument information
    for i := len(errorChain) - 1; i >= 0; i-- {
        chainEntry := errorChain[i]

        // Get function name - prefer the captured name over the registrant lookup
        functionName := chainEntry.name
        if functionName == "" {
            functionName = lookupChainName(chainEntry.registrant)
        }

        globalErrorContext.CallStack = append(globalErrorContext.CallStack, functionName)

        // Build enhanced call info with arguments if available
        callInfo := map[string]any{
            "function": functionName,
            "type":     chainEntry.registrant,
        }

        // Add arguments if they were captured (when enhancedErrorsEnabled was true)
        if len(chainEntry.argNames) > 0 && len(chainEntry.argValues) > 0 {
            argsMap := make(map[string]any)
            for j, argName := range chainEntry.argNames {
                if j < len(chainEntry.argValues) {
                    argsMap[argName] = chainEntry.argValues[j]
                }
            }
            callInfo["args"] = argsMap
        }

        globalErrorContext.CallChain = append(globalErrorContext.CallChain, callInfo)
    }

    // Collect local variables
    globalErrorContext.LocalVars = make(map[string]any)
    if parser.ident != nil {
        for i := 0; i < len(*parser.ident); i++ {
            v := (*parser.ident)[i]
            if v.declared && v.IName != "" {
                globalErrorContext.LocalVars[v.IName] = v.IValue
            }
        }
    }

    // Collect user-defined global variables (filter out system variables starting with @)
    globalErrorContext.GlobalVars = make(map[string]any)
    for i := 0; i < len(gident); i++ {
        v := gident[i]
        if v.declared && v.IName != "" && !str.HasPrefix(v.IName, "@") {
            globalErrorContext.GlobalVars[v.IName] = v.IValue
        }
    }
}

// clearErrorContext resets the error context when exiting error handling
func clearErrorContext() {
    globalErrorContext = ErrorContext{InErrorHandler: false}
}

// callCustomErrorHandler calls the user-defined error handler function
func callCustomErrorHandler(handlerName string, namespace string, evalfs uint32) {
    // Ensure we have a complete handler name with namespace
    if !str.Contains(handlerName, "::") {
        if found := uc_match_func(handlerName); found != "" {
            handlerName = found + "::" + handlerName
        } else {
            handlerName = namespace + "::" + handlerName
        }
    }

    // Remove any argument parentheses for now (simple implementation)
    if brackPos := str.IndexByte(handlerName, '('); brackPos != -1 {
        handlerName = handlerName[:brackPos]
    }

    // Look up the function
    lmv, found := fnlookup.lmget(handlerName)
    if !found {
        // Fallback to standard error display if handler not found
        pf("[#1]Error: Custom error handler '%s' not found[#-]\n", handlerName)
        if currentErrorContext != nil && currentErrorContext.EnhancedError != nil {
            showEnhancedExpectArgsError(currentErrorContext.Parser, int16(currentErrorContext.SourceLocation.Line), currentErrorContext.EnhancedError, currentErrorContext.EvalFS)
        }
        return
    }

    // Populate globalErrorContext with current error information for library functions
    if currentErrorContext != nil {
        globalErrorContext.Message = currentErrorContext.Message
        globalErrorContext.SourceLine = int16(currentErrorContext.SourceLocation.Line)
        globalErrorContext.FunctionName = currentErrorContext.SourceLocation.Function
        globalErrorContext.ModuleName = currentErrorContext.SourceLocation.Module
        globalErrorContext.InErrorHandler = true

        // Populate source lines, call chain, and variables
        populateErrorContext(currentErrorContext.Parser, globalErrorContext.SourceLine,
            globalErrorContext.Message, currentErrorContext.EvalFS, nil, globalErrorContext.FunctionName)
    }

    // Allocate function space for the error handler
    loc, _ := GetNextFnSpace(true, handlerName+"@", call_s{prepared: true, base: lmv, caller: evalfs})

    calllock.Lock()
    basemodmap[lmv] = namespace
    calllock.Unlock()

    // Create a new variable space for the handler
    var handlerIdent = make([]Variable, identInitialSize)

    // Call the error handler (no arguments for now)
    ctx := context.Background()
    // Set the callLine field in the calltable entry before calling the function
    // For error handlers, we use the source line from the error context
    atomic.StoreInt32(&calltable[loc].callLine, int32(globalErrorContext.SourceLine))
    _, _, _, _, callErr := Call(ctx, MODE_NEW, &handlerIdent, loc, ciTrap, false, nil, "", []string{}, nil)

    // Clean up after the call
    calllock.Lock()
    calltable[loc].gcShyness = 0
    calltable[loc].gc = true
    calllock.Unlock()

    // Clear the error context after handling
    clearErrorContext()
    currentErrorContext = nil

    if callErr != nil {
        pf("[#1]Error in custom error handler: %s[#-]\n", callErr)
    }
}

// parseArgs parses arguments from input starting at start (at '('), returns args and end pos
func parseArgs(input string, start int) ([]string, int) {
    level := 1      // already inside (
    braceLevel := 0 // for [ ]
    args := []string{}
    current := ""
    inString := false
    quote := byte(0)
    i := start + 1 // skip the (
    for i < len(input) {
        ch := input[i]
        if !inString {
            if ch == '"' || ch == '\'' || ch == '`' {
                inString = true
                quote = ch
            } else if ch == '(' {
                level++
            } else if ch == ')' {
                level--
                if level == 0 {
                    if current != "" {
                        args = append(args, str.TrimSpace(current))
                    }
                    return args, i + 1
                }
            } else if ch == '[' {
                braceLevel++
            } else if ch == ']' {
                braceLevel--
            } else if ch == ',' && level == 1 && braceLevel == 0 {
                args = append(args, str.TrimSpace(current))
                current = ""
                i++
                continue
            }
        } else {
            if ch == quote {
                inString = false
                quote = 0
            }
        }
        if level > 0 {
            current += string(ch)
        }
        i++
    }
    return nil, start // invalid
}

// unquote removes outer quotes from arg if present
func unquote(arg string) string {
    if len(arg) >= 2 {
        if (arg[0] == '"' && arg[len(arg)-1] == '"') ||
            (arg[0] == '\'' && arg[len(arg)-1] == '\'') ||
            (arg[0] == '`' && arg[len(arg)-1] == '`') {
            return arg[1 : len(arg)-1]
        }
    }
    return arg
}

// substitute replaces $param with unquoted arg in template
func substitute(template string, params, args []string) string {
    // pf("substitute called. template: '%s' params %#v args %#v\n", template, params, args)

    result := template
    for i, p := range params {
        result = str.ReplaceAll(result, "$"+p, unquote(args[i]))
    }
    return result
}

// macroExpand expands macros in the input string
func macroExpand(input string) string {
    const maxDepth = 10
    for depth := 0; depth < maxDepth; depth++ {
        changed := false
        var result strings.Builder
        inString := false
        quoteChar := byte(0)
        i := 0
        for i < len(input) {
            ch := input[i]
            if !inString {
                if ch == '"' || ch == '\'' || ch == '`' {
                    inString = true
                    quoteChar = ch
                    result.WriteByte(ch)
                    i++
                    continue
                }
            } else {
                if ch == quoteChar {
                    inString = false
                    quoteChar = 0
                    result.WriteByte(ch)
                    i++
                    continue
                }
            }
            if !inString && ch == '#' {
                // check if followed by identifier
                j := i + 1
                if j < len(input) && (input[j] == '_' || (input[j] >= 'a' && input[j] <= 'z') || (input[j] >= 'A' && input[j] <= 'Z')) {
                    // start of identifier
                    start := j
                    for j < len(input) && (input[j] == '_' || (input[j] >= 'a' && input[j] <= 'z') || (input[j] >= 'A' && input[j] <= 'Z') || (input[j] >= '0' && input[j] <= '9') || input[j] == '!') {
                        j++
                    }
                    nameWithSuffix := input[start:j]
                    toString := false
                    name := nameWithSuffix
                    if strings.HasSuffix(name, "!") {
                        toString = true
                        name = name[:len(name)-1]
                    }
                    if val, ok := macroMap.Load(name); ok {
                        def := val.(MacroDef)
                        var expanded string
                        if len(def.Params) == 0 {
                            expanded = def.Template
                        } else {
                            // check for (
                            if j < len(input) && input[j] == '(' {
                                args, end := parseArgs(input, j)
                                // pf("produced args: %#v\n", args)
                                if end > j {
                                    // Expand macros in args before substitution
                                    for k := range args {
                                        args[k] = macroExpand(args[k])
                                        // pf("macroExpand produced: %#v\n", args[k])
                                    }
                                    // Handle varargs
                                    if def.HasVarargs {
                                        if len(args) < len(def.Params)-1 {
                                            // invalid, skip
                                            i++
                                            continue
                                        }
                                        varargs := args[len(def.Params)-1:]
                                        // pf("read varargs: %#v\n", varargs)
                                        args = args[:len(def.Params)-1]
                                        formattedArgs := make([]string, len(varargs))
                                        for k, a := range varargs {
                                            formattedArgs[k] = formatArg(a)
                                        }
                                        varargsStr := "[" + str.Join(formattedArgs, ",") + "]"
                                        // pf("generated varargs string: %#v\n", varargsStr)
                                        args = append(args, varargsStr)
                                    }
                                    if len(args) <= len(def.Params) {
                                        // Pad missing args with empty strings
                                        padded := false
                                        for len(args) < len(def.Params) {
                                            args = append(args, "")
                                            padded = true
                                        }
                                        if padded && def.HasVarargs {
                                            args[len(args)-1] = "[]"
                                        }
                                        expanded = substitute(def.Template, def.Params, args)
                                        j = end
                                    } else {
                                        // invalid args count, skip
                                        i++
                                        continue
                                    }
                                } else {
                                    // invalid args, skip
                                    i++
                                    continue
                                }
                            } else {
                                // no parens, use empty args if params
                                if len(def.Params) > 0 {
                                    args := make([]string, len(def.Params))
                                    if def.HasVarargs {
                                        args[len(args)-1] = "[]"
                                    }
                                    expanded = substitute(def.Template, def.Params, args)
                                } else {
                                    expanded = def.Template
                                }
                            }
                        }
                        // Apply toString if requested
                        if toString {
                            expanded = "`" + escapeQuotes(expanded) + "`"
                        }
                        result.WriteString(expanded)
                        changed = true
                        i = j
                        continue
                    }
                }
            }
            result.WriteByte(ch)
            i++
        }
        input = result.String()
        if !changed {
            break
        }
    }
    return input
}

type MacroDef struct {
    Params     []string
    Template   string
    HasVarargs bool
}

// parseMacroName parses name like "add(x,y...)" into "add", ["x","y"], true
func parseMacroName(name string) (string, []string, bool) {
    idx := str.Index(name, "(")
    if idx == -1 {
        return name, nil, false
    }
    base := name[:idx]
    if !str.HasSuffix(name, ")") {
        return name, nil, false // invalid, return as is
    }
    paramsStr := name[idx:]
    paramsStr = strings.TrimPrefix(paramsStr, "(")
    paramsStr = strings.TrimSuffix(paramsStr, ")")
    if paramsStr == "" {
        return base, []string{}, false
    }
    params := str.Split(paramsStr, ",")
    hasVarargs := false
    for i, p := range params {
        p = str.TrimSpace(p)
        if str.HasSuffix(p, "...") {
            if i != len(params)-1 {
                // varargs must be last
                return name, nil, false
            }
            p = p[:len(p)-3] // remove ...
            hasVarargs = true
        }
        params[i] = p
    }
    return base, params, hasVarargs
}

// macroDefine stores a macro
func macroDefine(name, value string, verbose bool) {
    base, params, hasVarargs := parseMacroName(name)
    def := MacroDef{Params: params, Template: value, HasVarargs: hasVarargs}
    if verbose {
        if _, ok := macroMap.Load(base); ok {
            pf("Warning: Redefining macro '%s'\n", base)
        }
    }
    macroMap.Store(base, def)
}

// macroUndefine removes a macro or all if name is empty
func macroUndefine(name string) {
    if name == "" {
        macroMap = sync.Map{} // reset all
    } else {
        base, _, _ := parseMacroName(name)
        macroMap.Delete(base)
    }
}

// isInt checks if string represents an integer
func isInt(s string) bool {
    if s == "" {
        return false
    }
    if s[0] == '-' || s[0] == '+' {
        s = s[1:]
    }
    for _, r := range s {
        if r < '0' || r > '9' {
            return false
        }
    }
    return s != ""
}

// isFloat checks if string represents a float
func isFloat(s string) bool {
    // Simple check for digits with optional decimal
    hasDot := false
    if s == "" {
        return false
    }
    if s[0] == '-' || s[0] == '+' {
        s = s[1:]
    }
    for _, r := range s {
        if r == '.' {
            if hasDot {
                return false
            }
            hasDot = true
        } else if r < '0' || r > '9' {
            return false
        }
    }
    return hasDot && s != "."
}

// isArrayLiteral checks if string looks like an array literal
func isArrayLiteral(s string) bool {
    return len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']'
}

// formatArg formats an arg for varargs array, preserving types where possible
func formatArg(arg string) string {
    unq := unquote(arg)
    if isInt(unq) || isFloat(unq) {
        return unq
    }
    if unq == "true" || unq == "false" {
        return unq
    }
    if isArrayLiteral(unq) {
        return unq
    }
    return fmt.Sprintf("%q", unq)
}

// processMacroPhrase executes macro define/undefine inline during phrasing
func processMacroPhrase(phrase Phrase) {
    tokens := phrase.Tokens
    if len(tokens) < 2 {
        return // malformed
    }
    i := 1 // after 'macro'
    verbose := false
    if i < len(tokens) && tokens[i].tokText == "!" {
        verbose = true
        i++
    }
    if i < len(tokens) && tokens[i].tokText == "list" {
        return
    }
    isDefine := false
    if i < len(tokens) {
        if tokens[i].tokText == "+" {
            isDefine = true
            i++
        } else if tokens[i].tokText == "-" {
            isDefine = false
            i++
        } else {
            return
        }
    }
    if isDefine {
        // Collect name until StringLiteral
        nameParts := []string{}
        for i < len(tokens) && tokens[i].tokType != StringLiteral {
            nameParts = append(nameParts, tokens[i].tokText)
            i++
        }
        name := strings.Join(nameParts, "")

        // Extract value from StringLiteral
        if i < len(tokens) && tokens[i].tokType == StringLiteral {
            value := tokens[i].tokText
            macroDefine(name, value, verbose)
        }
    } else {
        // Undefine: collect name as concatenation
        nameParts := []string{}
        for i < len(tokens) {
            nameParts = append(nameParts, tokens[i].tokText)
            i++
        }
        name := strings.Join(nameParts, "")
        macroUndefine(name)
    }
}

// ihelpPlugin handles "help plugin" command
func ihelpPlugin(args ...string) {
    if len(args) == 0 {
        // List all loaded libraries
        help_plugin("", "")
        pf("\nUsage: help plugin <library_name>\n")
        pf("       help plugin find <function_name>\n")
        pf("       help plugin batch <func1> <func2> ...\n")
        pf("       help plugin convert <c_declaration>\n")
        return
    }

    if args[0] == "find" {
        if len(args) < 2 {
            pf("Usage: help plugin find <function_name>\n")
            return
        }
        // Join remaining args to handle "c :: strlen" tokens -> "c::strlen"
        functionName := strings.Join(args[1:], "")
        help_plugin_find("", functionName)
        return
    }

    if args[0] == "batch" {
        if len(args) < 2 {
            pf("Usage: help plugin batch <func1> <func2> ...\n")
            pf("       help plugin batch <namespace>::\n")
            pf("       help plugin batch <pattern>      [#3]# Supports * wildcard[#-]\n")
            pf("Examples:\n")
            pf("  help plugin batch strlen strcmp malloc free\n")
            pf("  help plugin batch png::              [#3]# All functions in png library[#-]\n")
            pf("  help plugin batch c                  [#3]# All functions in c library[#-]\n")
            pf("  help plugin batch png::png_get_*     [#3]# All png getter functions[#-]\n")
            pf("  help plugin batch *alloc             [#3]# All allocation functions[#-]\n")
            return
        }
        help_plugin_batch(args[1:])
        return
    }

    if args[0] == "convert" {
        if len(args) < 2 {
            pf("Usage: help plugin convert <c_declaration>\n")
            pf("Example: help plugin convert \"size_t strlen(const char *s)\"\n")
            return
        }
        // Join all remaining args as the C declaration (in case it has spaces)
        cDeclaration := strings.Join(args[1:], " ")
        help_plugin_convert(cDeclaration)
        return
    }

    if len(args) != 1 {
        pf("Usage: help plugin <library_name>\n")
        pf("       help plugin find <function_name>\n")
        pf("       help plugin batch <func1> <func2> ...\n")
        pf("       help plugin convert <c_declaration>\n")
        return
    }
    help_plugin("", args[0])
}

// Helper functions for help plugin commands

// checkLibrariesLoaded checks if any C libraries are loaded and prints an error if not
func checkLibrariesLoaded() bool {
    if len(loadedCLibraries) == 0 {
        pf("[#1]No C libraries currently loaded.[#-]\n")
        pf("Load a library with: [#4]MODULE \"/path/to/lib.so\" as name[#-]\n")
        return false
    }
    return true
}

// getPlatformName returns a human-readable name for the current platform
func getPlatformName() string {
    switch runtime.GOOS {
    case "freebsd":
        return "FreeBSD"
    case "openbsd":
        return "OpenBSD"
    case "netbsd":
        return "NetBSD"
    case "dragonfly":
        return "DragonFly BSD"
    case "linux":
        return "Linux"
    default:
        return runtime.GOOS
    }
}

// parseQualifiedFunctionName parses a function name that may include a library namespace
// Returns (library, function) where library is empty string if no namespace is specified
func parseQualifiedFunctionName(name string) (library, function string) {
    if strings.Contains(name, "::") {
        parts := strings.SplitN(name, "::", 2)
        return parts[0], parts[1]
    }
    return "", name
}

// findFunctionInLibraries searches for a function in loaded libraries
// If targetLibrary is specified, searches only that library
// Returns the list of library names where the function was found, and the first library object
func findFunctionInLibraries(functionName, targetLibrary string) (foundLibraries []string, firstLib *CLibrary, err error) {
    if targetLibrary != "" {
        // Search only in the specified library
        lib, exists := loadedCLibraries[targetLibrary]
        if !exists {
            return nil, nil, fmt.Errorf("library '%s' is not loaded", targetLibrary)
        }
        if symbol, exists := lib.Symbols[functionName]; exists && symbol.IsFunction {
            return []string{targetLibrary}, lib, nil
        }
        return nil, nil, fmt.Errorf("function '%s' not found in library '%s'", functionName, targetLibrary)
    }

    // Search across all loaded libraries
    for libName, lib := range loadedCLibraries {
        if symbol, exists := lib.Symbols[functionName]; exists && symbol.IsFunction {
            foundLibraries = append(foundLibraries, libName)
            if firstLib == nil {
                firstLib = lib
            }
        }
    }

    if len(foundLibraries) == 0 {
        return nil, nil, fmt.Errorf("function '%s' not found in any loaded library", functionName)
    }

    return foundLibraries, firstLib, nil
}

// tryGenerateLIBDeclaration attempts to lookup a function signature and generate a LIB declaration
// Returns the LIB declaration string, the signature (if found), and any error
func tryGenerateLIBDeclaration(libName, functionName string, lib *CLibrary) (libDecl string, sig *FunctionSignature, err error) {
    sig, err = lookupFunctionSignature(functionName, lib)
    if err != nil || sig == nil {
        return "", nil, err
    }
    libDecl = generateLIBDeclaration(libName, functionName, sig)
    return libDecl, sig, nil
}

// printAccuracyDisclaimer prints the standard warning about auto-generated declarations
func printAccuracyDisclaimer() {
    pf("\n[#dim]⚠ Note: Auto-generated declarations may be inaccurate.[#-]\n")
    pf("[#dim]   Always verify against the library's documentation.[#-]\n")
}

// help_plugin displays information about loaded C libraries
func help_plugin(ns string, libraryName string) {
    if libraryName == "" {
        // List all loaded C libraries
        if len(loadedCLibraries) == 0 {
            pf("[#1]No C libraries currently loaded.[#-]\n")
            return
        }

        pf("[#4]Loaded C libraries:[#-]\n")
        for libName, lib := range loadedCLibraries {
            symbolCount := len(lib.Symbols)
            pf(sf("  [#6]%s[#-] -> [#2]%s[#-] [#dim](%d symbols)[#-]\n", libName, lib.Name, symbolCount))
        }
        pf("\nUse '[#4]help plugin <library_name>[#-]' for detailed information.\n")
        return
    }

    // Show specific library information
    lib, exists := loadedCLibraries[libraryName]
    if !exists {
        pf(sf("[#1]C library '%s' not found.[#-]\n", libraryName))
        return
    }

    pf(sf("[#4]C Library: %s[#-]\n", libraryName))
    pf(sf("Symbols found: [#6]%d[#-]\n", len(lib.Symbols)))

    if len(lib.Symbols) == 0 {
        pf("[#dim]No symbols discovered in this library.[#-]\n")
        return
    }

    // Categorize symbols using the new signature system
    var functions []*CSymbol
    var constants []*CSymbol
    var unsupported []*CSymbol

    for _, symbol := range lib.Symbols {
        if symbol.IsFunction {
            functions = append(functions, symbol)
        } else {
            if len(symbol.SupportNotes) > 0 && symbol.SupportNotes[0] == "[SUPPORTED: Constants will be available in future version]" {
                constants = append(constants, symbol)
            } else {
                unsupported = append(unsupported, symbol)
            }
        }
    }

    // Display functions
    if len(functions) > 0 {
        // Separate declared and undeclared functions
        var declaredFuncs []*CSymbol
        var undeclaredFuncs []*CSymbol

        for _, fn := range functions {
            if _, hasDeclared := GetDeclaredSignature(lib.Alias, fn.Name); hasDeclared {
                declaredFuncs = append(declaredFuncs, fn)
            } else {
                undeclaredFuncs = append(undeclaredFuncs, fn)
            }
        }

        // Display declared functions with full signatures
        if len(declaredFuncs) > 0 {
            pf("\n[#2]Declared Functions:[#-]\n")
            for _, fn := range declaredFuncs {
                declaredSig, _ := GetDeclaredSignature(lib.Alias, fn.Name)
                formattedSig := FormatDeclaredSignature(fn.Name, declaredSig)
                pf(sf("  [#4][declared][#-] [#6]%s[#-]\n", formattedSig))
            }
            pf("\n")
        }

        // Display undeclared functions as comma-separated list
        // If there are many undeclared functions, they're likely declared via macros we couldn't parse
        if len(undeclaredFuncs) > 0 {
            // If there are a huge number of undeclared functions (> 100), likely they're declared via macros
            // Show a summary instead of listing them all
            if len(undeclaredFuncs) > 100 {
                pf("[#2]Undeclared/Private Functions:[#-] [#dim]%d functions (likely declared via macros)[#-]\n\n", len(undeclaredFuncs))
            } else {
                pf("[#2]Undeclared/Private Functions:[#-] [#dim]")
                for i, fn := range undeclaredFuncs {
                    if i > 0 {
                        pf(", ")
                    }
                    pf(fn.Name)
                }
                pf("[#-]\n\n")
            }
        }
    }

    // Display declared constants from AUTO import
    autoConstants := GetModuleConstants(lib.Alias)
    if len(autoConstants) > 0 {
        pf("\n[#2]Declared Constants:[#-] [#dim]")

        // Sort constant names for consistent display
        names := make([]string, 0, len(autoConstants))
        for name := range autoConstants {
            names = append(names, name)
        }
        sort.Strings(names)

        // Display as comma-separated list with values
        for i, name := range names {
            if i > 0 {
                pf(", ")
            }
            val := autoConstants[name]
            // Format based on type
            switch v := val.(type) {
            case int, int64:
                pf(sf("%s=%v", name, v))
            case float64:
                pf(sf("%s=%.6g", name, v))
            case string:
                pf(sf("%s=%q", name, v))
            default:
                pf(sf("%s=%v", name, v))
            }
        }
        pf("[#-]\n\n")
    }

    // Display discovered macros from AUTO import (original source text)
    // Only show macros that are NOT already in constants (i.e., function-like macros, complex expressions)
    macros := GetModuleMacros(lib.Alias)
    if len(macros) > 0 {
        // Filter out macros that are already shown as constants
        filteredMacros := make(map[string]string)
        for name, value := range macros {
            // Only include if NOT in constants
            if _, isConstant := autoConstants[name]; !isConstant {
                filteredMacros[name] = value
            }
        }

        if len(filteredMacros) > 0 {
            pf("\n[#2]Discovered Macros:[#-]\n")

            // Sort macro names for consistent display
            names := make([]string, 0, len(filteredMacros))
            for name := range filteredMacros {
                names = append(names, name)
            }
            sort.Strings(names)

            // Display each macro on its own line with name and value
            for _, name := range names {
                value := filteredMacros[name]
                status := GetMacroEvalStatus(lib.Alias, name)

                // Try to get the original multi-line format (preserves backslash continuations)
                var displayValue string

                originalCMacrosLock.RLock()
                originalText, hasOriginal := moduleMacrosOriginal[lib.Alias][name]
                originalCMacrosLock.RUnlock()

                if hasOriginal {
                    // We have the original format - convert backslash continuations to newlines
                    // First, strip the #define directive from the first line
                    lines := strings.Split(originalText, "\n")
                    if len(lines) > 0 {
                        firstLine := lines[0]
                        // Strip "#define NAME(params)" or "#define NAME"
                        firstLine = strings.TrimSpace(firstLine)
                        firstLine = strings.TrimPrefix(firstLine, "#")
                        firstLine = strings.TrimSpace(firstLine)
                        firstLine = strings.TrimPrefix(firstLine, "define")
                        firstLine = strings.TrimSpace(firstLine)

                        // Extract just the value part (after name and optional params)
                        // For "pthread_cleanup_push(routine, arg) do { ...", we want "do { ..."
                        // Skip the macro name first
                        if idx := strings.IndexAny(firstLine, " \t("); idx != -1 {
                            if firstLine[idx] == '(' {
                                // Function-like macro: skip past parameter list
                                parenDepth := 0
                                i := idx
                                for i < len(firstLine) {
                                    if firstLine[i] == '(' {
                                        parenDepth++
                                    } else if firstLine[i] == ')' {
                                        parenDepth--
                                        if parenDepth == 0 {
                                            // Found the closing paren, skip to value after it
                                            rest := strings.TrimSpace(firstLine[i+1:])
                                            lines[0] = rest
                                            break
                                        }
                                    }
                                    i++
                                }
                            } else {
                                // Object-like macro: value starts after the space
                                lines[0] = strings.TrimSpace(firstLine[idx:])
                            }
                        }

                        // Convert backslash continuations to proper line breaks
                        var formattedLines []string
                        for _, line := range lines {
                            // Remove trailing backslash and whitespace
                            line = strings.TrimRight(line, " \t\r")
                            if strings.HasSuffix(line, "\\") {
                                line = strings.TrimSuffix(line, "\\")
                                line = strings.TrimRight(line, " \t")
                            }
                            // Trim leading whitespace but preserve relative indentation
                            if len(formattedLines) == 0 {
                                line = strings.TrimLeft(line, " \t")
                            }
                            if line != "" || len(formattedLines) > 0 {
                                formattedLines = append(formattedLines, line)
                            }
                        }

                        displayValue = strings.Join(formattedLines, "\n")
                    }
                } else {
                    // Fall back to the joined version
                    // For function-like macros, strip the "name(params)" prefix to avoid duplication
                    displayValue = value
                    if strings.HasPrefix(value, name+"(") {
                        // Find the end of the parameter list
                        parenDepth := 0
                        foundStart := false
                        endIdx := 0
                        for i, ch := range value[len(name):] {
                            if ch == '(' {
                                parenDepth++
                                foundStart = true
                            } else if ch == ')' {
                                parenDepth--
                                if foundStart && parenDepth == 0 {
                                    endIdx = len(name) + i + 1
                                    break
                                }
                            }
                        }
                        if endIdx > 0 && endIdx < len(value) {
                            // Extract just the body after "name(params) "
                            displayValue = strings.TrimSpace(value[endIdx:])
                        }
                    }
                }

                // Status indicators
                var indicator string
                switch status {
                case "evaluated":
                    indicator = "[#2]✓[#-] " // Green checkmark
                case "skipped":
                    indicator = "[#dim]○[#-] " // Gray circle
                case "failed":
                    indicator = "[#1]✗[#-] " // Red X
                default:
                    indicator = "[#dim]?[#-] " // Gray question mark
                }

                if displayValue == "" {
                    // Empty value (header guards, etc.)
                    pf(sf("  %s[#dim]%s[#-]\n", indicator, name))
                } else {
                    // For multi-line, show first line with indicator, rest indented
                    if strings.Contains(displayValue, "\n") {
                        lines := strings.Split(displayValue, "\n")
                        pf(sf("  %s[#dim]%s = %s[#-]\n", indicator, name, lines[0]))
                        for _, line := range lines[1:] {
                            if line != "" {
                                pf(sf("      [#dim]%s[#-]\n", line))
                            }
                        }
                    } else {
                        // Single line display
                        pf(sf("  %s[#dim]%s = %s[#-]\n", indicator, name, displayValue))
                    }
                }
            }
            pf("\n")
        }
    }

    // Display unsupported items
    if len(unsupported) > 0 {
        pf("[#1]Unsupported Features:[#-]\n")
        for _, item := range unsupported {
            pf(sf("  [#dim]%s[#-]\n", item))
        }
        pf("\n")
    }
}

// help_plugin_find searches for a function across all loaded C libraries
func help_plugin_find(ns string, functionName string) {
    if !checkLibrariesLoaded() {
        return
    }

    // Parse qualified function name (e.g., "png::some_function")
    targetLibrary, actualFunctionName := parseQualifiedFunctionName(functionName)

    if targetLibrary != "" {
        pf(sf("[#4]Searching for function: %s in library: %s[#-]\n", actualFunctionName, targetLibrary))
    } else {
        pf(sf("[#4]Searching for function: %s[#-]\n", actualFunctionName))
    }

    // Search for the function
    foundIn, firstLib, err := findFunctionInLibraries(actualFunctionName, targetLibrary)
    if err != nil {
        pf(sf("[#1]%s[#-]\n", err.Error()))
        if targetLibrary != "" {
            pf(sf("\n[#dim]Tip: Load it with: MODULE \"/path/to/lib.so\" as %s[#-]\n", targetLibrary))
        } else {
            pf("\n[#dim]Tip: Make sure the library containing this function is loaded.[#-]\n")
        }
        return
    }

    // Display found locations
    pf(sf("[#2]Found in %d librar%s:[#-]\n", len(foundIn), func() string {
        if len(foundIn) == 1 {
            return "y"
        }
        return "ies"
    }()))

    for _, libName := range foundIn {
        pf(sf("  • [#6]%s[#-]\n", libName))
    }

    // Try to lookup function signature from man pages
    platformName := getPlatformName()
    pf(sf("\n[#dim]Looking up function signature (%s man pages)...[#-]\n", platformName))

    _, sig, err := tryGenerateLIBDeclaration(foundIn[0], actualFunctionName, firstLib)

    if err == nil && sig != nil {
        // Successfully found and parsed signature
        pf("\n[#2]Found in man page:[#-]\n")
        pf(sf("  [#6]%s[#-]\n", sig.RawSignature))

        // Generate and display suggested LIB declarations for each library
        pf("\n[#4]Suggested LIB declaration:[#-]\n")
        for _, libName := range foundIn {
            libDecl := generateLIBDeclaration(libName, actualFunctionName, sig)
            pf(sf("  [#dim]%s[#-]\n", libDecl))
        }

        printAccuracyDisclaimer()

        // Show variadic note if applicable
        if sig.IsVariadic {
            pf("\n[#dim]Note: This function accepts variable arguments (...args)[#-]\n")
        }

        // Show manual reference for more details
        pf("\n[#4]For more details:[#-]\n")
        pf(sf("  • Run: [#6]man 3 %s[#-]\n", actualFunctionName))
        pf(sf("  • Online: [#6]%s[#-]\n", getPlatformManPageURL(actualFunctionName)))
    } else {
        // Signature lookup failed - fall back to manual guidance
        pf(sf("\n[#dim]Could not auto-lookup signature (%s)[#-]\n", err.Error()))

        // Show how to declare the function
        pf("\n[#4]To use this function, declare it with LIB:[#-]\n")
        for _, libName := range foundIn {
            pf(sf("  [#dim]LIB %s::%s(<params>) -> <return_type>[#-]\n", libName, actualFunctionName))
        }

        // Provide guidance on finding signatures
        pf("\n[#4]To find the function signature:[#-]\n")
        pf("  • Check the library's documentation\n")
        pf(sf("  • Run: [#6]man 3 %s[#-]\n", actualFunctionName))
        pf(sf("  • Search online: [#6]%s[#-]\n", getPlatformManPageURL(actualFunctionName)))

        pf("\n[#4]Example LIB declarations:[#-]\n")
        pf("  [#dim]LIB c::strlen(s:string) -> int[#-]\n")
        pf("  [#dim]LIB c::malloc(size:int) -> pointer[#-]\n")
        pf("  [#dim]LIB c::printf(fmt:string, ...args) -> int  [#3]# Variadic function[#-]\n")
    }
}

// help_plugin_batch processes multiple function names and generates LIB declarations
func help_plugin_batch(functionNames []string) {
    if !checkLibrariesLoaded() {
        return
    }

    // Reassemble function names from tokens (handles "c :: strlen" -> "c::strlen", "png_get_" + "*" -> "png_get_*", and "*" + "alloc" -> "*alloc")
    var reassembled []string
    i := 0
    for i < len(functionNames) {
        // Start building a function name
        name := functionNames[i]
        i++

        // Check if current token is "*" and needs to be joined with next token
        if name == "*" && i < len(functionNames) {
            name += functionNames[i]
            i++
        }

        // Check if next tokens are "::" and a name (forming namespace::function)
        for i+1 < len(functionNames) && functionNames[i] == "::" {
            name += "::" + functionNames[i+1]
            i += 2
        }

        // Check if next token is "*" (wildcard character that got tokenized separately)
        if i < len(functionNames) && functionNames[i] == "*" {
            name += "*"
            i++
        }

        if strings.TrimSpace(name) != "" && name != "::" {
            reassembled = append(reassembled, name)
        }
    }

    if len(reassembled) == 0 {
        pf("[#1]No valid function names provided.[#-]\n")
        return
    }

    // Expand wildcards (e.g., "png_get_*" or "c::*alloc")
    var expandedFunctions []string
    wildcardUsed := false
    for _, pattern := range reassembled {
        if !strings.Contains(pattern, "*") {
            // No wildcard, add as-is
            expandedFunctions = append(expandedFunctions, pattern)
            continue
        }

        wildcardUsed = true

        // Parse namespace if present (e.g., "png::png_get_*" or just "png_get_*")
        var targetLibrary string
        var funcPattern string

        if strings.Contains(pattern, "::") {
            parts := strings.SplitN(pattern, "::", 2)
            targetLibrary = parts[0]
            funcPattern = parts[1]
        } else {
            funcPattern = pattern
        }

        // Convert wildcard pattern to regex: replace * with .*
        regexPattern := "^" + strings.ReplaceAll(regexp.QuoteMeta(funcPattern), "\\*", ".*") + "$"
        re, err := regexp.Compile(regexPattern)
        if err != nil {
            pf(sf("[#1]Invalid wildcard pattern '%s': %v[#-]\n", pattern, err))
            continue
        }

        matched := 0
        if targetLibrary != "" {
            // Search only in specified library
            lib, exists := loadedCLibraries[targetLibrary]
            if !exists {
                pf(sf("[#1]Warning: Library '%s' not loaded, skipping pattern '%s'[#-]\n", targetLibrary, pattern))
                continue
            }

            for symbolName, symbol := range lib.Symbols {
                if !symbol.IsFunction {
                    continue
                }
                if re.MatchString(symbolName) {
                    expandedFunctions = append(expandedFunctions, targetLibrary+"::"+symbolName)
                    matched++
                }
            }
        } else {
            // Search all loaded libraries
            for libName, lib := range loadedCLibraries {
                for symbolName, symbol := range lib.Symbols {
                    if !symbol.IsFunction {
                        continue
                    }
                    if re.MatchString(symbolName) {
                        expandedFunctions = append(expandedFunctions, libName+"::"+symbolName)
                        matched++
                    }
                }
            }
        }

        if matched == 0 {
            pf(sf("[#1]Warning: No functions matched pattern '%s'[#-]\n", pattern))
        }
    }

    if wildcardUsed && len(expandedFunctions) > 0 {
        pf(sf("[#4]Wildcard expansion matched %d function(s)...[#-]\n\n", len(expandedFunctions)))
    }

    reassembled = expandedFunctions

    if len(reassembled) == 0 {
        pf("[#1]No functions to process after wildcard expansion.[#-]\n")
        return
    }

    // Special case: if only one argument and it's a namespace (e.g., "png::" or "png")
    // expand to all functions in that library
    // IMPORTANT: Skip this if wildcard expansion already ran to avoid double-expansion
    if !wildcardUsed && len(reassembled) == 1 {
        arg := reassembled[0]
        var libName string

        // Check if it ends with "::" (e.g., "png::")
        if strings.HasSuffix(arg, "::") {
            libName = strings.TrimSuffix(arg, "::")
        } else if !strings.Contains(arg, "::") {
            // Check if it's a library name without "::" (e.g., "png")
            if _, exists := loadedCLibraries[arg]; exists {
                libName = arg
            }
        }

        // If we detected a namespace/library, expand to all functions
        if libName != "" {
            lib, exists := loadedCLibraries[libName]
            if !exists {
                pf(sf("[#1]Library '%s' is not loaded.[#-]\n", libName))
                return
            }

            // Collect all function symbols from the library
            var allFunctions []string
            for symbolName, symbol := range lib.Symbols {
                if symbol.IsFunction {
                    allFunctions = append(allFunctions, libName+"::"+symbolName)
                }
            }

            if len(allFunctions) == 0 {
                pf(sf("[#1]No function symbols found in library '%s'.[#-]\n", libName))
                return
            }

            // Sort alphabetically for consistent output
            sort.Strings(allFunctions)

            pf(sf("[#4]Expanding namespace '%s' to %d function(s)...[#-]\n\n", libName, len(allFunctions)))
            reassembled = allFunctions
        }
    }

    pf(sf("[#4]Batch processing %d function(s)...[#-]\n\n", len(reassembled)))

    type BatchResult struct {
        FunctionName string
        LibraryName  string
        LibDecl      string
        Success      bool
        ErrorMsg     string
    }

    var results []BatchResult
    total := len(reassembled)

    // Process each function
    for idx, funcName := range reassembled {
        funcName = strings.TrimSpace(funcName)
        if funcName == "" {
            continue
        }

        // Show progress indicator
        progress := idx + 1
        percentage := int(float64(progress) / float64(total) * 100)

        // Truncate function name if too long for display
        displayName := funcName
        if len(displayName) > 50 {
            displayName = displayName[:47] + "..."
        }

        // Use \r to update in place with clear-to-end-of-line
        pf("\r[#dim][%d/%d] (%d%%) Processing: %s...[#CTE][#-]", progress, total, percentage, displayName)

        // Parse qualified function name
        targetLibrary, actualFunctionName := parseQualifiedFunctionName(funcName)

        // Find which library contains this function
        foundLibraries, firstLib, err := findFunctionInLibraries(actualFunctionName, targetLibrary)
        if err != nil {
            results = append(results, BatchResult{
                FunctionName: funcName,
                Success:      false,
                ErrorMsg:     "not found in loaded libraries",
            })
            continue
        }

        // Try to lookup function signature and generate LIB declaration
        libDecl, _, err := tryGenerateLIBDeclaration(foundLibraries[0], actualFunctionName, firstLib)
        if err != nil {
            results = append(results, BatchResult{
                FunctionName: funcName,
                LibraryName:  foundLibraries[0],
                Success:      false,
                ErrorMsg:     "signature lookup failed",
            })
            continue
        }

        results = append(results, BatchResult{
            FunctionName: actualFunctionName,
            LibraryName:  foundLibraries[0],
            LibDecl:      libDecl,
            Success:      true,
        })
    }

    // Clear progress line and add spacing
    pf("\r[#CTE]\n")

    // Display results
    successCount := 0
    failCount := 0

    // Count successes and failures
    for _, result := range results {
        if result.Success {
            successCount++
        } else {
            failCount++
        }
    }

    // Show successful conversions
    if successCount > 0 {
        pf(sf("[#2]✓ Successfully converted %d function(s):[#-]\n", successCount))
        pf("[#dim]Copy and paste these declarations into your script:[#-]\n\n")
        for _, result := range results {
            if result.Success {
                pf(sf("%s\n", result.LibDecl))
            }
        }
        pf("\n")
    }

    // Show failures
    if failCount > 0 {
        pf(sf("[#1]✗ Failed to convert %d function(s):[#-]\n", failCount))
        for _, result := range results {
            if !result.Success {
                pf(sf("  • [#6]%s[#-]: %s\n", result.FunctionName, result.ErrorMsg))
            }
        }
        pf("\n[#dim]Manually look up signatures for failed functions using:[#-]\n")
        pf("[#dim]  help plugin find <function_name>[#-]\n")
        pf("\n")
    }

    // Summary and disclaimer
    pf(sf("[#4]Summary:[#-] %d succeeded, %d failed\n", successCount, failCount))
    if successCount > 0 {
        printAccuracyDisclaimer()
    }
}

// help_plugin_convert converts a C function declaration to Za LIB format
func help_plugin_convert(cDeclaration string) {
    cDeclaration = strings.TrimSpace(cDeclaration)

    if cDeclaration == "" {
        pf("[#1]Error: No C declaration provided.[#-]\n")
        pf("Usage: help plugin convert <c_declaration>\n")
        pf("Example: help plugin convert \"size_t strlen(const char *s)\"\n")
        return
    }

    // Extract function name from declaration
    // C declarations have format: return_type function_name(params)
    // Find the function name (word before opening paren)

    openParenPos := strings.Index(cDeclaration, "(")
    if openParenPos == -1 {
        pf("[#1]Error: Invalid C declaration - missing '('[#-]\n")
        return
    }

    leftPart := cDeclaration[:openParenPos]
    leftWords := strings.Fields(leftPart)
    if len(leftWords) == 0 {
        pf("[#1]Error: Cannot extract function name[#-]\n")
        return
    }

    // Last word in leftPart is the function name (possibly with * prefix for pointer returns)
    lastWord := leftWords[len(leftWords)-1]
    functionName := strings.TrimPrefix(lastWord, "*")

    // Parse the C signature
    sig, err := parseCFunctionSignature(cDeclaration, functionName, "")
    if err != nil {
        pf("[#1]Error parsing C declaration:[#-] %v\n", err)
        pf("Declaration: %s\n", cDeclaration)
        return
    }

    // Generate LIB declaration with "c" as default library alias
    libDecl := generateLIBDeclaration("c", functionName, sig)

    pf("\n[#2]Converted C declaration:[#-]\n")
    pf("[#7]%s[#-]\n", cDeclaration)
    pf("\n[#2]Za LIB format:[#-]\n")
    pf("[#4]%s[#-]\n\n", libDecl)
}

// matchWildcard matches a string against a wildcard pattern
// Supports * as a wildcard for any sequence of characters
