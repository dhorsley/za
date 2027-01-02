---
title: "Za - The Za Programming Language Handbook"
author: "Daniel Horsley"
version: "1.3.0"
css: za.css
---
<div style="text-align:center; page-break-after: always;">

<br/>
<br/>
![ ](title-page.png)

#### A Practical Handbook for System Administrators

Daniel Horsley
<br/>

</div>

---

# Contents

## Preface

- About this book
- Who this book is for
- Conventions used
- Version coverage

## Part I - Getting Oriented
1. [What Za is (and is not)](#what-za-is-and-is-not)
2. [Running Za](#running-za)
3. [The REPL](#the-repl)

## Part II - Language Fundamentals
4. [Lexical structure](#lexical-structure)
5. [Literals and constants](#literals-and-constants)
6. [Variables and assignment](#variables-and-assignment)
7. [Typed declarations with `var`](#typed-declarations-with-var)

## Part III - Data Types and Structures
8. [Scalar types](#scalar-types)
9. [Arrays and multi-dimensional data](#arrays-and-multi-dimensional-data)
10. [Maps](#maps)
11. [Maps as sets](#maps-as-sets)
12. [Structs and anonymous structs](#structs-and-anonymous-structs)
13. [Struct-associated functions and `self`](#struct-associated-functions-and-self)
14. [Enums](#enums)

## Part IV - Expressions and Control Flow
15. [Expressions and operator precedence](#expressions-and-precedence)
16. [Operators Overview](#operators-overview)
17. [Conditionals](#conditionals)
18. [Loops](#loops)
19. [Case statements](#case-statements)

## Part V - Functional Data Processing
20. [Expression strings, `#`, and `$idx`](#expression-strings-and-idx)
21. [Map and filter operators (`->`, `?>`)](#map-and-filter-operators)
22. [Searching arrays (`find`, `where`)](#searching-arrays-find-where)

## Part VI - Functions, Modules, and Composition
23. [Functions (`def … end`)](#functions-def-end)
24. [Modules and namespaces](#modules-and-namespaces)

## Part VII - Errors, Debugging, and Safety
25. [Error handling philosophy](#error-handling-philosophy)
26. [Exceptions (`try … catch … then … endtry`)](#exceptions-try-catch-then-endtry)
27. [Enhanced error handling (`trap`, `error_*`)](#enhanced-error-handling-trap-error_)
28. [Debugger (how to use it)](#debugger)
29. [Profiler (how to interpret output)](#profiler)
30. [Security controls (`permit`)](#security-controls-permit)

## Part VIII - Concurrency
31. [Async execution (`async`, `await`)](#common-async-patterns)

## Part IX - Output and Presentation
32. [Program output (`print`, `println`)](#program-output-print-println)
33. [Inspection (`pp`) and tables (`table`)](#inspection-pp-and-tables-table)
34. [Array display controls (`array_format`, `array_colours`)](#array-display-controls-array_format-array_colours)
35. [ANSI colour/style macros](#ansi-colourstyle-macros)

## Part X - Standard Library Overview
36. [Library categories and discovery (`help`, `func`)](#library-categories-and-discovery)
37. [Category tour (representative idioms)](#category-tour-representative-idioms)
38. [Category samples](#category-samples)

## Part XI - Sysadmin Cookbook
39. [CLI data ingestion](#cli-data-ingestion)
40. [Disk and filesystem checks](#disk-and-filesystem-checks)
41. [Process and service inspection](#process-and-service-inspection)
42. [Network diagnostics](#network-diagnostics)
43. [Parallel host probing](#parallel-host-probing)
44. [Drift detection and set-based reasoning](#drift-detection-and-set-based-reasoning)

## Part XII - Logging
45. [Logging Overview](#logging-overview)
46. [Logging Configuration](#logging-configuration)
47. [Logging Architecture](#logging-architecture)

## Part XIII - Testing
48. [Testing Overview](#testing-overview)
49. [Test Blocks](#test-blocks)
50. [Test Behaviours](#test-behaviours)

## Part XIV - Prometheus Metrics
51. [Metrics Server](#metrics-server)
52. [Custom Script Metrics](#custom-script-metrics)

## Appendices

A. [Appendix A - Operator Reference](#appendix-a-operator-reference)

B. [Appendix B - Keywords Summary](#appendix-b-keywords-summary)

C. [Appendix C - Built-in Constants](#appendix-c-built-in-constants)

D. [Appendix D - Standard Library Categories](#appendix-d-standard-library-categories)

E. [Appendix E - Worked Example Script](#appendix-e-worked-example-script)

F. [Appendix F - C Library Imports (FFI)](#appendix-f-c-library-imports-ffi)

G. [Appendix G - RTUI Tutorial](#appendix-g-rtui-tutorial)

H. [Appendix H - RTUI Reference](#appendix-h-rtui-reference)

<div style="page-break-after: always;"></div>

# Preface

## About this book

Za is an interpreted language aimed primarily at:

- system administration
- diagnostics and inspection
- testing and harnessing tools
- one-off operational automation

Za is stable enough to run in production, but it is not designed as a framework language or a long-running service runtime. Its strengths are readability and portability.

## Who this book is for

The intended readership is **Linux system administrators**, from novice to expert. Existing programmers should also be able to use this book as a reliable syntax and behaviour reference.

## Version coverage

This text is written for **Za 1.3.0**.

---

# Part I — Getting Oriented

## 1. What Za is (and is not)

Za is a scripting language for people who need to maintain and monitor systems.
It can be used for glue scripts, test rigs, ad-hoc reporting, monitoring and many
small tasks that are in the scope of system administrators, SREs, developers
and others who are regularly expected to probe issues and generate state information.

It prioritises:

- **ease of maintenance**
- **rapid prototyping**
- **portability**

Za does not attempt to replace a general-purpose language for large services and
should be used cautiously in production environments.

## 2. Running Za

Za runs scripts and also provides interactive tooling.

Za is available for Linux-, BSD- and Windows-variants. The same features are available
across all platforms where allowed by the OS.

The interpreter also has a REPL with interactive help features.

Za can also start an optional Prometheus metrics exporter on a specified port using the
`-M` flag, or by setting the `ZA_PROMETHEUS` environment variable:

```bash
za -M 9091 script.za
ZA_PROMETHEUS=9091 za script.za
```

Access is controlled by the `ZA_PROMETHEUS_CIDR` environment variable (see Part XIV).

## 3. The REPL

The REPL is a workflow tool designed for prototyping, data exploration and system inspection.

You can use it as a shell, if desired, but this is not the intent of this interactive mode.

### 3.1 REPL Overview

The REPL provides several key capabilities that make it particularly effective for system administration tasks:

- **State persistence**: Variables and functions defined in one command remain available in subsequent commands
- **Inspectability**: You can examine any variable or expression at any time using built-in inspection tools
- **Integrated help**: Both general help and targeted library search are available without leaving the REPL
- **Macro support**: Create reusable command shortcuts for common operations
- **Startup configuration**: Customize your environment with automatic script execution
- **Shell integration**: Direct access to system commands while maintaining Za's data structures

### 3.2 Getting Started

Starting the REPL is simple:

```bash
$ za
```

Upon startup, you'll see the default prompt:

```text
>>
```

#### Customizing Your Environment

A useful REPL feature is the startup script. Create a file at `~/.zarc` to automatically configure your session. Here's a simplified one:

```za
# Set a basic prompt
prompt=">> "

# Define helpful macros
macro +ll `ls -la`
macro +df `df -h`

# Enable command fallback - this allows execution of shell commands
_=permit("cmdfallback",true)
```

The full example startup script in the Za repository demonstrates advanced features including:

- Custom prompts with git status and system information
- Environment-specific AWS profile handling
- Coloured system banners
- Complex macros for file listing and system monitoring

#### Display welcome message

```za
println "Za REPL ready. Type 'help' for assistance."
```

Now when you start `za`, your environment is automatically configured with your preferred prompt, modules, and helper macros.

### 3.3 Discovery and Help

Za provides built-in help and discovery mechanisms. Use the command-line help to see available options:

```bash
$ za -h
```

For discovering available functions and modules, use the built-in `help` command to browse by category, or press TAB in the REPL for completion of function names and variables. The generated library reference at [zalang.org/funpages](https://zalang.org/user/data/za/funpages/) provides a complete, searchable listing of all 600+ standard library functions. Examples in the `eg/` directory demonstrate real-world usage patterns.

### 3.4 Interactive Features

#### Command History

The REPL maintains a persistent command history across sessions:

```text
# History is automatically saved to ~/.za_history
# Navigate with up/down arrows
# Search history with ctrl-r (reverse search)
>> ctrl-r
(search): `ls`:
# Type to search, use arrows to navigate results
```

#### Line Editing

Interactive mode supports UTF-8 characters. Navigation keystrokes should be familiar from similar systems:

Standard arrow navigation works as expected

```za
ctrl-a  # Beginning of line
ctrl-e  # End of line
ctrl-u  # Delete to beginning
ctrl-k  # Delete to end
ctrl-c  # cancel the current line
ctrl-d  # end-of-input (end session, on an empty line)
ctrl-z  # suspend REPL to background
```

#### TAB Completion

Press TAB to complete standard-library function names, language keywords, and file/directory paths. The first TAB displays the list of matches above the input line; RIGHT/LEFT move the selector, ENTER accepts the selected match, and pressing SPACE accepts when only one match remains.

```text
>> prin<TAB>
# Shows: print, println, printn, printf
# (only standard library function names appear here)

>> /etc/pass<TAB>
# Completes to /etc/passwd
```

#### Autosuggestion

The REPL can offer fish-style history autosuggestion: as you type, the most likely continuation (the most recent history entry that starts with the typed text, otherwise a matching standard-library function or keyword) is shown dimmed in the input line. Press RIGHT or Ctrl-F to accept it, or keep typing to ignore it. When history has no match, the trailing token is completed against the current directory — fish-style, no `/` required — with literal, case-insensitive matching (a dot is a plain dot, not a wildcard); directories complete with a trailing slash.

```text
# Enable in ~/.zarc (or type it in the REPL)
_=autocomplete(true)

# Optional: set the suggestion colour, e.g. dark-grey
_=autocomplete_colours("[#7]")

# Type a prefix that matches a previous command, then press RIGHT (or Ctrl-F)
>> disk_use_
#        ↑ suggested tail shown dimmed; RIGHT fills it in
```

- `autocomplete(bool)` enables/disables the feature and returns the previous state; calling it with no argument returns the current state.
- `autocomplete_colours(string|[]string)` sets the colour code(s) used for the suggestion tail (each a `[#colour]` code, e.g. `[#7]` for grey) and returns the previous colours; no argument returns the current colours.
- The suggestion shows only while the caret is at the end of the input. It does not modify the input until accepted.
- **Word-wise accept**: `Alt-F` (or `Alt-Right`) accepts just the first word of the suggestion instead of the whole line, mirroring fish. When no suggestion is shown, `Alt-Right` moves the cursor forward one word.
- **Word motion**: `Shift-Left`/`Shift-Right` (and `Ctrl-Left`/`Ctrl-Right`, `Alt-Left`) move the cursor one word at a time instead of one character.
- **Fuzzy history search**: `Ctrl-R` searches history incrementally as you type. Matching is substring-first, then fuzzy subsequence — e.g. `gts` finds `git status`. `Up`/`Down` cycle the results, `Enter` accepts, `Ctrl-U` clears, a second `Ctrl-R` cancels.
- **Live syntax highlighting**: the typed input is colourised as you type — keywords bold-yellow, stdlib functions cyan, strings red, numbers blue, comments dimmed (matching the TAB completion popup palette). The `-c` (monochrome) flag disables it along with all other colour.
- **Command-position highlighting**: the first word of the line is treated as a command position. If it resolves to a real executable on `$PATH` (za's shell fallback), the line is treated as shell/mixed and words after `|`, `;`, `&`, `&&` and `||` become further command positions (the separators get the operator colour). A command-position word that is neither za syntax, a declared global/macro, nor on `PATH` is highlighted with the error colour — as is the command inside `` ${...} `` substitutions. Za-like positions (assignment targets, `name(...)` calls, `name[...]`) are never flagged.
- **Configurable colours**: `syntax_colours(map(...))` overrides any subset of the highlighting classes — `keyword`, `function`, `string`, `number`, `comment`, `variable`, `shellcommand`, `error`, `operator` — and returns the previous colours. No argument returns the current colours; `"reset"` restores the defaults; an empty colour disables a class.
- **TAB completion**: completing a single directory inserts the trailing slash automatically, so repeated TAB walks into subdirectories. Enable the grid **pager** view with `_ = tabpager(true)`: TAB then shows candidates in aligned columns (the typed prefix is underlined, directories get a `/`), with a status row (`N matches · page X/Y`) and a clipped description block for the selected entry. Navigate with `↑`/`↓` (vertical), `←`/`→` (horizontal), `PgUp`/`PgDn` and `Shift-Tab` (pages); `?` expands/collapses a long description — expanded, `PgUp`/`PgDn` scroll through it (status shows `desc X–Y/N`); `Enter` accepts (directory → append `/`). `tabpager()` returns the previous state; default off. Descriptions (`slhelp` actions) may span several lines via `\n` or `[#SOL]` breaks, and are always clipped to the pane budget — they never overflow it.

#### Multi-line Editor

For editing multi-line statements or pasting complex code blocks, press Ctrl+O to open the built-in multi-line editor. Pasting multi-line content into the single-line REPL input automatically switches to the multi-line editor. Compose code in the temporary buffer, then submit with Ctrl+D or cancel with Escape.

```text
>> ctrl-o
# Opens multi-line editor
# Type or paste multi-line code:
# def greet(name)
#     println "Hello, " + name
# end
# Ctrl+D to submit, Escape to cancel
```

### 3.5 REPL Macros

Macros provide powerful command shortcuts, particularly useful for repetitive system administration tasks.

#### Basic Macro Definition

```text
# Simple text replacement
macro +ps `ps aux | grep -v grep`

# Use in commands
>> #ps
# Expands to: ps aux | grep -v grep
```

#### Parameterized Macros

```text
# Macro with parameters
macro +ls(path) `ls -la {path}`

# Usage
>> #ls("/etc")
>> #ls("~")  # Home directory expansion works
```

#### Varargs and Advanced Features

```text
# Variable arguments with ...
macro +addall(base, ...) `$base + $1 + $2 + $3`

# Nested macro expansion
macro +complex `#addall(10, #ls("."), "extra")`

# Debug macro expansion - Shows expanded code before execution
>> #macro_name!
```

#### Macro Management

```za
# List all macros
macro

# Remove specific macro
macro -ls

# Remove all macros
macro -

# Verbose operations (when logging enabled, shows confirmation messages)
macro ! +test `echo "debug"`
# Output: Macro 'test' defined
```

### 3.6 REPL Workflow Examples

The REPL is ideal for prototyping and interactive data exploration. Test your commands interactively before incorporating them into scripts.

```text
# Filter system data for interesting entries
>> high_usage = disk_usage() ?> `#.usage_percent > 50`

# Examine results
>> println high_usage.pp
[
  {
    "available": 65881,
    "mounted_path": "/sys/firmware/efi/efivars",
    "path": "efivarfs",
    "size": 151464,
    "usage_percent": 56.50385570168489,
    "used": 85583
  }
]

# Create a quick report
>> foreach item in high_usage
>>     println "ALERT: {=item.path} at {=item.mounted_path} is {=item.usage_percent}"
>> endfor
ALERT: /dev/sda1 at /boot is 92%
ALERT: /dev/sda2 at / is 87%
```

#### System Inspection Workflow

```text
# Quick system overview
>> println sys_resources().pp
{
  "CPUCount": 20,
  "LoadAverage": [
    0.59,
    0.32,
    0.28
  ],
  "MemoryTotal": 32889544704,
  "MemoryUsed": 3189137408,
  "MemoryFree": 25005395968,
  "MemoryCached": 4691128320,
  "SwapTotal": 4294963200,
  "SwapUsed": 0,
  "SwapFree": 4294963200,
  "Uptime": 12977.04
}

# Network interface check
>> println pp(net_devices() ?> `#.name ~ "wlan"`)
[
  {
    "device_type": "1",
    "duplex": "",
    "enabled": true,
    "gateway": "192.168.1.1",
    "ip_addresses": [
      "192.168.1.16",
      "fe80::869e:56ff:fe34:d39d"
    ],
    "link_speed": "",
    "mac_address": "84:9e:56:34:d3:9d",
    "name": "wlan0",
    "operstate": "up"
  }
]
```

These patterns demonstrate how the REPL enables iterative development with immediate feedback, making it ideal for the exploratory nature of system administration work.

---

# Part II — Language Fundamentals

## 4. Lexical structure

- Comments begin with `#`.
- Identifiers are used for variables, functions, and type names.
- Whitespace is mostly insignificant, except in string literals.

## 5. Literals and constants

### 5.1 Strings

Za supports **double-quoted** strings and **backtick** strings. Both may span multiple source lines
and may contain interpolation.

Backticks are especially useful when you want to avoid escaping double quotes inside expression strings:

```za
expr = `#.replace("%","").as_int > 80`
```

You can also escape characters such as quotes/backticks within string literals. Similarly,
control codes such as line feed, tab and others may be expressed using escape sequences, in
the usual manner for C-like sprintf formatting.

Za also supports interpolation forms such as `{...}` and `{=...}` (interpolation can be enabled/disabled via policy controls).

- `{varname}` — substitute a variable: `"hello {name}"`
- `{=expr}` — evaluate an expression: `"{=1 + 2}"`
- `{varname:fmt}` — format a variable : `"{n:04d}"`, `"{cost:.2f}"`, `"{n:08x}"`
- `{=expr:fmt}` — format an expression result : `"{=1+2:04d}"`, `"{=255:08x}"`

Format specs are Go `fmt.Sprintf` verbs without the leading `%` (e.g. `d`, `f`, `.2f`, `02d`, `x`, `08x`). Ternary expressions work inside `{=...}`; when mixing ternary with a format spec, wrap in parens for clarity: `{=(a > b ? c : d):.2f}`.

### 5.2 Numeric literals

Numeric literal type is determined by suffix and decimal point:

- `10` → int
- `10.0` or `10f` → float (64-bit)
- `1.5h` → float32 (32-bit)
- `10n` → bigi
- `10.5n` → bigf

Integer base prefixes are supported:

- `x = 0xFF`
- `y = 0o755`
- `z = 0b1010`

### 5.3 Built-in constants

Za provides only:

- `true`, `false`
- `nil`
- `NaN`

## 6. Variables and assignment

### 6.1 Implicit creation

Most variables are created by assignment:

```za
x = 10
name = "db1"
```

With implicit creation, there is no fixed type for the variable, but using it
in invalid combinations with operators will report run-time errors.

In the event that you wish to catch these type errors earlier, you can also
declare a variable using the VAR statement:
e.g.

```za
var x int = 10
```

Using VAR in this way will:

- fix the type and, optionally, set the value.
- raise an error if the value assigned (during declaration or after) is of
   an incompatible type.
- prevent re-typing of the variable (and report if this is attempted).

To re-type that variable locally you would first have to UNSET the variable.

### 6.2 Auto-vivification (assignment-driven)

Auto-vivification is an assignment feature: assigning through an access path
creates intermediate containers as needed. This enables concise construction
of nested structures without pre-allocation boilerplate.

### 6.3 Global mutation is explicit (`@`)

To modify a global variable from inside a function, use `@`. Example pattern:

```za
def q()
    @a = true
end
```

Without `@`, assignment targets local scope.

### 6.4 Read-only bindings and module state (`const`, `static`)

`const` declares a read-only binding. It requires an initializer and is
shallow: reassigning the binding is an error, while mutable contents of a
map/array/struct value can still be modified through the binding.

```za
const LIMIT = 10
const MAX int = 100

const cfg map = map(.mode "fast")
cfg["mode"] = "safe"     # contents mutable
# cfg = map()            # error: const binding
```

`static` declares persistent namespace-scoped state. It is valid at module
top level and is shared by every function in that namespace for the lifetime of
the process. `static` is mutable; `static const` is read-only. `static` is not
allowed inside functions or in standalone scripts (use `global` for
process-wide main state). A module's active namespace starts as its import
alias and can be changed with `NAMESPACE`; multiple module files using the same
`NAMESPACE` share that namespace's static state. Redeclaring an existing static
in the same namespace is an error (as with `var`/`global`); mutable statics can
be cleared with `UNSET`, while `static const` cannot.

```za
# counter.mod
static count int = 0
static const STEP = 1
static cache map

def bump()
    count = count + STEP
    return count
enddef
```

Other modules access static bindings through the namespace, or bare after
`USE +namespace` for reads:

```za
MODULE "./counter.mod" AS counter
println counter::bump()
counter::count = 10       # external writes require the namespace (not const)
println counter::count
use +counter
println count             # bare read through USE chain
```

`global const` creates a read-only process-wide binding:

```za
global const ROOT = "/opt/za"
```

Assignment to a declared static (including `x = x + 1`, `x += 1`, and
`x++`/`x--`) is automatically synchronized across async tasks. Reads of statics
are synchronized and `static const` bindings are immutable once initialized. Automatic locking is
per assignment only: multi-statement invariants, mutating containers through
an alias, FFI `mut` memory, and operations spanning `await` still require
explicit named locks (`lock`/`unlock`/`trylock`). Do not pass a `const`
binding as a `mut` FFI argument.

## 7. Typed declarations with `var`

Za is dynamically typed by default. `var` is used when you want explicit intent:

### 7.1 Scalars and structs

```za
var z int
var x float32
var user struct_user
var cow,pig,sheep animal
```

Namespaced struct types are supported:

```za
var x ea::type_struct
```

### 7.2 Fixed-size arrays (usual pattern)

Fixed-size arrays use:

```za
var arr [1000] int
```

Multi-dimensional fixed arrays are also supported:

```za
var grid [2][3]int
```

### 7.3 Multi-dimensional dynamic arrays

```za
var matrix [][]int
var cube [][][]string
```

Dynamic arrays will be resized on demand on out-of-bounds assignment.

### 7.4 Global declarations with `global`

`global` works like `var` but creates a variable that is accessible from
any scope, including other modules and functions. Use it for shared state
that needs to be visible across your project.

```za
global config_version int = 1
global tile_data [256]float
```

Once declared, a global can be written from anywhere using the `@` prefix:

```za
@config_version = 2
```

Like `var`, `global` supports comma-separated names, typed arrays, structs,
and default values:

```za
global a, b int
global names [10]string
```

---

# Part III — Data Types and Structures

## 8. Scalar types

Za provides the scalar types used most often in operational scripting:

- `int`, `uint`, `byte`
- `float`, `float32`
- `bigi`, `bigf`
- `string`, `bool`
- `any`

Narrow integer widths `int8`, `int16`, `int32`, `uint8`, `uint16`, and `uint32`
are also available for typed variables, slices, and function parameters.
Numeric operators and math functions accept all of the primitive numeric
widths; `float32` values stay `float32` for arithmetic and trig functions when
mixed only with integers (mixing with `float64` promotes to `float64`).
Narrow integer arithmetic promotes operands to `int`; assignment to a typed
narrow variable converts the result back to the declared width.

## 9. Arrays and multi-dimensional data

Arrays may be dynamic or fixed-size. Nested arrays represent multi-dimensional data. The array library provides 23 functions for creation, manipulation, searching, and analysis.

### 9.1 Array Creation Functions

Create arrays with specific patterns and dimensions:

```za
# zeros - create zero-filled arrays
z1d = zeros(5)              # [0, 0, 0, 0, 0]
z2d = zeros(2, 3)           # [[0,0,0], [0,0,0]]
z3d = zeros(2, 2, 2)        # 2x2x2 cube of zeros

# ones - create one-filled arrays
o1d = ones(4)               # [1, 1, 1, 1]
o2d = ones(3, 2)            # [[1,1], [1,1], [1,1]]

# identity - create identity matrix
i3 = identity(3)            # [[1,0,0], [0,1,0], [0,0,1]]

# reshape - change array dimensions
flat = [1, 2, 3, 4, 5, 6]
mat = reshape(flat, [2, 3]) # [[1,2,3], [4,5,6]]

# flatten - convert multi-dim to 1D
nested = [[1, 2], [3, 4], [5, 6]]
flat = flatten(nested)      # [1, 2, 3, 4, 5, 6]
```

### 9.2 Array Search and Selection

Find elements and extract values based on conditions:

```za
# argmax/argmin - find index of max/min value
arr = [1, 5, 3, 9, 2]
max_idx = argmax(arr)       # 3 (index of value 9)
min_idx = argmin(arr)       # 0 (index of value 1)

# find - locate indices of elements matching a condition
nums = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
find(nums, "#>5")           # [5, 6, 7, 8, 9] - indices where value > 5
find(nums, "#%2==0")        # [1, 3, 5, 7, 9] - indices of even values
find(nums, 5)               # [4] - index where value equals 5

# find with map data
people = [
    map(.name "Alice", .age 25, .salary 50000),
    map(.name "Bob", .age 30, .salary 60000)
]
find(people, "#.age>28")    # [1] - indices where age > 28

# where - conditional selection (returns values, not indices)
where(nums, "#>5")          # [6, 7, 8, 9, 10] - values > 5
where(nums, "#%2==0", 99, 0) # Replace even with 99, odd with 0
```

### 9.3 Array Combination Functions

Join and stack arrays together:

```za
# concatenate - join arrays along existing axis
a = [1, 2, 3]
b = [4, 5, 6]
concatenate(a, b)           # [1, 2, 3, 4, 5, 6] - default

mat1 = [[1, 2], [3, 4]]
mat2 = [[5, 6], [7, 8]]
concatenate(mat1, mat2, 1)  # [[1,2,5,6], [3,4,7,8]] - horizontal

# stack - create new axis
stack(a, b)                 # [[1,2,3], [4,5,6]] - vertical
stack(a, b, 1)              # [[1,4], [2,5], [3,6]] - horizontal

# squeeze - remove singleton dimensions
single_row = [[1, 2, 3]]    # 1x3 matrix
squeeze(single_row)         # [1, 2, 3] - becomes 1D
```

### 9.4 Statistical Operations

Compute aggregates and statistics across arrays:

```za
# Basic statistics (flatten all dimensions)
data = [1, 2, 3, 4, 5]
mean(data)                  # 3.0
std(data)                   # ~1.414
variance(data)              # 2.0
median(data)                # 3
prod(data)                  # 120

# Axis-aware operations
matrix = [[1, 2, 3],
          [4, 5, 6],
          [7, 8, 9]]

mean(matrix, 0)             # [4, 5, 6] - column means
mean(matrix, 1)             # [2, 5, 8] - row means
sum(matrix, 0)              # [12, 15, 18] - column sums
sum(matrix, 1)              # [6, 15, 24] - row sums

# keepdims parameter preserves dimensions
mean(matrix, 0, true)       # [[4, 5, 6]] - keeps 2D shape
```

### 9.5 Linear Algebra Operations

Matrix decomposition and analysis:

```za
# Matrix properties
mat = [[1, 2], [3, 4]]
trace(mat)                  # 5 (sum of diagonal: 1 + 4)
det(mat)                    # -2.0 (determinant)
rank(mat)                   # 2 (number of independent rows/cols)

# identity - create identity matrix
i3 = identity(3)            # [[1,0,0], [0,1,0], [0,0,1]]

# inverse - compute matrix inverse
inv = inverse(mat)          # [[-2, 1], [1.5, -0.5]]

# Use det_big and inverse_big for higher precision
det_big(mat)                # -2 (arbitrary precision)
inv_big = inverse_big(mat)  # High precision inverse

# Example with 3x3 matrix
mat3 = [[2, 0, 0],
        [0, 3, 0],
        [0, 0, 4]]
det(mat3)                   # 24 (2 * 3 * 4)
trace(mat3)                 # 9 (2 + 3 + 4)
```

See Section 22 for detailed condition syntax in `find()` and `where()`.
See Appendix A for the complete list of all array functions.

## 10. Maps

Map literals use a dotted-key form:

```za
m = map(.host "localhost", .port 5432)
```

Maps are used for:

- configuration/data storage
- options to library calls
- semi-structured records
- sets (keys only)

## 11. Maps as sets

A map can represent a set using its keys. Set algebra operators apply to maps, which may be hierarchical or flat:

- union: `|`
- intersection: `&`
- difference: `-`
- symmetric difference: `^`

Predicate functions for relationships:

- `is_subset(a, b)`
- `is_superset(a, b)`
- `is_disjoint(a, b)`

Use operators when you want a resulting set, and predicate functions when you want a relationship test.

## 12. Structs and anonymous structs

### 12.1 Defining structs

```za
struct person
    name string [ = "default_value" ]
    age  int    [ = default_value ]
endstruct
```

Field names are normalised (you do not need to capitalise struct field names).

You may declare a variable of a struct type using

`var variable_name struct_name`

The variable will receive any default values you set during struct definition (or
zero-like defaults if no defaults were provided).

You can manipulate fields of the struct through dotted access, e.g.:

```za
var p person
p.name = "Billy"
p.age  = 42
```

### 12.2 Struct literals

Struct instances may also be created using constructor-style syntax and field initialisers (as shown in examples):

```za
p1 = person("Alice",30)
p2 = person(.name "Bob", .age 21)
```

### 12.3 Anonymous structs

Anonymous structs are created with `anon(...)`:

```za
x = anon(.device device, .usage usage)
```

Use them when you want record-like data without declaring a named struct type.

## 13. Struct-associated functions and `self`

Structs may contain function definitions, supporting a lightweight method-like scheme.

Inside a struct-associated function, `self` refers to the current instance, and fields may be read/updated via `self.field`.

## 14. Enums

Za has an `enum` statement for defining enums at global or module scope. There is one
predefined enum: `ex`, containing default exception categories.

An enum is defined like this:

```za
enum enum_name ( enum_name_1 [ = value1 ] [ , ... , enum_name_N [ = valueN ] ] )
```

Setting a value with = sets the current auto-incrementing value. This means that
you should always set a value for non-integer enum values.

---

# Part IV — Expressions and Control Flow

## 15. Expressions and precedence

Za defines operator precedence in the interpreter. Notable points:

- arithmetic binds tighter than comparisons
- comparisons bind tighter than boolean `and/or`
- the ternary operator (`?:`) binds looser than `&&`/`||`/comparisons (C-like),
   so `a && b ? x : y` evaluates as `(a && b) ? x : y`
- mapping/filtering (`->`, `?>`) bind relatively loosely (near assignment),
   which is intentional for readability of pipelines
- you may occasionally need to avoid UFCS syntax due to this

## 16. Operators (overview)

**Comprehensive operator coverage for system administration tasks.**

Za provides a rich set of operators that cover everything from basic arithmetic to advanced string manipulation and file operations. These operators are designed to make common system administration tasks concise and readable.

### 16.1 Arithmetic Operators

The standard arithmetic operators work with both integers and floating-point numbers:

```za
# Basic arithmetic
result = 10 + 5        # 15
difference = 20 - 8    # 12
product = 6 * 7        # 42
quotient = 15 / 3      # 5.0
remainder = 17 % 5     # 2
power = 2 ** 8         # 256

# Floating-point operations
pi_approx = 22 / 7     # 3.142857...
area = 3.14159 * radius ** 2

# System administration examples
cpu_cores = 4
total_threads = cpu_cores * 2  # Hyperthreading
memory_gb = 16
memory_mb = memory_gb * 1024    # Convert to MB
disk_usage_percent = as_float(used_space / total_space) * 100
```

### 16.2 Comparison Operators

Comparison operators return boolean values and are essential for conditional logic:

```za
# Numeric comparisons
if cpu_usage > 80.0
    alert("High CPU usage")
endif

if memory_available < 1024  # Less than 1GB
    alert("Low memory")
endif

# String comparisons
if hostname == "web-server-01"
    role = "web"
endif

if version != "latest"
    update_available = true
endif

# System administration examples
if disk_usage_percent >= 90
    cleanup_old_logs()
endif

if response_time <= 100  # milliseconds
    service_status = "good"
endif

if load_average >= cpu_cores
    scale_horizontal()
endif
```

### 16.3 Boolean Operators

Za provides both word-based and symbol-based boolean operators:

```za
# Word-based operators (more readable)
if user_exists and password_valid
    grant_access()
endif

on backup_failed or disk_full do send_alert()

if not service_running
    start_service()
endif

# Symbol-based operators (concise)
user = get_env("USER")
pass = get_env("PASSWORD")
debug = get_env("DEBUG")
verbose = get_env("VERBOSE")

if user != "" && pass != ""
    authenticate()
endif

if debug == "true" || verbose == "true"
    enable_logging()
endif

service_active = get_env("SERVICE_ACTIVE")
if service_active != "true"
    restart_service()
endif

# System administration examples
if file_exists(config) and permissions_ok(config)
    load_config(config)
endif

if morning_hours or weekend
    backup_mode = "full"
else
    backup_mode = "incremental"
endif
```

### 16.4 Bitwise Operators

Bitwise operators are useful for working with file permissions, network masks, and flags:

```za
# File permission manipulation
read_write = 0o666
executable = read_write | 0o111  # Add execute permission

# Permission checking
if file_mode & 0o111  # Check if executable
    file_type = "executable"
endif

# Network operations
network_mask = 0xFFFFFF00
network_part = ip_address & network_mask

# Flag operations
backup_flags = 0
backup_flags = backup_flags | 0x01  # Enable compression
backup_flags = backup_flags | 0x02  # Enable encryption

if backup_flags & 0x01
    use_compression = true
endif
```

### 16.5 Set Operators on Maps

Set operators work on maps to combine, intersect, and subtract key-value pairs:

```za
# Configuration merging
default_config = map(.port 8080, .timeout 30, .debug false)
user_config = map(.timeout 60, .debug true)
final_config = default_config | user_config
# Result: {"port": 8080, "timeout": 60, "debug": true}

# Finding common configuration
required_keys = map(.host "localhost", .port 8080)
provided_keys = map(.host "localhost", .port 8080, .ssl true)
common = required_keys & provided_keys
# Result: {"host": "localhost", "port": 8080}

# Removing unwanted settings
base_config = map(.user "admin", .pass "secret", .host "db")
sanitized = base_config - map(.pass "secret")
# Result: {"user": "admin", "host": "db"}

# System administration examples
server_defaults = map(.cpu_limit "2", .memory "4G", .disk "20G")
override_config = map(.memory "8G", .disk "50G")
final_config = server_defaults | override_config
```

### 16.6 Range Operator

The range operator `..` creates numeric ranges useful for loops and indexing:

```za
# Basic ranges
numbers = 1..10        # [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]

# System administration examples
#  - many of these can be done in alternate ways

# Port checking using shell commands (you would normally use a lib call for this)
open_ports=[]
foreach port in 8000..8005
    port_check = ${nc -z localhost {port} 2>&1}
    # Empty output means port is open
    on port_check.len == 0 do open_ports=concat(open_ports,port)
endfor

# Process multiple log files
foreach day in 1..31
    log_file = "/var/log/app-{day}.log"
    on is_file(log_file) do process_log(log_file)
endfor

# Generate server names
foreach i in 1..5
    server_name = "web-server-{i}"
    create_server(server_name)
endfor
```

### 16.7 Regex Match Operators

Za provides several regex operators for pattern matching:

```za
# Case-sensitive match (for this you would normally just do file_type = $pe filename)
if filename ~ "\\.log$"
    file_type = "log"
endif

# Case-insensitive match
if hostname ~i "^web"
    server_role = "web"
endif

# System administration examples
if log_line ~ "ERROR"
    error_count += 1
endif

if user_agent ~i "bot|crawler|spider"
    traffic_type = "automated"
endif
```

### 16.8 Path Unary Operators

Path operators provide convenient file system path manipulation:

```za
filepath = "/home/user/documents/report.txt"

# $pa - absolute path
path = $pa filepath        # "/home/user/documents"

# $pp - parent path
parent = $pp filepath          # "/home/user"

# $pb - Base name (filename)
basename = $pb filepath       # "report.txt"

# $pn - Name without extension
name = $pn filepath           # "report"

# $pe - Extension
extension = $pe filepath      # "txt"
```

### 16.9 String Transform Operators

String operators provide common text transformations:

```za
text = "Hello World"

# $uc - Uppercase
upper = $uc text              # "HELLO WORLD"

# $lc - Lowercase
lower = $lc text              # "hello world"

# $st - String trim (both ends)
trimmed = $st "   spaced   "      # "spaced"
# $lt and $rt also exist for left trim and right trim
```

### 16.10 File I/O Operators

File operators make reading and writing files concise:

```za
# $in - Read file contents
config_content = $in "/etc/app/config.json"
log_data = $in "/var/log/system.log"

# $out - Write to file
"New config content" $out "/tmp/new_config.json"
log_entry $out "/var/log/app.log"

# System administration examples
# Read configuration
db_config = json_decode($in "/etc/database/config.json")

# Write backup
current_config $out "/backup/config-{=date()}.json"

# Process configuration files - you could also use glob() for this
foreach config_file in dir("/etc/app",".*.conf")
    content = $in config_file.name
    processed = process_config(content)
    processed $out "/tmp/processed_{=$pb config_file}"
endfor
```

### 16.11 Shell Execution Operators

Shell operators enable system command execution:

```za
# | - Pipe to shell (discard output)
| mkdir -p /tmp/backup

# Capture output
files =| ls -la /var/log
disk_usage =| df -h /

# Process monitoring - there are other ways of doing this
if ${pgrep mysqld} == ""
    | systemctl start mysql
endif

# Log analysis
error_count = ${grep -c ERROR /var/log/app.log} . as_int
if error_count > 100
    send_alert("Too many errors in logs")
endif
```

These operators provide a comprehensive toolkit for system administration tasks, making Za scripts concise, readable, and powerful for managing complex system operations.

### 16.1 Numeric Clamping with `[start:end]`

Za provides a clamping operator for constraining numeric values within specified ranges. This is particularly useful for data validation, normalization, and ensuring values stay within acceptable bounds.

#### Clamping Syntax

```za
result = value[start:end]
```

The expression returns:

- `start` if `value < start`
- `end` if `value > end`
- `value` if `start ≤ value ≤ end`

#### Type Inference

- If clamping occurs, **result has the same type as the clamping bound** (`start` or `end`)
- If `value` lies within range, result has the same type as `value`

#### Partial Clamping

Either bound may be omitted:

```za
# Only upper bound
percentage = score[:100]

# Only lower bound
temperature = [-10:]

# No clamping (full range)
normal_range = [0:100]
```

#### Practical Examples

```za
# Basic clamping
sensor_reading = 127
normalized = sensor_reading[0:255]  # Clamps to 0-255 range
percentage = 85[0:100]              # Stays at 85
overflow = 300[0:255]               # Clamped to 255

# Type handling
float_value = 4.7[3.0:5.0]          # Result: 4.7 (within range)
int_clamped = 5.7[3:5]              # Result: 5 (int, clamped to upper bound)

# Configuration bounds
cpu_usage = current_cpu[0f:100f]  # Normalize CPU percentage
memory_usage = current_mem[0f:1f] # Normalize to 0-100% range
```

#### Use Cases for System Administration

```za
# Network latency normalization
latency_ms = ping_time[0:5000]      # Clamp to reasonable network range

# File size validation
file_size_mb = file_size[0:10240]   # Max 10GB in MB

# Process priority adjustment
priority = nice_level[-20:19]       # Valid nice range

# Temperature monitoring - not sure why you would enforce this, but...
temp_celsius = sensor_temp[-40:125] # Operating range for server room
```

This clamping syntax reuses Za's range-like brackets `[:]` but provides distinct behaviour for numeric types compared to array slicing.

## 17. Conditionals

Block conditional:

```za
if condition
    # action
[ else if other_condition
    # action ]
[ else
    # action ]
endif
```

`else if` chains additional conditions without nested `endif` blocks. You can have any number of `else if` clauses between the initial `if` and the final `else`.

Single-statement guard:

```za
on condition1 do break
on condition2 do println "ok"
# etc
```

Statement-modifier conditionals on `break`, `continue`, and `return`:

```za
break if condition
continue if condition
return value if condition
return if condition, value1, value2
```

`on … do` executes exactly one statement when condition is true.

## 18. Loops

Counted loop:

```za
for i=0 to 10
    println i
endfor
```

-or-

```za
# c-like for construct - each term is optional
for i=0, i<=10, i++
    println i
endfor
```

Container iteration:

```za
foreach item in items
    println item
endfor
```

Loop control:

```za
break [ construct_type ]
break if condition
continue
continue if condition
```

## 19. Case statements

The CASE construct is written as a switch-like variant.
It also allows for pattern matching:

```za
case [expression]
[is expression_value
    # action
    ]
[has condition_expression
    # action
    ]
[contains "regex_match"
    # action
    ]
    .
    .
[or
    # default action
    ]
endcase
```

---

# Part V — Functional Data Processing

## 20. Expression strings, `#`, and `$idx`

Za uses expression strings in several places:

- filter operator `?>`
- map operator `->`
- array search functions `find()` and `where()`

Substitution phrases:

- `#` → current element value
- `$idx` → index/key (for maps, `$idx` is always a string; map keys are always strings)

Use backticks for clarity when the expression contains quotes.

## 21. Map and filter operators

Filter:

```za
bad = rows ?> `#.UsePercent.replace("%","").as_int > 80`
```

Map:

```za
names = users -> `#.name`
```

## 22. Searching arrays (`find`, `where`)

Both functions use the same expression engine for consistent condition syntax. `find()` returns indices matching a condition, while `where()` returns the matching values.

**Basic usage:**

```za
# find - returns indices of matching elements
nums = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
find(nums, "#>5")           # [5, 6, 7, 8, 9] - indices where value > 5
find(nums, "#%2==0")        # [1, 3, 5, 7, 9] - indices of even values

# where - returns the values themselves
where(nums, "#>5")          # [6, 7, 8, 9, 10] - values > 5
where(nums, "#%2==0")       # [2, 4, 6, 8, 10] - even values
```

**Condition syntax:**

- `#` = current element value
- `$idx` = current index position
- `.field` = map/struct field (e.g., `#.age > 28`)
- `.nested.field` = nested access (e.g., `#.dept.budget`)
- Operators: `>`, `<`, `==`, `!=`, `>=`, `<=`, `and`, `or`, `%` (modulo)
- String patterns: `~` regex match

**Advanced examples:**

```za
# Numeric comparisons
find(nums, "#>5")              # Greater than
find(nums, "#>=5 and #<=8")    # Range

# Index-based conditions
find(nums, "$idx>5")           # Elements at index > 5
find(nums, "$idx%2==0")        # Elements at even indices

# With map data
rows = [map(.MountedOn "/"), map(.MountedOn "/boot")]
idx = rows.find(`#.MountedOn=="/"`)     # [0]
sel = rows.where(`#.MountedOn~"^/b"`)   # [map(...)] - /boot match

# Nested map field access
employees = [
    map(.name "Alice", .dept map(.name "Eng", .budget 100000)),
    map(.name "Bob", .dept map(.name "Sales", .budget 75000))
]
find(employees, "#.dept.budget>80000")  # [0]

# Replacement with where
where(nums, "#>5", 99, 0)    # Replace >5 with 99, else 0
```

See Section 9 for comprehensive array library function examples.

---

# Part VI — Functions, Modules, and Composition

## 23. Functions (`def … end`)

```za
def f(x)
    return x*2
end
```

`return` may be used without a value.
`return` may also return multiple values (comma separated expressions).

Conditional return (statement-modifier form):

```za
def process(x)
    return "negative" if x < 0
    return "small" if x < 10, x
    return "large", x
end
```

`return if condition` exits the function immediately when the condition is true, returning no value.
`return if condition, val1, val2` exits and returns the specified values only when the condition is true.

The return values may also be unpacked on return:

```za
def f(a,b,c)
    return b,c,a
end

def g(a,b,c)
    return [b,c,a]
end

b,c,a=f(1,2,3)
b,c,a=g(4,5,6)
# or
vals=g(4,5,6) # vals=[5,6,4]
```

## 24. Modules and namespaces

Import a module:

```za
module "cron"
module "util" as u
```

Namespaced types and values are referenced with `::`:

```za
var x u::struct_example
```

The USE statement

This statement is used to indicate the order in which namespaces are processed by the interpreter.

Syntax:

```za
    USE -           # empties the use_chain internal array
    USE + name      # adds name to the use_chain namespace list (if unique)
    USE - name      # removes name from use_chain namespace list
    USE ^ name      # places namespace name at the top of the use_chain namespace list (pushes rest down)
                    # new name: inserts, existing name: moves
    USE PUSH        # push current chain on chain stack
    USE POP         # pop chain from top of chain stack
                    # push and pop would be used to completely isolate namespacing in a module.
```

The current namespace is always either main:: or the module name/alias.
If you want to use a different namespace then you need to create a new file and import it with MODULE.

The use_chain array will be consulted, when not empty, on function calls, enum references and struct references for
matches ahead of the default behaviour, if no explicit name is supplied:

    0. std:: namespace bypass (forces stdlib lookup, skips everything else)
    1. explicit namespace (name::)
    2. user-defined function in the current namespace (exact match)
    3. use_chain match (user-defined functions, declared C functions, or discovered C library symbols)
    4. stdlib (built-in functions)

There is deliberately no fallback to main:: in 1.3.0: a bare call from a
non-main namespace that matches nothing above is an error, even when a
same-named function exists in main::. This preserves shadowing intent
(e.g. an FFI math lib sin() must keep beating za sin() regardless of what
main:: holds). Call across namespaces explicitly (ns::fn()) or declare
intent with USE +ns.

Example:

```za
    # global ns / main program
    MODULE "modpath/time" AS tm

    tm::string_date()       # call function string_date in module time with explicit alias 'tm'
    string_date()           # tries to call (non-existant) function string_date in main:: namespace (current namespace)
                            # which should error as undefined.

    USE +tm

    string_date()           # check if string_date() exists in tm namespace and call it if found.

                            # if not found (even though this one would be) then falls through to stdlib.
                            # there is no fallback to main:: — an unmatched bare call is an error.

                            # whenever there are conflicting names then the first match takes precedence.
                            #  i.e.
                            # std:: > explicit name > user-defined > use_chain > stdlib
```

#### std:: Namespace Bypass

When a C library is added to the USE chain, its symbols can shadow Za built-in
functions. For example, `libc.so.6` exports an `abs` symbol, so after `use +libc`
a bare call to `abs()` resolves through the USE chain to the C library and fails
with "not declared" (unless `lib libc::abs(...)` was explicitly declared).

To force a call to the **stdlib built-in** regardless of USE chain state, prefix
the function name with `std::`:

```za
module "libc.so.6" as libc
lib libc::malloc(size:int) -> pointer
use +libc

# This now works — bypasses USE chain and calls the Za built-in
result = std::abs(-3.5)
```

The `std::` prefix works for functions, and also prevents matching for enums,
structs, constants, and typedefs through the USE chain. It is effectively a
reserved namespace that always resolves to the standard library.

Native constants, enums, and structs are available through `std::` and their
owning categories:

- **Constants:** `math::PI`, `math::E`, `math::TAU`, `math::PHI`, `math::LN2`,
  `math::LN10`, `math::SQRT2`, `date::MS_PER_SECOND`, `date::MS_PER_MINUTE`,
  `date::MS_PER_HOUR`, `date::MS_PER_DAY`, `date::NS_PER_MILLISECOND`, and
  `date::NS_PER_SECOND`.
- **Enums:** `file::FileMode`, `file::FileLock`, `web::HttpMethod`, and
  `sum::S3SumError`.
- **Structs:** `os::UserInfo`, `os::GroupInfo`, and `sum::S3SumResult`.

For example:

```za
println std::PI
println math::PI
println file::FileMode.read
println enum_names(ref std::S3SumError)

u = std::UserInfo("alice", 1001, 1002, "/home/alice", "/bin/sh", ["users"])
println u.Username
println u.Groups
```

Native constants and enum members are read-only; assigning, `unset`, or passing
them as `mut` is rejected. `std::` and category-qualified access refer to the same
symbols. `S3SumResult` exposes `.sum`, `.err`, and `.headers`; `.err` is an
`S3SumError` value.

### Namespace alias reassignment

At top level, before code runs, a module or category namespace can be given a
new public alias:

```za
module "./mymod.mod" as oldmod
namespace oldmod as newmod

println newmod::my_function()
```

`namespace old as new` changes only the public alias; the old alias is released
and `new` reaches the same functions and data. Reassignment must appear at top
level before script execution begins, and is not supported for C/FFI module
namespaces or ad-hoc `namespace` scopes.

### Category namespaces

Standard-library categories can be used directly as namespaces while existing
unqualified and `std::` access continues to work:

```za
println math::abs(-3)
println string::upper("abc")
println math::PI
println sum::S3SumError.file_error
```

Each category is an independent namespace; Za does not search across categories
implicitly. If a loaded module alias has the same name, the module alias takes
precedence. Category functions can also be imported through the `USE` chain:

```za
use +date
println epoch("2020-01-01T00:00:00Z")   # date::epoch -> date::epoch_time

use +metrics
println enabled()                        # metrics::enabled
```

`USE`-chain entries are considered in chain order, and `use ^alias` moves an
entry to the front. `std::` bypasses the `USE` chain.

Some categories provide shorter function names, used with the category prefix:

| Shorter call | Canonical call |
| --- | --- |
| `db::query()` | `db::db_query()` |
| `html::escape()` | `html_escape()` |
| `pcre::match()` | `reg_match()` |
| `sum::md5()` | `md5sum()` |
| `tui::box()` | `tui::tui_box()` |

For other available short names, use `help <category>` or the online library
reference. These names are only available with category qualification; they do
not change unqualified or `std::` calls.

A category can also own functions that are only reachable through its namespace.
The RTUI library is an example: its calls are made as `rt::open()`,
`rt::create()`, `rt::render()`, and so on. These names are distinct from
similarly named functions in other categories.

To check a script for long standard-library names that have shorter preferred
aliases, run `za -L script.za`. Each warning names the source location, the long
name, and the suggested shorter form:

```text
script.za:12: warning: long standard-library name 'db::db_query' has a shorter preferred alias; use 'db::query' instead.
```

`za -zz` includes the same warnings in its diagnostics output.

### Bundling

`za -x` packages the interpreter, script, and module dependencies into a single
executable:

> za -x [-n bundle_name] script_name

At runtime the bundle unpacks into a temporary directory. The working directory
is preserved, but `execpath()` points into the extracted bundle directory rather
than the original call location; use the working directory or paths relative to
the bundle when locating resources. Without `-n`, the bundle is named `exec.za`.

For FFI-dependent scripts, `-xx` (which implies `-x`) can embed the platform's
libffi runtime as well. Bundles are platform-specific; if libffi cannot be found
at build time, `za` warns and creates the bundle without it.

```text
> za -x -n factest eg/fac
Bundle created: factest

> ./factest 5
120
```

New bundles include a descriptive `za-manifest.json` containing versions,
platform, contents, hashes, and embedded dependencies. It is metadata, not a
signature; extraction does not verify hashes or authenticate the bundle.
Bundles copy the local interpreter and may still have portability limitations.

---

# Part VII — Errors, Debugging, and Safety

## 25. Error handling philosophy

Exceptions exist, but are not intended as a primary, idiomatic error-handling scheme. You should prefer explicit return values and
structured results where available, using exceptions when there is no better alternative or when you choose that style deliberately.

**Important Note:** Avoid using `try...catch` blocks for routine error handling. Reserve exceptions for truly exceptional circumstances that cannot be handled through normal return value patterns. Overuse of exceptions makes code harder to read and maintain.

## 26. Exceptions (`try … catch … then … endtry`)

Try blocks execute in the enclosing variable scope transparently — reads and writes to variables inside a try block operate on the parent scope directly, just as `catch` already does.

```za
try [throws string_category|ex_enum_category]
    # action
catch [err] [is category_expr | in list_expr | contains regex]
    # action
endtry
```

Catches may use predicates (example pattern):

```za
catch err is "invalid"
    println "invalid:", err
```

`then` is the cleanup/finally section and runs regardless of whether an exception occurred.

Runtime faults such as out-of-range slices, nil dereferences, or other Go runtime
errors are converted to catchable exceptions when evaluation is inside a `try` block
or when `error_style()` is set to `exception`/`mixed`. Outside such a context they
remain fatal evaluation errors with exit code `ERR_EVAL` (5). Interactive shell-command
fallback handling runs before this conversion and is unchanged.

### 26.1 Exception strictness (`exception_strictness`)

`exception_strictness(mode)` selects what happens to an exception that reaches no
matching `catch`. Modes:

| mode | behaviour on an unhandled exception |
| --- | --- |
| `strict` | terminate with a diagnostic and `ERR_EXCEPTION` (14) — **the default** |
| `permissive` | convert it to a normal panic |
| `warn` | print a warning and **continue with the next statement** |
| `disabled` | ignore it silently and continue |

```za
permit("exception_strictness", true)   # required, see below
exception_strictness("warn")

throw "something went wrong"
println "this line still runs"
```

**The call is refused unless explicitly permitted.** `permit_exception_strictness`
defaults to `false`, and in that state `exception_strictness()` returns `nil`
*without raising an error* — the mode is simply not applied. Enable it first:

```za
permit("exception_strictness", true)
```

This gate exists so a deployment can fix the strictness policy once at startup
rather than have individual scripts opt into lax handling. The same pattern
applies to `permit("macro", ...)` and `permit("sanitisation", ...)`.

## 27. Enhanced error handling (`trap`, `error_*`)

Za supports registering an error trap and introspecting error context inside the handler using `error_*` functions. Use this to produce better diagnostics (message, source location, source context, call stack, locals/globals) than the default handler when needed.

## 28. Debugger

Za includes an interactive debugger that supports step execution, expression inspection, tracing, and runtime introspection. The debugger is designed for both development debugging and operational troubleshooting.

### 28.1 Enabling the Debugger

Debugging can be enabled in two ways:

- **Via command line**:

```bash
za -D script.za
```

- **From within a script**:

```za
debug on
```

Disable it using:

```za
debug off
```

### 28.2 Debugger Activation

When enabled, the debugger can pause execution at:

- **Manual breakpoints** using `debug break`
- **Interpreter startup** (`za -D`)
- **External signals**:
  - **UNIX**: `SIGUSR1`
  - **Windows**: `CTRL+BREAK` or `SIGBREAK`

> ⚠️ The debugger does **not** automatically trigger on unhandled errors or exceptions.

### 28.3 Setting Breakpoints

Use breakpoints to pause execution at specific points:

```za
def complex_calculation(x, y)
    debug break  # Pause execution here
    result = x * y + sqrt(x + y)
    debug break  # Or here to inspect intermediate result
    return result
end
```

### 28.4 Debugger Prompt and Commands

When paused, Za shows an interactive prompt:

```text
[scope main : line 0012 : idx 0008] debug> _
```

#### Essential Debugger Commands

| Command | Description |
| --- | --- |
| `c`, `continue` | Resume execution |
| `s`, `step` | Step into next statement or function |
| `n`, `next` | Step to next statement in current function |
| `l`, `list` | Show current statement tokens |
| `v`, `vars` | Dump local variables |
| `p <var>`, `print <var>` | Print value of a variable |
| `bt`, `where` | Show call chain backtrace |
| `w <var>`, `watch <var>` | Add variable to watch list |
| `e <expr>`, `eval <expr>` | Evaluate expression in current scope |

#### Advanced Debugger Commands

| Command | Description |
| --- | --- |
| `ctx` | Set line context size for `list` |
| `mvars` | Dump module/global variables |
| `gvars` | Dump system/global variables |
| `sf`, `showf` | Show all defined functions |
| `ss`, `shows` | Show all defined structs |
| `b`, `breakpoints` | List all breakpoints |
| `b+`, `ba` | Add a breakpoint interactively |
| `b-`, `br` | Remove a breakpoint |
| `d`, `dis` | Disassemble current statement tokens |
| `uw <var>`, `unwatch <var>` | Remove variable from watch list |
| `wl`, `watchlist` | Show all watched variables |
| `fn`, `file` | Show current file name |
| `ton`, `traceon` | Enable line-by-line execution trace |
| `toff`, `traceoff` | Disable execution trace |
| `fs`, `functionspace` | Show current debug entrypoint and functionspace |
| `cls` | Clear debugger screen |
| `q`, `quit`, `exit` | Exit interpreter completely |
| `h`, `help` | Show this help message |

### 28.5 Debugger Scope and Behaviour

- The debugger only affects **the main script thread**. Any `async` tasks or shell commands continue running independently.
- Variable commands (`vars`, `mvars`, `gvars`) rely on standard library debug functions.
- Line tracing (`traceon`) shows execution flow at a fine-grained level.
- The debugger maintains separate watch lists for different variable scopes.

### 28.6 Practical Debugging Examples

#### Debugging Function Calls

```za
def calculate_discount(price, category)
    debug break  # Inspect inputs
    if category == "premium"
        discount = 0.20
    else
        discount = 0.10
    endif
    debug break  # Check calculation logic
    final_price = price * (1 - discount)
    debug break  # Verify result
    return final_price
end

# Usage
price = calculate_discount(100.0, "premium")
# Debugger pauses at each debug break for inspection
```

#### Debugging Data Processing

```za
# Complex data transformation
data = table(${ps aux}, map(.parse_only true))
cpu_intensive = data ?> `#[2].as_float > 0.5`

debug break  # Inspect filtering results

# Process high-CPU processes
foreach proc in cpu_intensive
    debug break  # Examine each process
    println "Killing process, name : ", proc[10]
    | kill -9 {=proc[1]}
endfor
```

#### Debugging System Integration

```za
# Network service debugging
def check_service(host, port)
    debug break  # Check connection parameters
    result = tcp_ping(host, port, 5000)  # 5 second timeout
    debug break  # Examine connection result

    if not result.okay
        log error: "Cannot reach", host, ":", port
        return false
    endif

    debug break  # Verify success path
    return true
end

# Test with debugger
reachable = check_service("db.example.com", 5432)
```

## 29. Profiler

Za includes a built-in function-level profiler that records execution times for each function and optionally provides detailed call-chain breakdowns.

### 29.1 Enabling the Profiler

Enable profiling using either:

- **Command line**:

```bash
za -P script.za
```

For a machine-readable evented profile, use `-PP`:

```bash
za -PP script.za
```

This writes an ANSI-free Speedscope JSON file named `za-profile.json` in the
current directory. It does not mix profile JSON into the program's standard
output. Event collection is enabled only for `-PP`; the normal execution path
and the lightweight `-P` summary remain unchanged.

### 29.2 Profiler Behaviour

When enabled:

- All function calls are instrumented to record their **inclusive durations**
- The profiler records:
  - Total time spent in each function
  - Recursive call depth (when detected)
  - Per-caller breakdowns for detailed path analysis

Profiling incurs minimal overhead but is best used for performance debugging and analysis.

`-PP` records intervals at existing function, FFI, and async call boundaries
using the active call chain. It is intended for explicit profiling runs, not
continuous production use.

### 29.3 Viewing and Interpreting Results

After script execution completes, a summary is printed to standard output:

```za
Profile Summary

main:
  parse: 360.182µs
  enum_names: 15.696µs
  execution time: 13.345043ms

  main > x11:
    execution time: 57.649µs

x11::fg:
  enum_names: 287.404µs
  eval: 717.135µs
  execution time: 3.801211ms
```

#### Interpreting Output

- **Entries show** fully qualified function name and **total inclusive time**
- **Recursive paths** are grouped under caller chains:
  - Example: `main > main::compute`
- **Recursive timings** are flagged as `[unreliable]` since inclusive durations may be inflated by self-calls
- **Function path tracking** helps identify **expensive call chains** and **inefficient recursion**

### 29.4 Performance Analysis Patterns

#### Finding Bottlenecks

```za
# Profile this script
za -P data_processing.za

# Sample output shows:
data_processing:
  load_data: 2.3s
  parse_records: 8.7s
  validate_data: 15.2s
  transform_data: 45.6s  # <-- Bottleneck
  save_results: 1.1s
```

#### Analyzing Recursive Performance

**Note:** The following example is illustrative only - actual profiling output may differ.

```za
# Recursive function with profiling
def factorial(n)
    on n <= 1 do return 1
    return n * factorial(n - 1)
end

# Profile to analyze recursion depth
za -P recursive_test.za
# Look for performance patterns in actual output
```

### 29.5 Profiler Best Practices

- **Use for specific performance investigation**, not continuous monitoring
- **Focus on total time** rather than individual call counts for optimization
- **Pay attention to recursive paths** - they may indicate algorithmic improvements
- **Combine with debugger** for detailed analysis of slow functions
- **Profile realistic data** - artificial test data may not reveal real bottlenecks

## 30. Security controls (`permit`)

`permit()` controls runtime capabilities such as allowing shell execution, eval, interpolation, macros, and strictness for uninitialised variables.

**Comprehensive security best practices for Za scripts.**

If you are going to use Za in situations it was not designed for, then work through the checklist below:

### 30.1 Security Checklist

Use this checklist for security review:

**Input Validation:**

- [ ] All external inputs are validated
- [ ] File paths are sanitized against directory traversal
- [ ] Numeric inputs are range-checked
- [ ] String inputs are checked for injection patterns

**File Operations:**

- [ ] File permissions are checked before access
- [ ] Sensitive files have restricted permissions
- [ ] Temporary files are properly cleaned up
- [ ] File paths are validated and canonicalized

**Command Execution:**

- [ ] Commands are validated against allowlist
- [ ] Shell injection vulnerabilities are prevented
- [ ] Command output is properly handled

**Network Security:**

- [ ] URLs are validated for protocol and format
- [ ] Server-side request forgery is prevented
- [ ] API keys and secrets are properly handled
- [ ] HTTPS is used for sensitive communications

**Logging and Monitoring:**

- [ ] Sensitive data is not logged
- [ ] Security events are properly logged
- [ ] Error messages are sanitized for external display
- [ ] Log files have appropriate permissions

**Code Integrity:**

- [ ] Script files have appropriate permissions
- [ ] Configuration files are validated
- [ ] Code signing/integrity checks are implemented
- [ ] Dependencies are from trusted sources

By following these security practices and using `permit()` to control runtime capabilities, you can write Za scripts that are robust, maintainable, and secure against common vulnerabilities. It does not mean that you should though.

Handle errors without exposing sensitive information:

### 30.2 Runtime Security with `permit()`

The `permit()` function controls runtime capabilities such as allowing shell execution, eval, interpolation, macros, and strictness for uninitialised variables. For hardened scripts, disable what you don't need and re-enable only deliberately.

```za
# Disable all potentially dangerous features
permit("shell", false)
permit("eval", false)
permit("interpol", false)
permit("macro", false)

# Enable strict variable checking
permit("uninit", false)

# Later, selectively re-enable what's needed
permit("shell", true)
permit("sanitisation", false)
```

### 30.3 Input Validation and Sanitization

Always validate and sanitize external inputs to prevent injection attacks and data corruption.

## 31. Common async patterns

**Parallel execution patterns for system administration.**

Za's async capabilities enable efficient parallel processing of multiple hosts, services, or data sources.

### 31.1 Fan-out/Fan-in Host Probing

```za
# Define async check function
def check_host(host_id)
    pause rand(500)  # Simulate network delay
    return host_id % 3 == 0 ? "up" : "down"
end

# Fan-out: check multiple hosts in parallel
hosts = [1, 2, 3, 4, 5, 6]
var handles map

for x = 0 to len(hosts)-1
    async handles check_host(hosts[x]) x  # Use index as key
endfor

# Fan-in: collect all results
results = await(ref handles, true)
for e = 0 to len(hosts)-1
    println "Host {=hosts[e]} -> {=results[e]}"
endfor

# Filter up hosts
up_hosts = hosts ?> `results[#] == "up"`
println "Up hosts:", up_hosts
```

### 31.2 Parallel Service Checks

```za
# Service status checking
def check_service(service_name)
    In real usage: status = ${systemctl is-active {service_name}}
    return service_name ~ "nginx|mysql" ? "running" : "stopped"
end

# Check multiple services in parallel
services = ["nginx", "mysql", "redis", "postgresql"]
var service_handles map

for x = 0 to len(services)-1
    async service_handles check_service(services[x]) x  # Use index as key
endfor

service_results = await(ref service_handles, true)
for e = 0 to len(services)-1
    println "Service {=services[e]} -> {=service_results[e]}"
endfor

# Filter running services
running_services = services ?> `service_results[#] == "running"`
println "Running services:", running_services
```

### 31.3 Parallel Data Processing

```za
# Process multiple data items in parallel
def process_data(item)
    pause rand(500)  # Simulate processing time
    return item * 2  # Simple transformation
end

# Process array in parallel
data = [10, 20, 30, 40, 50]
var data_handles map

for x = 0 to len(data)-1
    async data_handles process_data(data[x]) x  # Use index as key
endfor

processed_results = await(ref data_handles, true)
for e = 0 to len(data)-1
    println "Input: {=data[e]} -> Output: {=processed_results[e]}"
endfor

# Filter results
high_values = processed_results ?> `# > 50`
println "High values:", high_values
```

### 31.4 Isolated Failure Handling

```za
# Network checks with isolated failures
def check_network(host)
    pause rand(500)  # Simulate network timeout
    # Simulate different failure modes
    case host
    is "8.8.8.8"
        return "up"
    is "1.1.1.1"
        return "timeout"
    or
        return "down"
    endcase
end

# Check multiple network hosts
network_hosts = ["8.8.8.8", "1.1.1.1", "gateway.company.com"]
var net_handles map

for x = 0 to len(network_hosts)-1
    async net_handles check_network(network_hosts[x]) x  # Use index as key
endfor

network_results = await(ref net_handles, true)
for e = 0 to len(network_hosts)-1
    println "Host {=network_hosts[e]} -> {=network_results[e]}"
endfor

# Process results even if some failed
up_hosts = network_hosts ?> `network_results[#] == "up"`
problem_hosts = network_hosts ?> `network_results[#] != "up"`

println "Up hosts:", up_hosts
println "Problem hosts:", problem_hosts
```

### 31.5 Partial Completion Collection

```za
# Database connectivity with partial success handling
def check_database(db_name)
    pause rand(800)  # Simulate connection attempt
    # Simulate different connection outcomes
    case db_name
    is "primary"
        return "connected"
    is "replica"
        return "connected"
    is "cache"
        return "timeout"
    or
        return "error"
    endcase
end

# Database configurations
databases = ["primary", "replica", "cache", "backup"]

# Check all databases in parallel
var db_handles map
for x = 0 to len(databases)-1
    async db_handles check_database(databases[x]) x  # Use index as key
endfor

db_results = await(ref db_handles, true)
for e = 0 to len(databases)-1
    println "Database {=databases[e]} -> {=db_results[e]}"
endfor

# Count successful connections
connected_dbs = databases ?> `db_results[#] == "connected"`
total_dbs = len(databases)

println "Connected: {=len(connected_dbs)}/{total_dbs} databases"

if len(connected_dbs) < total_dbs
    failed_dbs = databases ?> `db_results[#] != "connected"`
    println "Failed databases:", failed_dbs
endif
```

These async patterns enable efficient parallel processing while maintaining robust error handling and partial result collection.

### 31.1 Coordinating tasks with locks (`lock`, `unlock`, `trylock`)

Globals shared between async tasks are racy by construction. Named mutexes
are the correct primitive for guarding them:

```za
lock("counter", 5000)
@counter = counter + 1
unlock("counter")
```

- `lock(name [, timeout_ms])` — acquires the named mutex (creating it),
  blocking up to `timeout_ms` (default: forever). Returns true if acquired,
  false on timeout.
- `trylock(name)` — single non-blocking attempt. Returns true if acquired.
- `unlock(name)` — releases. Returns false if the name is unknown or not held.

Locks are explicitly **non-reentrant**: locking a mutex the same thread
already holds waits (or times out) rather than succeeding — always use
explicit timeouts, and never a bare blocking `lock` across a blocking
`await` of a task that needs the same lock (both sides sleep forever).
Only the holder may unlock; unlocking another thread's lock is undefined,
same as pthreads. Unlocking an unknown or unheld lock simply returns
false instead of raising.

### 31.2 Cooperative tasks (`yield`, `emit`, `resume`, `drain`)

An async task runs to completion by default. Three primitives let it
interact mid-flight (all unbuffered rendezvous — undrained producers
wedge by design, so drain or don't stream):

- `yield` parks the task until resumed. `yield v` publishes `v` on the
  task stream, then parks. Only legal inside async tasks (clean error
  elsewhere, including from nested user calls).
- `emit [v]` publishes `v` (nil heartbeat when omitted) without parking.
- `resume(map, key)` advances one parked task: map(`.status` yielded
  with `.value`, or finished). Resume pairs only with parks.
- `drain(map[, key])` harvests streamed values without blocking, closing,
  or deleting; completion stays with `await`. It auto-resumes parks it
  consumes, so a drain loop plus non-blocking `await` is the correct
  consumer for emit flows — a single drain followed by blocking `await`
  hangs if the producer emits more afterwards:

```za
got = []
while true
    chunk = drain(ref h, "e")
    got = concat(got, chunk)
    fin = await(ref h, false)
    break if key(ref fin, "e")
    pause 10
endwhile
```

Values cross goroutines by channel: treat yielded values as immutable
after sending, or `dup()` them first.

### 31.3 Runtime timeout defaults (`timeout`)

Za applies bounded defaults to HTTP servers, HTTP clients, and database
queries. Values are in milliseconds; `0` disables a timeout where supported.

```za
# Inspect or change runtime defaults
defaults = timeout()
timeout("web_client")               # current overall HTTP client timeout (ms)
timeout("web_client", 5000)         # set default, returns previous value
timeout("db_query", 15000)          # set default query deadline (ms)

# Per-call overrides
res = web_get("https://example.com/", 2500)       # HTTP client override
h.db_query("select 1", map(.timeout 1000))        # database query override
sid = web_serve_start(docroot, 8080, "127.0.0.1", map(
    .read_header 5000,
    .read 30000,
    .write 30000,
    .idle 60000
))
```

Profiles: `web_server_read_header`, `web_server_read`, `web_server_write`,
`web_server_idle`, `web_client`, `web_client_dial`,
`web_client_tls_handshake`, `web_client_response_header`, `web_client_idle`,
`db_query`, `task` (default 0 = disabled), and `command` (default 120000).
HTTP client actions (`web_get`, `web_head`, `web_post`,
`web_custom`, `web_raw_send`, `web_download`, `download`) accept an optional
trailing `timeout_ms`; HTTP servers accept a per-start options map with
`.read_header`, `.read`, `.write`, `.idle`.

### 31.4 Async task cancellation (`cancel`)

```za
cancel(handles, "job")   # request cancellation of one task -> bool
cancel(handles)          # map of key -> bool for every task in the handle map
cancel()                 # inside an async task: request self-cancellation
```

Cancellation is cooperative: it raises the catchable `cancelled` exception at
function entry, loop back-edges, `return`/tail-call boundaries, `yield`/`emit`,
and `pause`, and `await` unblocks when a cancelled task exits. Long-running
native calls complete before cancellation is observed at the next checkpoint.
Use `timeout("task", ms)` to give tasks a cancellable deadline.

Cancellation is a one-time request per task. Catching `cancelled` allows cleanup
or continued execution, but the same task cannot subsequently be cancelled
again; create a new task for a fresh cancellation lifecycle.

### 31.5 Database transactions

```za
tx = db_begin(db)
db_query(tx, "insert into t values (?)", map(.params [1]))
db_commit(tx)      # or db_rollback(tx)
```

`db_query()` accepts either a `*sql.DB` or a `*sql.Tx`; transaction handles are
ordinary values (`kind(tx) == "*sql.Tx"`) and can be stored in arrays/maps and
iterated with `foreach`.

---

# Part IX — Output and Presentation

## 32. Program output (`print`, `println`)

Use `print`/`println` for ordinary output and examples not related to logging.

## 33. Inspection (`pp`) and tables (`table`)

UFCS calling forms are equivalent mechanisms for the same call:

- `pp(x)` and `x.pp`
- `table(x, opts)` and `x.table(opts)`

`table()` is used heavily for formatting record-like data and for importing CLI output when parsing is enabled via options.

## 34. Array display controls (`array_format`, `array_colours`)

These are **configuration functions**, not formatters:

- `array_format(true|false)` toggles array pretty-print mode (interpreter-wide)
- `array_colours([...])` sets the nesting depth colour scheme used by pretty array printing and returns the previous scheme

## 35. ANSI colour/style macros

Za strings supports inline style macros like:

```za
println "[#bold][#1]ERROR[#-] message"
```

The ANSI macro handling can be enabled/disabled via `ansi(true|false)` and startup flags.

A full list of supported style macros can be found with:

```za
help colour
```

---

# Part X — Standard Library Overview

## 36. Library categories and discovery

Za groups standard library calls into categories. For further information about library
calls use:

```za
HELP [statement_name|function_name]
funcs("partial-function-name|category-name")
```

## 37. Category tour (representative idioms)

**Comprehensive examples from Za's standard library categories.**

Za's standard library is organized into functional categories that provide ready-to-use tools for common system administration tasks. This section showcases representative idioms from each category to demonstrate practical usage patterns.

## 38. Category samples

### 38.1 String Operations

String manipulation is fundamental for processing logs, configuration files, and user input:

```za
# Basic string operations
text = "  System Log Entry  "
trimmed = text.trim                      # "System Log Entry"
upper = text.upper                       # "  SYSTEM LOG ENTRY  "
lower = text.lower                       # "  system log entry  "

# String splitting and joining
log_line = "2023-12-01 10:30:15 ERROR: Database connection failed"
parts = log_line.split(" ")              # ["2023-12-01", "10:30:15", "ERROR:", "Database", "connection", "failed"]
timestamp = parts[0] + " " + parts[1]    # "2023-12-01 10:30:15"
message = parts[3:].join(" ")            # "Database connection failed"

# Pattern matching and replacement
config_line = "port=8080"
if config_line ~ "port"
    port_value = config_line.split("=")[1].trim
    port_num = int(port_value)
endif

# Regular expressions for log parsing
log_entry = "192.168.1.100 - - [01/Dec/2023:10:30:15] \"GET /api/users HTTP/1.1\" 200 1234"
ip_match = log_entry.match("^(\\d+\\.\\d+\\.\\d+\\.\\d+)")
if ip_match
    client_ip = ip_match[0]
endif

# String formatting for reports
report = "Server: %v, CPU: %v%%, Memory: %v%%".format(hostname, cpu_usage, memory_usage)
```

### 38.2 List and Array Operations

Lists and arrays are essential for managing collections of servers, files, or data points:

```za
# Creating and manipulating lists
servers = ["web-01", "web-02", "db-01", "cache-01"]
web_servers = servers ?> `has_start("web-")`     # ["web-01", "web-02"]

# List transformations
port_numbers = [80, 443, 8080, 3000]
secure_ports = port_numbers -> `as_int(#+1)`              # [81, 444, 8081, 3001]

# List aggregation
response_times = [120, 85, 200, 95, 150]
avg_response = response_times.sum / response_times.len    # Average response time
max_response = response_times.max                         # 200
min_response = response_times.min                         # 85

# Array operations for numeric data
cpu_readings = [45.2, 67.8, 89.1, 34.5, 78.9]
high_cpu_periods = cpu_readings ?> `#>80`                 # [89.1]

# Multi-dimensional arrays for metrics
hourly_metrics = [
    [10, 15, 12, 8],
    [20, 25, 18, 22],
    [30, 35, 28, 32]
] # Hour 0-3, 4-7, 8-11
morning_avg = hourly_metrics[1].sum / 4                # Average for hours 4-7
```

### 38.3 Map Operations

Maps are perfect for configuration management, key-value stores, and structured data:

```za
# Configuration management
server_config = map(
    .host "localhost",
    .port 8080,
    .ssl true,
    .timeout 30
)

# Accessing and modifying
if server_config.ssl is bool and server_config.ssl
    protocol = "https"
else
    protocol = "http"
endif

# Merging configurations
default_config = map(.timeout 60, .retries 3, .debug false)
user_config = map(.timeout 120, .debug true)
final_config = default_config.merge(user_config)
# Result: {"timeout": 120, "retries": 3, "debug": true}

# Map operations for system inventory
server_info = map(
    .web-01 map(.cpu 4, .memory 8, .disk 100),
    .web-02 map(.cpu 4, .memory 8, .disk 100),
    .db-01  map(.cpu 8, .memory 32,.disk 500)
)

# Extract specific information
total_memory = (server_info . values -> `#.memory`) . sum  # 48 GB
high_cpu_servers = server_info ?> `#.cpu>4`                # {"db-01": {...}}

# Dynamic map building - not real functions!
for server in server_list
    cpu = get_cpu_usage(server)
    memory = get_memory_usage(server)
    metrics[server] = map(.cpu cpu, .memory memory)
endfor
```

### 38.4 Type Conversion

Conversion between data types is crucial for data processing and validation:

```za
# String to number conversion
port_str = "8080"
port_num = port_str.as_int                     # 8080
memory_str = "4.5 GB"
memory_gb = as_float(memory_str.split(" ")[0]) # 4.5

# Number to string conversion
cpu_percent = 75.5
cpu_str = as_string(cpu_percent)               # "75.5"
status_code = 200
status_str = as_string(status_code)            # "200"

# JSON conversion
config_map = map(.host "localhost, .port 8080)
config_json = config_map.pp                 # '{"host":"localhost","port":8080}'
parsed_config = json_decode(config_json)    # Back to map

# Base64 encoding/decoding - don't do this
secret_data = "user:password"
encoded = secret_data.base64e        # "dXNlcjpwYXNzd29yZA=="
decoded = encoded.base64d            # "user:password"

# Hex encoding/decoding
raw_bytes = [72, 101, 108, 108, 111].to_typed("[]uint8")
hex_str = hex_encode(raw_bytes)       # "48656c6c6f"
decoded_bytes = hex_decode(hex_str)   # [72, 101, 108, 108, 111]

# URL encoding/decoding
query = "hello world"
encoded = url_encode(query)           # "hello+world"
decoded = url_decode(encoded)         # "hello world"
```

### 38.5 File Operations

File operations are essential for configuration management, log processing, and data persistence:

```za
# Reading files
config_content = read_file("/etc/app/config.json")

# Writing files
backup_content = "Backup created at " + date()
write_file("/backup/config-{=date()}.bak", backup_content)

# File existence and properties
if is_file("/etc/app/config")
    stat = stat("/etc/app/config")
    size_mb = stat.size / (1024f * 1024)
    modified = stat.modtime
endif

# Directory operations
config_files = dir("/etc/app",".*.conf")  # List all .conf files
foreach config_file in config_files
    if config_file.size > 0
        process_config(config_file.name)
    endif
endfor

# Directory creation
mkdir("/tmp/backup")
mkdir("/tmp/backup", "700")
mkdir_p("/tmp/backup/2024/01/15")

# Directory creation with options map
mkdir("/tmp/secure", map(.mode "700"))
mkdir("/tmp/deep/nested", map(.recursive true))
mkdir("/tmp/deep/secure", map(.recursive true, .mode "700"))

# File permissions
chmod("/tmp/backup/script", "755")

# Create empty files or update timestamps
touch("/tmp/backup/last_run")

# Symbolic links
symlink("/etc/app/config", "/tmp/backup/config_link")
target = readlink("/tmp/backup/config_link")

# Truncate files
truncate("/tmp/backup/large.log", 0)

# Temporary files and directories
tmp_dir = temp_dir()
tmp_file = temp_file("report_*.txt")
```

### 38.6 OS and System Operations

System operations enable interaction with the operating system for monitoring and control:

```za
# Environment variables
user = get_env("USER") or "unknown"
home_dir = get_env("HOME") or "/tmp"
path_list = get_env("PATH").split(":")

# System information
hostname = hostname()
os_type = os()
pid = pid()

# Directory operations
if not is_dir(file)
    mkdir_p(file)
    chmod(file, "755")
endif

cd("/var/log")
current_dir = cwd()

# Process management
current_pid = pid()
parent_pid = ppid()
process_info = ps_info(current_pid)

# Search processes by name
za_pids = pgrep("za")
println "Found za processes:", za_pids

# Bulk signal sending (safe: uses non-terminating WINCH)
count = pkill("za", "WINCH")
println "Sent WINCH to", count, "za processes"

# User and group information
current_user = user()
current_uid = user_info(current_user).UID
current_gid = user_info(current_user).GID

# Signal management
our_pid = pid()

# Check if process exists (signal 0)
if send_signal(our_pid, 0)
    println "Process exists"
endif

# Send named signals
send_signal(our_pid, "USR1")   # Send SIGUSR1
send_signal(our_pid, 15)       # Send SIGTERM by number

# Handle permission errors gracefully
if not send_signal(1, "HUP")
    println "Cannot signal init (permission denied)"
endif
```

### 38.7 Network Operations

Network operations provide tools for connectivity testing, HTTP requests, and network monitoring:

```za
# HTTP requests
response = web_get("https://api.example.com/status")
if response.code == 200
    status_data = json_decode(response.result)
endif

# POST request with data
data = map(.message "Server backup completed")
headers = map(.Content-Type "application/json")
response = web_raw_send("POST", https://hooks.slack.com/webhook", headers, data)

# Network connectivity testing
if icmp_ping("8.8.8.8")
    internet_available = true
endif

# Port checking
if port_scan("localhost", [80], 2) . 80
    web_server_running = true
endif

# DNS resolution
ip_address = dns_resolve("example.com")
if ip_address.records.len>0
    println "example.com resolves to: " + ip_address.records[0]
endif

# Network interface information
for interface in net_interfaces_detailed()
    if interface.up and not interface.name == "lo"
        println "Interface: ", interface.name, " IP: ", interface.ips
    endif
endfor
```

### 38.8 Database Operations

Database operations enable interaction with various database systems for data storage and retrieval:

```za
set_env("ZA_DB_ENGINE","sqlite3")

try
    h=db_init(execpath()+"/files/test.db")
    res=h.db_query("select * from users",map(.format "map"))
    h.db_close
    # first 30
    println res[:30].table(
        map(
            .border_style "unicode",
            .colours map(
                .header     fgrgb(200,100,0),
                .data       fgrgb(10,100,200)
            ),
            .column_order ["id","name","email"]
        )
    )
endtry
```

For explicit connections and modern result handling:

- `db_open(engine, dsn[, options])` opens `sqlite`/`sqlite3`, `mysql`, or `mariadb` (MySQL
  compatible) directly without relying on `ZA_DB_*` environment variables. SQLite accepts
  `.read_only: true`, which opens through a native `file:` URI with `mode=ro`, pins one
  connection, and also enables `PRAGMA query_only = ON` as a safeguard. MySQL/MariaDB may
  pass a normal driver DSN, or leave `dsn` empty and supply `.host`, `.port` (default 3306),
  `.socket` (Unix socket path overriding TCP host/port), `.user`, `.password`, `.database`,
  optional `.tls` (`false`, `preferred`, `true`, `skip-verify`), `.tls_ca` certificate path,
  and `.tls_server_name` override options.
- `db_query(handle, sql, map(.format "grid", .limit 100))` returns
  `map(.columns, .types, .rows, .row_count, .truncated)`; the `rows` arrays preserve `nil` for
  SQL NULL and use typed scalar values where the driver provides them.
- `db_query_page(handle, sql, limit, offset[, options])` runs a single unbounded
  `SELECT`/`WITH` read query with `LIMIT ? OFFSET ?` appended directly, preserving the
  query's top-level `ORDER BY`. It rejects multiple statements and queries already
  containing top-level `LIMIT`/`OFFSET`/`FETCH`/locking clauses. It fetches `limit + 1`
  rows internally and returns the `grid` map plus `.has_more`, `.limit`, and `.offset`;
  options support `.params` and timeout settings. Paging is stateless rather than a
  snapshot: use an explicit transaction for consistent pages and a deterministic top-level
  `ORDER BY` for stable ordering.
- `db_begin(handle[, options])` starts an explicit transaction and returns a `*sql.Tx`.
  Optional `.isolation` accepts `default`, `read_uncommitted`, `read_committed`,
  `repeatable_read` (alias `snapshot`), or `serializable`. MySQL/MariaDB issue the
  corresponding `SET TRANSACTION ISOLATION LEVEL` before beginning; SQLite accepts the
  option and uses its native read-transaction snapshot semantics. Consistent multi-page
  snapshot reads require an isolation level such as `repeatable_read` (and suitable
  server/storage-engine support); the caller should treat failure to establish the
  transaction as a snapshot failure rather than silently falling back to stateless paging.
  An explicit transaction used for snapshot paging keeps its own configured isolation level
  and remains open until commit or rollback. ZaSQL’s automatic snapshot-paging transaction
  also remains open until the next query, tab/session switch, disconnect, lock, or disabling
  Snapshot Paging, so long-lived snapshots can retain database read resources.
- `db_exec(handle, sql[, options])` runs DML/DDL on a `*sql.DB` or `*sql.Tx`, accepts
  `.params` and the usual timeout options, and returns `map(.rows_affected, .last_insert_id)`.
- `db_export(handle, sql, path[, options])` streams a query result directly to a file as
  `csv`, `tsv`, `json`, `jsonl`, or `sql` (`.format`, `.params`, `.max_rows`, timeout
  options; `sql` accepts `.table`, `.quote`, `.dialect` (`sqlite`/`mysql`/`mariadb`), and
  `.on_nonfinite` (`null` default or `error`)). SQL literals are dialect-aware:
  binary/`[]byte` values use hex literals, SQLite handles embedded NUL text via
  `CAST(X'…' AS TEXT)`, and MySQL/MariaDB encode strings containing backslashes or control
  bytes as `CONVERT(X'…' USING utf8mb4)` so quotes and control characters do not depend on
  the session's `NO_BACKSLASH_ESCAPES` SQL mode. In SQL exports, non-finite floating-point
  values (`NaN`/`Inf`) are converted to SQL `NULL` by default; set `.on_nonfinite "error"`
  to reject them for lossless export. It writes a 0600 temporary file and atomically
  replaces the destination, returning `map(.ok, .path, .format, .rows, .bytes, .truncated)`.
- `auth::seal_text(plaintext, password[, iterations])` and `auth::open_text(envelope, password)`
  provide password-based PBKDF2-HMAC-SHA256 + AES-256-GCM authenticated text encryption for
  per-user encrypted configuration or credential stores. The default iteration count is 600000;
  `seal_text` generates a fresh salt and nonce on every call. Resource limits are 16 MiB of
  plaintext and a corresponding Base64/JSON envelope limit of 22,373,740 bytes.

### 38.9 YAML and Configuration Operations

YAML operations are essential for managing configuration files in modern applications.

#### Basic Usage

Parse YAML:

```za
yaml_str = "name: John\nage: 30\ncity: New York"
data = yaml_parse(yaml_str)
```

Marshal to YAML:

```za
data["name"] = "Alice"
data["age"] = 28
yaml_output = yaml_marshal(data)
```

Parse nested structures:

```za
yaml3 = "person:\n  name: Jane\n  age: 25\n  hobbies:\n    - reading\n    - swimming"
result3 = yaml_parse(yaml3)
```

Parse lists:

```za
yaml2 = "- apple\n- banana\n- orange"
result2 = yaml_parse(yaml2)
```

# Get nested values

```za
host = yaml_get(data, "server.host")           # returns "localhost"
debug = yaml_get(data, "server.config.debug")  # returns true
port1 = yaml_get(data, "server.ports[0]")      # returns 8080
port2 = yaml_get(data, "server.ports[1]")      # returns 8081
```

# Update existing values

```za
data = yaml_set(data, "server.host", "example.com")
data = yaml_set(data, "server.config.debug", false)
data = yaml_set(data, "server.ports[0]", 9090)
```

# Add new values

```za
data = yaml_set(data, "server.timeout", 30)
```

# Remove specific values

```za
data = yaml_delete(data, "server.config.debug")
data = yaml_delete(data, "server.ports[1]")  # removes second port
```

### 38.10 Archive Operations (ZIP)

Archive operations are useful for backup, deployment, and file distribution.

Create ZIP:

```za
files = ["test1.txt", "test2.txt"]
result = zip_create("test_archive.zip", files)
```

List contents:

```za
contents = zip_list("test_archive.zip")
```

Extract all files:

```za
result = zip_extract("test_archive.zip", extract_dir)
```

Extract specific files:

```za
result = zip_extract_file("test_archive.zip", ["files","to","extract"], "single_extract_dir")
```

Add files:

```za
result = zip_add("test_archive.zip", ["files","to","add])
```

Remove files:

```za
result = zip_remove("test_archive.zip", ["test2.txt"])
```

### 38.11 Compression Operations (GZIP)

GZIP provides single-stream compression and decompression for files and in-memory byte arrays. Unlike ZIP, GZIP does not archive multiple files; it compresses one byte stream.

Compress a file:

```za
result = gzip_compress("license.txt", "license.gz")
```

Decompress a file:

```za
result = gzip_decompress("license.gz", "license.txt")
```

Compression levels (optional map argument):

```za
# Integer levels: -2 (huffman only) to 9 (best compression)
gzip_compress("data.txt", "data_best.gz", map(.level 9))

# String aliases
gzip_compress("data.txt", "data_fast.gz", map(.level "fast"))
gzip_compress("data.txt", "data_none.gz", map(.level "none"))
```

Overwrite control:

```za
# Refuse to overwrite an existing destination file
gzip_compress("data.txt", "data.gz", map(.overwrite false))
```

In-memory byte array compression (returns `[]uint8`):

```za
raw = [72, 101, 108, 108, 111].to_typed("[]uint8")
compressed = gzip_compress_bytes(raw)
decompressed = gzip_decompress_bytes(compressed)
```

In-memory compression with level:

```za
compressed = gzip_compress_bytes(raw, map(.level "best"))
```

Available level aliases: `"default"`, `"none"` / `"no"`, `"fast"` / `"speed"`, `"best"`, `"huffman"`.

### 38.12 Regular Expressions (PCRE)

Regular expressions provide powerful pattern matching for text processing. The `reg_*` functions are available in builds with PCRE support; in builds without PCRE, those functions are omitted.

Searching:

```za
# Tests if string contains regex match:
reg_match(string, regex)
```

Filtering:

```za
# Returns array of [start_pos, end_pos] match positions:
reg_filter(string, regex[, count])
```

Replacement:

```za
# Replaces regex matches with replacement string (literal replacement;
# $1-style backreferences are not expanded):
reg_replace(var, regex, replacement[, int_flags])
```

If the `reg_*` functions are unavailable in your build, see [`docs/alpine`](../alpine/README.md) for a PCRE2-based alternative module.

### 38.13 Checksum Operations

Checksum operations are essential for file integrity verification and security.

```za
# Returns MD5 checksum of input string:
md5sum(string)

 Returns SHA1 checksum of input string
sha1sum(string)

# Returns SHA224 checksum of input string
sha224sum(string)

# Returns SHA256 checksum of input string:
sha256sum(string)

# Returns native struct sum::S3SumResult with .sum, .err, and .headers for S3 ETag comparison:
s3sum(filename[, blocksize[, legacyOnly]])
```

The result has native struct identity `std::S3SumResult` (category alias
`sum::S3SumResult`) and fields `.sum` (string), `.err` (`sum::S3SumError`
enum values: `ok=0`, `single_part_warning=1`, `file_error=2`,
`checksum_error=3`), and `.headers` (`map[string]string`).

- s3sum supports multipart upload calculations with configurable block sizes.
- Error codes: 0=ok, 1=single-part warning, 2=file error, 3=checksum error
- Auto-selects 8MB blocksize when blocksize=0
- When legacyOnly is true, skip modern checksums and only compute legacy ETag.
- The .headers map contains modern checksums in hex and base64: md5, md5_base64, sha256, sha256_base64, sha1, sha1_base64, crc32, crc32_base64, crc32c, crc32c_base64.
- To get remote checksums: checksums=${aws s3api head-object --bucket {bucket} --key {key} --checksum-mode ENABLED}
- To upload with checksums: aws s3api put-object --bucket {bucket} --key {key} --body {file} --checksum-algorithm SHA256

S3 ETag Functionality

The s3sum function specifically calculates checksums compatible with Amazon S3 ETags, including multipart upload format (hash-parts) for files larger than the blocksize. It also computes modern AWS checksums (SHA256, SHA1, CRC32, CRC32C) in both hex and base64 encodings for direct comparison with S3 object metadata. Note that modern checksums are only stored on S3 if the object was uploaded with the --checksum-algorithm flag. They are only returned by head-object when --checksum-mode ENABLED is used.

File-based checksums (stream via io.Copy, no full-file memory load):

```za
md5 = md5sum_file("/etc/app/config.ini")
sha1 = sha1sum_file("/etc/app/config.ini")
sha256 = sha256sum_file("/etc/app/config.ini")
sha512 = sha512sum_file("/etc/app/config.ini")
crc = crc32_file("/etc/app/config.ini")
```

Bytes-based checksums:

```za
raw = [72, 101, 108, 108, 111].to_typed("[]uint8")
md5 = md5sum_bytes(raw)
sha256 = sha256sum_bytes(raw)
```

### 38.14 TUI (Terminal User Interface)

Create TUI objects and style:

```za
# Create TUI options map
tui_obj = tui_new()
# Create style with custom borders and colours
style = tui_new_style()
```

Text display with box:

```za
tui_obj["Action"] = "text"
tui_obj["Content"] = "Hello, World!"
tui_obj["Row"] = 5
tui_obj["Col"] = 10
tui_obj["Width"] = 30
tui_obj["Height"] = 5
tui_obj["Border"] = true
tui(tui_obj, style)
```

Interactive menu:

```za
tui_obj["Action"] = "menu"
tui_obj["Title"] = "Choose an option:"
tui_obj["Options"] = ["Option 1", "Option 2", "Exit"]
tui_obj["Row"] = 10
tui_obj["Col"] = 20
result = tui(tui_obj, style)
```

Progress bar:

```za
tui_obj["Action"] = "progress"
tui_obj["Title"] = "Processing..."
tui_obj["Value"] = 0.75  # 75% complete
tui_obj["Row"] = 15
tui_obj["Col"] = 5
tui_obj["Width"] = 40
tui_progress(tui_obj, style)
```

Text editor:

```za
edited_text = editor("Initial content", 80, 24, "Edit Document")
```

Table display:

```za
tui_obj["Action"] = "table"
tui_obj["Data"] = "Name,Age,City\nJohn,30,NYC\nJane,25,LA"
tui_obj["Format"] = "csv"
tui_obj["Headers"] = true
tui_table(tui_obj, style)
```

Screen buffer switching:

```za
tui_screen(0)  # Switch to primary screen
tui_screen(1)  # Switch to secondary screen
```

The TUI system uses maps to configure display properties like position (Row, Col), size (Width, Height), content (Content, Data), and styling (Border, colours)

### 38.15 Retained-Mode TUI (RTUI)

RTUI is Za's retained-mode terminal interface toolkit. Instead of writing
escape sequences or redrawing the screen by hand, you create widgets, attach
them to a widget tree, update their options, and let RTUI handle layout,
focus, rendering, events, and terminal cleanup. It is suited to interactive
dashboards, monitors, editors, and other full-screen terminal tools.

RTUI functions live in the `rt::` namespace and are called as `rt::open()`,
`rt::create(...)`, and so on. They are not flat global functions. Use
`help rt::open`, `help rt` or `funcs("rt")` to explore the API.

RTUI owns the alternate screen, mouse reporting, raw keyboard input, and
cursor visibility while a session is open. Do not mix `println`, logging, or
blocking input/TUI calls into an active RTUI session. RTUI requires an
interactive terminal; it works on Unix-like terminals and on Windows consoles
with virtual-terminal support.

#### A minimal session

```za
rt::open()
try
    panel = rt::create("panel")
    rt::set(panel, map(
        .x: 2, .y: 1, .width: 40, .height: 6,
        .layout: "vertical", .padding: 1, .spacing: 1,
        .title: "Hello RTUI"
    ))
    rt::add(0, panel)

    label = rt::create("label")
    rt::set(label, map(.text: "Press q to quit"))
    rt::add(panel, label)

    rt::render()
    quit = false
    while not quit
        ev = rt::poll(200)
        continue if ev == nil
        if ev["type"] == "key" and ev["key"] == "char" and ev["ch"] == "q"
            quit = true
        endif
    endwhile
catch err
    try
        rt::close()
    catch cerr
    endtry
    throw err
endtry
rt::close()
```

The `try`/`catch` block guarantees that `rt::close()` restores the terminal
even when your application fails. `rt::close()` is idempotent.

#### Core ideas

- **Session:** `rt::open()` starts the terminal session; `rt::poll()` waits for
  input and returns event maps; `rt::render()` forces an explicit redraw.
  Widget updates and `rt::poll()` redraw changed cells incrementally.
- **Widget tree:** `rt::create(type)` returns a handle, `rt::set(handle, opts)`
  updates it, and `rt::add(parent, child)` attaches it. Handle `0` is the root
  widget. `rt::get(handle)` inspects normalized options and allocated
  geometry; `rt::remove(handle)` destroys a subtree.
- **Layout:** the root uses absolute placement by default, while panels and
  containers stack children vertically. Use `horizontal`, `grid`, `dock`,
  `panel_area`, `split_pane`, `splitter`, or `scroll_view` for other layouts,
  plus `flex`, `width_pct`, `min_*`/`max_*`, `padding`, and `spacing`.
- **Events:** `Tab`/`Shift-Tab` move focus; arrows and Enter/Space operate the
  focused widget; mouse presses and wheel events are routed automatically.
  Widgets emit events such as `select`, `change`, `activate`, `submit`,
  `toggle`, `scroll`, `resize`, and drag/move events.
- **Themes:** semantic theme roles (`accent`, `selected`, `focused`, `panel`,
  `tooltip`, etc.) style widgets. Color options accept packed colors, named
  colors, and `#rgb`/`#rrggbb` strings.
- **Advanced interaction:** RTUI includes tooltips, double-click activation,
  modal overlays, panel resizing/reordering/floating, drag-and-drop with typed
  payloads and filters, scrollbar dragging, effects, and asynchronous widget
  updates.

#### Where to go next

For a step-by-step introduction and complete runnable examples, see
[Appendix G — RTUI Tutorial](#appendix-g-rtui-tutorial). For exhaustive
documentation of functions, widgets, options, events, and themes, see
[Appendix H — RTUI Reference](#appendix-h-rtui-reference). The repository also
contains runnable applications under `eg/rt/`, including `ansigallery`,
`filebrowser`, `themegallery`, `minesweeper`, `mandelbrot`, `fps`, `mon`, and
`logviewer`.

### 38.16 Notification Operations

Za provides 7 builtin file system notification library functions.

Watcher Management Functions

```za
# Create new watcher, returns [watcher, error_code]
# - Error codes: 0=success, 1=create_watcher_failed, 2=file_path_failure
ev_watch(filepath_string)

# Dispose of watcher object
ev_watch_close(watcher)

# Check if watcher is still available
ev_exists(watcher)
```

Path Management Functions

```za
# Add a path to existing watcher
ev_watch_add(watcher, filepath_string)

# Remove a path from watcher
ev_watch_remove(watcher, filepath_string)
```

Event Handling Functions

```za
# Sample events from watcher, returns notify_event or nil
ev_event(watcher)

# Test event type, returns filename or nil
ev_mask(notify_event, str_event_type)
```

Event Types

Supported event types for ev_mask:

- "create" - File/directory creation
- "write"  - File write operations
- "remove" - File/directory deletion
- "rename" - File/directory renaming
- "chmod"  - Permission changes

### 38.17 Error Handling and Logging

Robust error handling and logging are essential for reliable system administration:

```za
# Structured error handling
try
    config = load_configuration("/etc/app/config.json")
    validate_config(config)
    apply_config(config)
catch config_error
    log error: "Configuration error: " + config_error.message
catch validation_error
    log error: "Validation failed: " + validation_error.message
    rollback_config()
catch system_error
    log critical: "System error: " + system_error.message
    emergency_shutdown()
finally
    cleanup_temp_files()
endtry

# Custom exception types
exreg("ConfigError", "error")
exreg("NetworkError", "warning")
exreg("DatabaseError", "critical")

# Logging with different levels
log debug: "Starting configuration process"
log info: "Loading configuration from " + config_file
log warning: "Using default values for missing settings"
log error: "Failed to connect to database"
log critical: "System out of memory"
```

These representative idioms demonstrate the flexibility of Za's standard library categories for system administration tasks. Each category provides specialized tools that can be combined to create comprehensive automation solutions.

### 38.18 INI Configuration File Operations

INI files provide simple configuration management for applications and services. The INI library, where possible, preserves comments, blank lines, and formatting while reading and writing configuration files.

#### Reading and Writing

Basic read and write operations:

```za
# Read INI file
config = ini_read("/etc/app/config.ini")

# Modify configuration and write back
config.ini_write("/etc/app/config.ini")
```

#### Section Management

Add, insert, and delete sections:

```za
# Append new section at end
config = ini_new_section(config, "logging")

# Insert section at specific position (1-indexed, 0=prepend)
config = ini_insert_section(config, "cache", 2)

# Delete section by name
config = ini_delete_section(config, "deprecated_section")
```

#### Adding Configuration Entries (direct/manual)

Create section data with metadata, comments, and values:

```za
# Section metadata (required)
section_meta["type"] = "metadata"
section_value["section_order"] = 1
section_meta["value"] = section_value

# Data entries
entry1["type"] = "data"
entry1["key"] = "host"
entry1["value"] = "localhost"

entry2["type"] = "data"
entry2["key"] = "port"
entry2["value"] = 8080

entry3["type"] = "data"
entry3["key"] = "debug"
entry3["value"] = true

# Assemble section
section_data = [section_meta, comment, entry1, entry2, entry3]
config["database"] = section_data
```

#### Key/Value Manipulation

You may also use helper calls for simplified access to configuration entries:

```za
# Add or update keys
config = ini_add_key(config, "database", "host", "localhost")
config = ini_set_key(config, "database", "port", 5432)

# Get key values
host = ini_get_key(config, "database", "host")  # returns "localhost"
port = ini_get_key(config, "database", "port")  # returns 5432

# Delete keys
config = ini_delete_key(config, "database", "legacy_field")
```

These functions provide a more intuitive interface for common configuration management tasks compared to manual map manipulation.

#### Key Inspection and Listing

Check for key existence and list all keys in a section:

```za
# Check if key exists
has_host = ini_has_key(config, "database", "host")     # returns true
has_ssl = ini_has_key(config, "database", "ssl_mode") # returns false

# List all keys in a section
db_keys = ini_list_keys(config, "database")  # returns ["host", "port", "username"]
log_keys = ini_list_keys(config, "logging")  # returns ["level", "file", "format"]
```

These inspection functions are useful for validation, migration scripts, and conditional configuration updates.

#### Section Operations

Retrieve and replace entire sections:

```za
# Get complete section data
db_section = ini_get_section(config, "database")
# Returns: [metadata, entry1, entry2, ...]

# Replace entire section
new_logging = [
    map(.type "metadata", .value map(.section_order 3)),
    map(.type "data", .key "level", .value "DEBUG"),
    map(.type "data", .key "file", .value "/var/log/app.log")
]
config = ini_set_section(config, "logging", new_logging)
```

Section operations are useful for bulk updates, template-based configuration, and migrating between different configuration formats.

#### Adding Keys with Comments

Add keys with inline comments for documentation:

```za
# Add key with explanatory comment
config = ini_add_key_with_comment(config, "database", "max_connections",
    100, "# Maximum concurrent database connections")

config = ini_add_key_with_comment(config, "logging", "rotation",
    "daily", "# Rotate logs daily to manage disk space")
```

Comments are preserved when writing the configuration and help maintain documentation within the configuration file itself.

#### Metadata Updates

Update section metadata for ordering and organization:

```za
# Update section order for consistent file layout
config = ini_meta_update(config)

# After operations that modify sections, call ini_meta_update
# to ensure section_order metadata is consistent
```

The `ini_meta_update` function automatically updates section ordering metadata after structural changes, ensuring consistent output formatting when the configuration is written to file.

#### Global Section Operations

Access and modify global entries (before any section headers):

```za
# Get global section entries
global_entries = ini_get_global(config)

# Set global section entries
new_global = [
    map(.type "comment", .comment "# Global settings"),
    map(.type "data", .key "timeout", .value 30)
]
config = ini_set_global(config, new_global)
```

#### Array Formatting

Control array output format:

```za
# CSV format: value1,value2,value3
entry["format"] = "csv"
entry["value"] = [1, 2, 3]

# Za format: ["value1","value2","value3"]
entry["format"] = "za"
entry["value"] = ["a", "b", "c"]
```

#### Preserving Formatting

The library automatically attempts to preserve blank lines between sections and maintains original formatting:

```za
# Blank lines are preserved as "space" entries
blank_line["type"] = "space"
section_data = [metadata, entry1, blank_line, entry2]

# When writing, sections are separated by blank lines
config.ini_write("/etc/app/config.ini")
# Output includes blank line separators between sections
```

#### Example: Complete Configuration Update

```za
# Load configuration
config = ini_read("/etc/myapp/config.ini")

# Add new logging section
log_meta["type"] = "metadata"
log_meta["value"] = map(.section_order 4)

log_entry1["type"] = "data"
log_entry1["key"] = "level"
log_entry1["value"] = "INFO"

log_entry2["type"] = "data"
log_entry2["key"] = "file"
log_entry2["value"] = "/var/log/myapp.log"

logging_section = [log_meta, log_entry1, log_entry2]
config["logging"] = logging_section

# Update database section
config["database"]["port"] = 5432

# Remove deprecated section
config = ini_delete_section(config, "legacy")

# Write updated configuration (preserves formatting and adds blank lines)
config.ini_write("/etc/myapp/config.ini")
```

See `eg/initest` for a complete example of INI manipulation.

### 38.19 UUID Generation and Validation

UUID generation and validation are essential for distributed systems, logging, and unique identifiers:

```za
# Generate a new v4 UUID
id = uuid_generate()
println id   # e.g. "550e8400-e29b-41d4-a716-446655440000"

# Validate UUID format
if uuid_validate(id)
    println "Valid UUID"
endif

# Parse and normalize UUID strings
parsed = uuid_parse("550e8400e29b41d4a716446655440000")
println parsed   # "550e8400-e29b-41d4-a716-446655440000"

# Validate rejects bad input
if not uuid_validate("not-a-uuid")
    println "Invalid UUID rejected"
endif
```

### 38.20 Command-line arguments (`args::`)

`args::` provides a structured argument parser alongside the existing `INPUT`,
`argc()`/`argv()`, manual parsing, and module-based approaches. It is an
alternative, not a replacement: when no argument array is passed,
`args::parse()` and `args::run()` read the current application arguments
(`argv()`), but they never modify or consume them. Pass an explicit array to
override that default.

- `args::parse(spec[, arguments])` returns a result map. It never prints or exits.
- `args::run(spec[, arguments][, options])` is a convenience CLI wrapper: it prints
  help and exits 0 on help, prints an error and hint to stderr and exits 2 on
  invalid usage, or returns the successful result map. `options` may override
  `error_exit`, `help_exit`, and `hint`.
- `args::help(spec[, context][, options])` returns formatted help text.
- Spec fields include `.program`, `.usage`, `.description`, `.footer`,
  `.options`, `.positionals`, `.commands`, `.help_format`, `.color`,
  `.auto_help`, and `.help_width`.
- Short and long options are supported, including clusters (`-abc`),
  attached values (`-oFILE`), equals forms (`--output=FILE`), and `--` termination.
- Option types: `bool`, `string`, `int`, `number`, and `count`.
- Options may be required, have defaults, or be repeatable. `bool` and `count`
  options cannot be repeatable; `count` options cannot use `.choices`; count
  defaults must be non-negative integers. `.choices` is validated for boolean,
  string, int, and number options and for positionals. Choices constrain
  explicitly supplied values and declared defaults; an omitted option still
  receives its type zero value in `.options` (which is not validated against
  `.choices`), and `.provided` distinguishes supplied values from implicit ones.
- Positionals may be required, optional, typed, or variadic. Required
  positionals must precede optional positionals, and a variadic positional must
  be last. An optional positional preceding a required positional is rejected
  during spec validation.
- Separate option values that look like options (starting with `-`) are rejected
  as missing values to avoid silently consuming flags. Use `--opt=value` or an
  attached short value such as `-o-value` for option-looking strings. Lone `-`
  and negative numeric values for `int`/`number` options are allowed.
- Optional one-level subcommands provide context-sensitive help.
- `-h`/`--help` are added automatically unless `.auto_help false` or a declared
  option claims those spellings. A boolean option with `.help_view "text"` or
  `.help_view "markdown"` acts as a first-class help request: the parser stops,
  bypasses required-argument validation, and returns `.help true`,
  `.help_context`, and `.help_text` in that format. Automatic help and
  help-view flags are presence-only and reject attached `=value` forms.
- Help text supports multiline strings, `\n`/`[#SOL]` breaks, Za colour markup
  such as `[#4]`, `[#bold]`, and `[#-]`, and optional Markdown rendering via
  `md2ansi` with `.help_format "markdown"`.
- `.color false`, or an `args::help(..., map(.color false))` override, produces
  plain text with Za colour codes stripped.

```za
spec = map(
    .program "mytool",
    .usage "COMMAND [options] [ARGS]",
    .description "Example tool.",
    .help_format "markdown",   # or "text" (default)
    .options [
        map(.name "verbose", .short "v", .type "count", .help "Increase verbosity"),
    ],
    .commands map(
        .convert map(
            .help "Convert files",
            .options [
                map(.name "output", .short "o", .type "string", .metavar "FILE", .required true),
                map(.name "tag", .long "tag", .type "string", .repeatable true),
            ],
            .positionals [
                map(.name "input", .type "string", .required true),
                map(.name "extra", .type "string", .variadic true),
            ],
        ),
    ),
)

res = args::run(spec, argv())
opts = res.options
println opts.verbose
println res.positionals
```

Useful result fields are `.ok`, `.options`, `.provided`, `.positionals`,
`.command`, `.help`, `.help_context`, `.help_text`, `.error`, and `.errors`
(accessed with dot syntax such as `res.help`; use brackets only for
hyphenated or dynamic keys). For command help, use
`args::help(spec, "convert")`, `convert --help`, or a declared help-view
option such as `convert --plain-help`.

See `eg/args` for the current example and `eg/args.legacy` for the preserved
older `argv`/`argc`, `INPUT`, and manual parsing demonstrations.

---

# Part XI — Sysadmin Cookbook

## 39. CLI data ingestion

Use `table()` to turn columnar CLI output into structured data, avoiding fragile string slicing.
Both `|` and `=|` work as expressions; `|` takes a quoted string.

```za
t = table(| "df -h", map(.parse_only true))
println t.pp

# |= returns the full result struct, so exit status is available.
# Note the quoting rule: as an expression `|` takes a quoted string,
# but `=|` and `=<` take the command unquoted.
r =| df -h
on not r.okay do println "df failed: " , r.err
t = table(r.out, map(.parse_only true))
```

When output is already structured, prefer the library call over the subprocess:
`disk_usage()`, `mount_info()`, `ps_list()`, `netstat()`, `mem_info()` all return
maps directly and work on any platform where Za is built.

## 40. Disk and filesystem checks

`disk_usage()` returns maps with keys `path`, `mounted_path`, `fstype`, `size`,
`used`, `available`, `usage_percent`, `inodes_total`, `inodes_free`, `inodes_used`.

```za
t = disk_usage()
bad = t ?> `#.usage_percent > 90`
foreach r in bad
    println r.mounted_path, " ", r.usage_percent, "% used (", r.fstype, ")"
endfor

# Filter out virtual filesystems you do not care about
real = disk_usage(map(.exclude_patterns ["tmpfs", "devtmpfs", "proc", "sysfs"]))
```

## 41. Process and service inspection

Use `ps_list()` / `ps_info()` rather than walking `/proc` by hand — they parse
`/proc/<pid>/stat`, `statm` and `cmdline` for you and return a `ProcessInfo`
struct. Fields include `PID`, `Name`, `State`, `PPID`, `UserTime`,
`SystemTime`, `MemoryUsage`, `MemoryRSS`, `Threads` and `Command`.

### 41.1 Process Monitoring

```za
# Whole-system snapshot
procs = ps_list()
println "processes: " , procs.len

# Filter structurally
big = procs ?> `#.MemoryRSS > 100000000`
foreach p in big
    println p.PID, " ", p.Name, " rss=", p.MemoryRSS, " ", p.Command
endfor

# Top consumers
println "top cpu : " , top_cpu(5).pp
println "top mem : " , top_mem(5).pp

# Find by name, then inspect one in detail
pids = pgrep("nginx")
on len(pids) > 0 do println ps_info(pids[0]).pp

# Process tree from a given pid (omit the argument for the whole tree)
println ps_tree().pp
```

`ps_info(pid, map(.include_environ true))` populates `.Environ` from
`/proc/<pid>/environ`. That file is readable only for processes you own, so the
field stays empty for other pids unless you are root.

### 41.2 Service Status

`service(name, action)` is systemd/upstart aware where available and is
preferable to scraping `systemctl`. It returns a boolean.

```za
if service("nginx", "status")
    println "nginx is running"
else
    println "nginx is not running"
endif

service("nginx", "restart")
```

Where you need the full unit list, `table()` over `systemctl` output works, but
mind that `${...}` discards the exit status — use `=|` when that matters.
(`on <cond> do <stmt>` covers a single statement; there is no `enddo`.)

```za
r =| systemctl list-units --type=service --state=running
if r.okay
    services = table(r.out, map(.parse_only true))
    println "running units: " , services.len
endif
```

## 42. Network diagnostics

Prefer the built-in helpers — they return structured maps and need no external
binaries. `icmp_ping` needs raw socket privileges (root); `tcp_ping` does not.

### 42.1 Reachability and DNS

```za
# ICMP - requires root. Returns .success, .latency, .error
r = icmp_ping("8.8.8.8", 2)
if r.success
    println "reachable in " , r.latency, "ms"
else
    println "unreachable: " , r.error
endif

# TCP reachability - no privileges needed
t = tcp_ping("github.com", 443, 3)
println "443 open: " , t.success , " (" , t.latency , "ms)"

# DNS: A, AAAA, CNAME, MX, TXT, NS, PTR, SRV, ANY
d = dns_resolve("github.com", "A")
println d.pp
```

### 42.2 Port Checking

```za
# Check a port with tcp_ping - no netcat, no exit-status parsing
def check_port(host, port)
    return tcp_ping(host, port, 2).success
end

foreach port in [80, 443, 22, 3306]
    println "port ", port, " open: " , check_port("localhost", port)
endfor

# Scan a range in one call
println port_scan("localhost", [22, 80, 443, 3306], 2).pp
```

Note that a shell equivalent is easy to get backwards: `nc -z host port` prints
`Connection to host port [tcp/*] succeeded!` **on success**, so testing for empty
output reports the opposite of the truth. `tcp_ping` avoids the problem.

## 43. Parallel host probing

Use async fan-out and deterministic collection. Launch outside any `try`
block, and collect with `await`.

```za
def check(h)
    return tcp_ping(h, 443, 2)
end

var handles map
foreach h in hosts
    async handles check(h) h
endfor

res = await(ref handles, true)   # true = wait for all
foreach h in hosts
    r = res[h]
    println h, " -> ", r.success
endfor
```

`await(ref handles, false)` polls without blocking. For streaming results use
`drain()` in a loop with `await(..., false)`; see section 31.

## 44. Drift detection and set-based reasoning

Represent key sets as maps and use set operators/predicates. These act on keys
only — values are never compared.

```za
changed = before ^ after          # symmetric difference
added   = after - before
removed = before - after
on changed.len > 0 do println "drift: " , changed.pp

is_subset(expected, actual)
is_superset(expected, actual)
is_disjoint(a, b)

# drop keys by building a literal whose keys are the unwanted set
cleaned = full - map(.weather 0, .settings 0)
```

See `eg/docker_exporter`, `eg/mon` and `eg/diskusage` for complete worked
examples of these patterns.

---

# Part XII - Logging

## 45. Logging Overview

Za provides a unified logging system designed for operational monitoring and debugging. The system supports both application logging and web access logging through a single, coherent infrastructure that handles background processing, rotation, and multiple output formats.

### 45.1 Logging Philosophy

The logging system is built around several key principles:

- **Non-blocking operations**: All logging happens in the background to avoid impacting script performance
- **Unified architecture**: Both application logs and web access logs share the same processing pipeline
- **Graceful degradation**: Under memory pressure, the system prioritizes critical logs and drops less important ones
- **Flexible output**: Support for both plain text and structured JSON formatting
- **Automatic rotation**: Size-based log rotation with configurable retention policies

The basic logging configuration provides:

- **File output**: Logs are written to the specified file with automatic rotation
- **Console echo**: By default, log entries also appear on console (can be suppressed)
- **Timestamp handling**: Automatic timestamps added to all entries
- **Subject prefixes**: Optional prefixes to identify log sources

## 46. Logging Configuration

### 46.1 Format Control

Za supports both plain text and JSON logging formats:

```za
# Enable JSON formatting for structured logs
logging json on
logging subject "WEBMON"

# Add custom fields to all JSON entries
logging json fields +service "web-monitor"
logging json fields +version "1.2.1"

# Use plain text for human-readable logs
logging json off
```

JSON logging provides structured data that's easier to parse and analyze:

```text
// Plain text output
2023-10-15 14:23:11 [WEBMON] Service started on 15 Oct 23 14:23:11 +0000

// JSON output
{"timestamp":"2023-10-15T14:23:11Z","level":"INFO","subject":"WEBMON","message":"Service started on 15 Oct 23 14:23:11 +0000","service":"web-monitor","version":"1.2.1"}
```

### 46.2 Web Access Logging

For scripts that use Za's built-in web server, you can enable separate access logging:

```za
# Enable web access logging
logging web enable

# Set custom access log location
logging accessfile "/var/log/za_access.log"

# Configure web-specific settings
logging web enable
log "Web server started on port: ", port
```

Web access logs capture HTTP requests, response codes, and client information with automatic status code categorization (3xx=WARNING, 4xx/5xx=ERROR).

### 46.3 Rotation and Resource Management

Configure log rotation to manage disk space:

```za
# Rotate when files reach 10MB
logging rotate size 10485760

# Keep 5 rotated files
logging rotate count 5

# Set memory reserve for critical logs (1MB)
logging reserve 1048576
```

The rotation system automatically:

- Rotates files when they exceed the size threshold
- Maintains a configurable number of historical files
- Cleans up old files beyond the retention limit
- Uses atomic writes to prevent log corruption

### 46.4 Performance and Monitoring

Monitor logging system performance:

```za
# Check logging system status
logging status

# View detailed statistics
stats = logging_stats()
println "Queue in use : ", stats.queue_used, " of ", stats.queue_total
println "Worker active: ", stats.queue_running
println "Processed    : ", stats.main_processed, " main, ", stats.web_processed, " web"
```

The background queue system provides:

- **Configurable queue size**: Default 60 entries, adjustable for high-volume scenarios
- **Overflow handling**: Automatic warnings when queue is full
- **Priority processing**: Errors get priority over normal logs
- **Memory awareness**: Graceful degradation under memory pressure

## 47. Logging Architecture

Za's logging system provides a comprehensive infrastructure for both application events and web access logging. The system is designed around non-blocking operations, unified processing, and graceful resource management to ensure reliable logging without impacting script performance.

## 47.1 Logging Statement Types

The logging system supports several categories of statements for different logging needs. Application Logging uses the primary log statement which writes to both log file and console by default, with support for level-specific logging.

Basic Control statements enable and disable logging, configure output paths, and control console echo behaviour.

Format Control allows switching between plain text and JSON formats, managing custom fields for structured logs.

Web Access Logging provides separate controls for HTTP request logging with configurable file locations and automatic status code categorization.

Advanced Features include subject prefixes, automatic error logging, queue management, rotation control, and memory reservation.

Application Logging:

```za
log "message",x,y,z             # Primary logging statement
log level: "message",x,y,z      # Level-specific logging
```

Basic Control:

```za
logging on [filepath]           # Enable main logging, optionally set log file path
logging off                     # Disable main logging
logging status                  # Display comprehensive logging configuration and statistics
logging quiet                   # Suppress console output from log statements
logging loud                    # Enable console output from log statements (default)
```

Format Control:

```za
logging json on                     # Enable JSON format for all logs
logging json off                    # Use plain text format (default)
logging json fields +field value    # Add custom field to JSON logs
logging json fields -field          # Remove specific field from JSON logs
logging json fields -               # Clear all custom fields
logging json fields push            # Save current fields to stack
logging json fields pop             # Restore fields from stack
```

Web Access Logging:

```za
logging web enable                  # Enable web access logging
logging web disable                 # Disable web access logging
logging accessfile <path>           # Set web access log file location (default: ./za_access.log)
```

Advanced Features:

```za
logging subject <text>              # Set prefix for all log entries
logging error on/off                # Enable/disable automatic error logging
logging queue size <number>         # Set background processing queue size (default: 60)
logging rotate size <bytes>         # Set log rotation file size threshold
logging rotate count <number>       # Set number of rotated files to keep
logging reserve <bytes>             # Set emergency memory reserve for logging under pressure
```

## 47.2 Infrastructure Design

The logging architecture uses a unified architecture where both application code and web server code feed into a common background queue that processes entries through shared formatting and rotation pipelines.

Key Components include background queue processing with configurable size and overflow handling, dual destinations for main logs and web access logs, and format management supporting both plain text and JSON with custom field capabilities.

Format Management handles automatic timestamps and subject prefix handling while allowing custom field manipulation for structured logs. Log Rotation provides size-based rotation for both main and web access logs with configurable file count retention and automatic cleanup of old rotated files.

Memory Management includes an emergency memory reserve system and priority-based queue management that favours errors over normal logs under pressure. Error integration automatically logs Za interpreter errors with enhanced context and HTTP status code tracking for web access logs.

## 47.3 Performance Characteristics

The logging system is optimized for minimal performance impact through non-blocking I/O for all logging operations, ensuring script execution never waits on log writes.

The system implements memory-aware request dropping for web access logs under memory pressure, with automatic warnings when queue capacity is exceeded.

Statistics tracking provides comprehensive monitoring of logging system performance and health. Cross-platform path validation and security ensures safe file operations with appropriate permission checks and path sanitization across different operating systems.

This design ensures that logging operations provide comprehensive coverage of application events while maintaining high performance and reliability.

---

# Part XIII - Testing

## 48. Testing Overview

Za provides a built-in testing framework designed for both development verification and operational validation. The testing system supports assertions, documentation integration, and flexible execution modes that make it suitable for everything from unit tests to operational checks.

### 48.1 Testing Philosophy

The testing framework follows these principles:

- **Integrated testing**: Tests are part of the source code, not separate files
- **Documentation coupling**: Tests can include embedded documentation that appears in test output
- **Flexible assertions**: Support for both value assertions and error handling validation
- **Group organization**: Tests can be grouped for selective execution and reporting
- **Production safety**: Test blocks are ignored during normal script execution

### 48.2 Test Execution Modes

```bash
# Run all tests
za -t script

# Run specific test groups
za -t -G "database" script

# Run with custom output file
za -t -o "test_results.txt" script

# Override group assertion failure action]
za -t -O "fail|continue" script

# Emit TAP 13 format (to stderr, or to file with -o)
za -t --tap script
za -t --tap -o "results.tap" script
```

TAP 13 output format (example):

```text
TAP version 13
# Test Section: math/basic
ok 1 - math/basic : 1+1==2
# at /tmp/test.za:2 in main() [module main]
not ok 2 - math/basic : 2+2==5
# Could not assert! ()
# at /tmp/test.za:3 in main() [module main]
Bail out! Could not assert! ()
```

The expression under test is included in the test description (`group/name : expr`).
`#` diagnostic comments provide the failure message, line number, file path,
function name, and module context. `Bail out!` is emitted when `ASSERT FAIL`
stops execution on the first failed assertion.

### 48.3 Test Structure

Tests use a simple structure:

```za
test "test_name" GROUP "group_name" [ASSERT FAIL|CONTINUE]
    # Test setup code
    assert condition [, custom_message ]
    # Additional assertions
    doc "This test verifies that..."
    # Test execution code
endtest
```

The optional assertion mode controls test behaviour:

- **ASSERT FAIL** (default): Test execution stops on first assertion failure
- **ASSERT CONTINUE**: Test continues past assertion failures, reporting all failures

## 49. Test Blocks

### 49.1 Basic Test Structure

```za
test "integer_addition" GROUP "math_basics"
    # Test basic arithmetic
    result = 2 + 3
    assert result == 5, "2 + 3 should equal 5"

    # Test with different values
    assert (10 + 15) == 25, "10 + 15 should equal 25"
    doc "Verifies basic integer addition operations"
endtest
```

### 49.2 Error Handling Tests

```za
test "file_error_handling" GROUP "io_operations" ASSERT CONTINUE
    # Test file not found error
    try
        content = read_file("/nonexistent/file.txt")
    catch err
        println "error type : ",err.pp
    endtry

    # Test permission error handling
    try
        write_file("/root/protected.txt", "test")
    catch err
        println "error type : ",err.pp
    endtry

    doc "Tests file operation error detection and categorization"
endtest
```

### 49.3 Function Return Value Tests

```za
test "function_returns" GROUP "function_validation"
    # Test multiple return values
    def compute_stats(a, b)
        sum = a + b
        diff = a - b
        return sum, diff
    end

    result_sum, result_diff = compute_stats(10, 3)
    assert result_sum == 13
    assert result_diff == 7

    # Test single return value unpacking
    values = compute_stats(5, 2)
    assert values == [7, 3]

    doc "Validates function return value handling"
endtest
```

### 49.4 Data Structure Tests

```za
test "map_operations" GROUP "data_structures"
    # Test map creation and access
    config = map(.host "localhost", .port 5432, .ssl true)
    assert config.host == "localhost"
    assert config.port == 5432
    assert config.ssl == true

    # Test map as set operations
    set_a = map(.a 1, .b 2, .c 3)
    set_b = map(.b 2, .c 3, .d 4)

    intersection = set_a & set_b
    assert intersection.len == 2
    assert intersection.c == 2
    assert intersection.b == 2

    doc "Tests map literal syntax and set operations"
endtest
```

### 49.5 Integration and System Tests

```za
test "system_integration" GROUP "integration"
    # Test system call integration
    result =| "echo 'test output'"
    assert result.okay
    assert result.out ~ "test output"

    # Test table parsing
    df_data = table(${echo 'Filesystem 1K-blocks Used Available Use% Mounted on'},
                   map(.parse_only true)
    )
    assert df_data.len == 1
    assert df_data[0].Filesystem == "Filesystem"

    doc "Validates integration with system commands and data parsing"
endtest
```

## 50. Test Behaviours

### 50.1 Test Organization

Group tests logically by functionality:

```za
test "user_auth_valid" GROUP "authentication"
test "user_auth_invalid" GROUP "authentication"
test "user_permission_check" GROUP "authorization"
test "database_connection" GROUP "database"
test "database_query" GROUP "database"
```

This organization allows:

- **Selective execution**: Run specific groups with `-G` flag
- **Clear reporting**: Test output organized by functional area
- **Maintenance**: Easy to locate and update related tests

### 50.2 Error Handling in Tests

The `ASSERT ERROR` syntax handles function call failures gracefully:

```za
test "robust_function_calls" GROUP "error_handling"
    # This continues execution even if connect() fails
    assert error connect("invalid_host")
    doc "Tests error handling with ASSERT ERROR syntax"
endtest
```

### 50.3 Documentation Integration

Use `doc` statements to provide test context:

```za
test "complex_business_logic" GROUP "business_rules"
    # Setup complex scenario
    customer = create_test_customer()
    order = process_order(customer, test_items)

    # Document the test purpose
    doc "Verifies that order processing correctly applies business rules:

         1. Customer discount applied correctly
         2. Tax calculations accurate
         3. Inventory updated appropriately"

    # Assertions for each rule
    assert order.discount_applied
    assert order.tax_amount > 0
    assert inventory_updated(order.items)
endtest
```

### Expanded DOC statement usage

The DOC statement is also used to generate HEREDOC content in both normal execution and test modes. Some example use cases below:

#### Basic DOC with VAR clause

```za
doc var myvar "Hello World"
println myvar
```

#### DOC with GEN clause (default delimiter)

```za
doc gen
These lines should be
captured in test mode.
Yes?
```

#### DOC with GEN and custom DELIM clause

```za
doc gen delim TERMINAL
These [#2]delimited[#-] lines should
be captured in test mode.
TERMINAL
```

#### DOC with custom DELIM and VAR clauses

```za
doc delim END var multiline
This is a multi-line
string with "quotes"
END
print multiline
```

#### DOC with GEN clause and variable interpolation

```za
doc gen
These lines should be
captured in test mode.
abc value is {=abc}
Yes?
```

### Key Features Demonstrated

- VAR clause: Stores content in variable (myvar, multiline)
- GEN clause: Enables test mode documentation capture
- DELIM clause: Custom terminators (TERMINAL, END)
- Variable interpolation: {=abc} substitution in GEN mode
- Multi-line content: Using custom delimiters for block text
- Default delimiter: "\n\n" when no DELIM specified

---

<div style="page-break-after: always;"></div>

# Part XIV - Prometheus Metrics

## 51. Metrics Server

Za embeds a Prometheus-compatible metrics HTTP endpoint that exports detailed runtime, system, and application-level observability data. The metrics server can be enabled per-invocation and accessed via standard Prometheus or Grafana tooling.

### Enabling the Metrics Server

Use the `-M` flag with a port number, or set the `ZA_PROMETHEUS` environment variable:

```bash
# Command-line flag
za -M 9091 script.za

# Environment variable
ZA_PROMETHEUS=9091 za script.za

# Both forms are equivalent
```

Once enabled, the metrics endpoint is available at `http://localhost:9091/metrics` (assuming port 9091). You can then configure Prometheus or any Prometheus-compatible scraper to poll this endpoint.

### Access Control via CIDR Allowlist

By default, **no incoming requests are allowed**. Access is restricted using the `ZA_PROMETHEUS_CIDR` environment variable. Specify one or more CIDR blocks as a comma-separated list:

```bash
# Allow localhost only (IPv4 loopback; IPv6 auto-expanded to ::1/128)
ZA_PROMETHEUS_CIDR="127.0.0.1/32" za -M 9091 script.za

# Allow all addresses (both IPv4 and IPv6)
ZA_PROMETHEUS_CIDR="0.0.0.0/0" za -M 9091 script.za

# Allow multiple subnets
ZA_PROMETHEUS_CIDR="127.0.0.1/32,192.168.1.0/24,10.0.0.0/8" za -M 9091 script.za
```

**Dual-stack behaviour:** IPv4 localhost (`127.0.0.1/32`) and all-routes (`0.0.0.0/0`) are automatically expanded to their IPv6 equivalents (`::1/128` and `::/0` respectively). Other IPv4 CIDR blocks are not auto-expanded; if you need to allow IPv6 clients on arbitrary subnets, specify those explicitly:

```bash
# Allow 192.168.x.x IPv4 + fe80::/10 IPv6 link-local
ZA_PROMETHEUS_CIDR="192.168.0.0/16,fe80::/10" za -M 9091 script.za
```

Invalid CIDR entries are logged as warnings and skipped; valid entries still apply.

### Metrics Filtering: Excluding Virtual/Pseudo Devices

By default, the metrics server excludes virtual network interfaces, disk devices, and pseudo-filesystems to reduce clutter. This is especially useful on systems with many containers, snaps, or loop devices.

#### Default Exclusions

**Network interfaces:** `lo`, `veth*`, `docker*`, `br-*`, `virbr*`, `tun*`, `tap*`, `dummy*`, `cali*`, `flannel*`, `cilium*`, `lxcbr*`, `vxlan*`

**Disk devices:** `loop*`, `ram*`, `fd*`, `sr*`, `scd*`, `zram*`, and all partition devices (e.g., `sda1`, `nvme0n1p1`, `mmcblk0p1`)

**Filesystems:** `tmpfs`, `devtmpfs`, `sysfs`, `proc`, `procfs`, `cgroup`, `cgroup2`, `overlay`, `squashfs`, `devpts`, `hugetlbfs`, `mqueue`, `bpf`, `tracefs`, `debugfs`, `securityfs`, `configfs`, `pstore`, `iso9660`, `autofs`, `binfmt_misc`, `nsfs`, `rpc_pipefs`, `selinuxfs`, `fusectl`, `fuse.gvfsd-fuse`

Network interfaces with unreadable statistics (sentinel value `0xFFFFFFFFFFFFFFFF`) are automatically skipped.

#### Selective Re-enabling via Include Filters

If you need to monitor a normally-excluded device, use the additive include environment variables. These override the default exclusions for matching patterns:

```bash
# Monitor veth interfaces (normally excluded)
ZA_PROMETHEUS_NET_INCLUDE="veth,docker" za -M 9091 script.za

# Monitor loop devices (normally excluded)
ZA_PROMETHEUS_DISK_INCLUDE="loop,sda" za -M 9091 script.za

# Monitor tmpfs and overlay filesystems (normally excluded)
ZA_PROMETHEUS_FS_INCLUDE="tmpfs,overlay,ext4" za -M 9091 script.za
```

Patterns use prefix matching (e.g., `veth` matches `veth0`, `veth1`, etc.) or exact match. Multiple patterns are comma-separated. When you set an include filter, all default exclusions still apply to other devices — only the matching ones are re-enabled.

### Configurable Bind Address

By default, the metrics server binds to `0.0.0.0` (all IPv4 interfaces). You can customize this via the `ZA_PROMETHEUS_BIND` environment variable:

```bash
# Default: bind to all interfaces
ZA_PROMETHEUS=9091 za script.za

# Bind to localhost only
ZA_PROMETHEUS_BIND="127.0.0.1" ZA_PROMETHEUS=9091 za script.za

# Bind to default gateway interface (auto-detected)
ZA_PROMETHEUS_BIND="auto" ZA_PROMETHEUS=9091 za script.za

# Bind to specific IPv6 address
ZA_PROMETHEUS_BIND="::1" ZA_PROMETHEUS=9091 za script.za
```

When using `ZA_PROMETHEUS_BIND="auto"`, Za detects the IP address of the interface used for outbound traffic (e.g., the default gateway). This is useful for multi-homed systems where you want metrics accessible only via a specific network path.

Startup logs show the effective bind address:

```text
[za] metrics server on 192.168.1.5:9091: allowing: 192.168.1.0/24
[za] metrics server on 127.0.0.1:9091: no CIDR set — all requests blocked
```

### Built-in Metrics

The metrics server automatically exports 50+ built-in metrics across the following categories:

#### Go Runtime Metrics (`za_runtime_*`)

Statistics from the Go runtime memory allocator and garbage collector:

- `za_runtime_heap_alloc_bytes` — bytes allocated by the heap
- `za_runtime_heap_sys_bytes` — total bytes reserved by heap
- `za_runtime_heap_idle_bytes` — bytes in idle heap spans
- `za_runtime_heap_inuse_bytes` — bytes currently in use
- `za_runtime_heap_released_bytes` — bytes released to OS
- `za_runtime_heap_objects` — number of allocated objects
- `za_runtime_sys_bytes` — total bytes obtained from OS
- `za_runtime_next_gc_bytes` — bytes of heap allocations triggering GC
- `za_runtime_gc_cpu_fraction` — fraction of CPU spent in GC (0–1)
- `za_runtime_mallocs_total` — total allocations
- `za_runtime_frees_total` — total deallocations
- `za_runtime_gc_cycles_total` — total GC cycles
- `za_runtime_gc_pause_last_ns` — duration of last GC pause (nanoseconds)
- `za_runtime_gc_pause_total_ns` — total time spent in GC pauses

#### Process Metrics (`za_process_*`)

Observability of the Za interpreter process itself:

- `za_process_start_time_seconds` — Unix timestamp when process started
- `za_process_uptime_seconds` — elapsed time since process start
- `za_process_open_fds` — number of open file descriptors
- `za_process_max_fds` — maximum allowed file descriptors (ulimit)
- `za_process_cpu_seconds_total{mode="user"}` — user CPU seconds consumed
- `za_process_cpu_seconds_total{mode="system"}` — system CPU seconds consumed
- `za_process_memory_bytes{type="rss"}` — resident set size
- `za_process_memory_bytes{type="peak"}` — peak resident memory
- `za_process_threads` — OS threads in use
- `za_process_io_bytes_total{direction="read"}` — total bytes read from disk
- `za_process_io_bytes_total{direction="write"}` — total bytes written to disk
- `za_concurrent_funcs` — functions currently executing concurrently

#### System Metrics (`za_system_*`)

Host-level system state and activity:

- `za_system_load_average{interval="1m"}`, `{interval="5m"}`, `{interval="15m"}` — load average
- `za_system_memory_bytes{type="total"}` — total RAM
- `za_system_memory_bytes{type="used"}` — RAM in use
- `za_system_memory_bytes{type="free"}` — free RAM
- `za_system_memory_bytes{type="cached"}` — RAM in page cache
- `za_system_memory_bytes{type="buffers"}` — RAM in buffer cache
- `za_system_swap_bytes{type="total"}` — total swap space
- `za_system_swap_bytes{type="used"}` — swap in use
- `za_system_swap_bytes{type="free"}` — free swap
- `za_system_cpu_count` — number of CPU cores
- `za_system_boot_time_seconds` — Unix timestamp of last boot
- `za_system_context_switches_total` — total context switches
- `za_system_interrupts_total` — total hardware interrupts
- `za_system_filefd_allocated` — allocated file descriptors
- `za_system_filefd_maximum` — max file descriptors allowed
- `za_system_network_bytes_total{interface, direction}` — bytes sent/received per interface
- `za_system_network_packets_total{interface, direction}` — packets sent/received per interface
- `za_system_network_errors_total{interface, direction}` — network errors per interface
- `za_system_network_dropped_total{interface, direction}` — dropped packets per interface
- `za_system_disk_bytes_total{device, direction}` — bytes read/written per disk
- `za_system_disk_ops_total{device, direction}` — operations per disk
- `za_system_disk_time_ms{device, direction}` — time spent in I/O per disk
- `za_system_disk_usage_bytes{mount_point, type}` — bytes per mount point, `type` is `total`, `used` or `available`
- `za_system_disk_usage_percent{mount_point}` — usage percentage per mount point

#### Web Request Metrics (`za_web_*`)

HTTP request/response tracking for the embedded web server:

- `za_web_requests_total{server, method, route}` — total requests
- `za_web_active_requests{server}` — currently in-flight requests
- `za_web_request_status_total{server, method, route, status_class}` — requests by status class (1xx, 2xx, 3xx, 4xx, 5xx)
- `za_web_request_duration_ms{server, method, route}` — histogram of request latency (milliseconds)
- `za_web_request_body_size_bytes{server, method, route}` — histogram of request body size
- `za_web_response_body_size_bytes{server, method, route}` — histogram of response body size

#### Build Info (`za_build_*`)

Static metadata about the Za interpreter:

- `za_build_info{version, build_date, comment}` — version and build details (label-based)

#### Interpreter Activity Metrics

Internal interpreter counters. Most are registered on first use, so they only
appear in the scrape output once the relevant feature has been exercised. The
per-mount-point disk usage series are registered from inside an aggregate
gauge's callback, so `za_system_disk_usage_bytes{mount_point=...}` and
`za_system_disk_usage_percent{mount_point=...}` only appear from the *second*
scrape onwards.

- `za_ffi_loaded_libraries` — C libraries loaded via FFI
- `za_ffi_declared_functions{library}` — C functions declared via FFI
- `za_ffi_active_callbacks` — registered Za callbacks currently alive
- `za_eval_calls_total` / `za_eval_errors_total` — `eval()` activity
- `za_exec_calls_total` / `za_exec_errors_total` — `exec()` activity
- `za_shell_calls_total` / `za_shell_success_total` / `za_shell_errors_total` — shell command executions
- `za_shell_duration_ms` — shell command duration (summary)
- `za_exceptions_thrown_total` — exceptions raised
- `za_exceptions_caught_total` — exceptions caught by a `catch` clause
- `za_exceptions_unhandled_total` — exceptions that reached no matching `catch`
- `za_log_messages_by_level_total{level}` — log entries by severity
- `za_log_messages_total{dest}` — log entries by destination, `dest` is `main` or `web`
- `za_lock_acquire_total` / `za_lock_timeout_total` / `za_lock_errors_total` — named lock activity
- `za_task_yield_total` / `za_task_emit_total` / `za_task_resume_total` / `za_task_drain_total` — async task activity

### Scraping with Prometheus

Once the metrics server is running, configure Prometheus (or Grafana) to scrape the endpoint:

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'za'
    metrics_path: '/metrics'
    static_configs:
      - targets: ['localhost:9091']
```

Reload Prometheus to begin collecting metrics. Use PromQL to query, alert, and visualize:

```text
# Example queries
rate(za_web_requests_total[1m])                    # Request rate
za_process_uptime_seconds                          # Za process uptime
za_system_memory_bytes{type="used"} / 1e9          # Memory in GB
za_web_request_duration_ms{quantile="0.99"}        # p99 latency (summary; quantiles are 0.5/0.9/0.97/0.99/1)
rate(za_web_request_duration_ms_sum[5m]) / rate(za_web_request_duration_ms_count[5m])   # rolling p95
za_system_disk_usage_percent{mount_point="/"}      # root filesystem usage %
```

---

## 52. Custom Script Metrics

When the metrics server is enabled (via `-M` or `ZA_PROMETHEUS`), Za scripts can register and update their own Prometheus metrics using the `metric_*` stdlib functions. This allows applications to expose domain-specific observability data alongside the built-in metrics.

### Metric Types

Three metric types are supported, matching Prometheus conventions:

- **Counter**: Monotonically increasing value (e.g., total requests processed). Use `metric_inc()` and `metric_add()` to update.
- **Gauge**: Arbitrary numeric value that can increase or decrease (e.g., queue depth). Use `metric_set()` to update.
- **Summary**: Recorded observations with automatic percentile tracking (e.g., request latency). Use `metric_observe()` to update.

### Function Overview

All `metric_*` functions return `bool`: `true` on success, `false` when metrics are not enabled, the metric is not registered, the metric type is wrong, or a duplicate name is provided.

#### Metric Naming and Labels

Prometheus metric names follow the pattern `namespace_subsystem_name{label1="value1", label2="value2"}`. Za metric names must be valid Prometheus identifiers (alphanumerics and underscores). You may embed labels directly in the metric name for static labelling:

```za
# Valid metric names with embedded labels
metric_register("app_requests_total{endpoint=\"/api\"}", "counter")
metric_register("app_cache_hit_ratio{cache=\"redis\"}", "gauge")
```

### Function Reference

### metric_enabled() -> bool

Returns `true` if the metrics server is enabled (via `-M` flag or `ZA_PROMETHEUS` env var), `false` otherwise. Use this to conditionally execute metric-recording code:

```za
if metric_enabled()
    metric_register("app_requests_total", "counter")
endif
```

### metric_register(name, type) -> bool

Registers a new metric. `name` must be a valid Prometheus identifier; `type` is one of `"counter"`, `"gauge"`, or `"summary"`. Returns `false` if metrics are disabled, the name is a duplicate, or the type is invalid:

```za
metric_register("app_jobs_processed", "counter")
metric_register("app_queue_depth", "gauge")
metric_register("app_job_duration_ms", "summary")
```

### metric_deregister(name) -> bool

Removes a previously registered metric. Returns `false` if metrics are disabled or the metric does not exist:

```za
metric_deregister("app_jobs_processed")
```

### metric_inc(name) -> bool

Increments a counter by 1. Returns `false` if metrics are disabled, the metric does not exist, or the metric is not a counter:

```za
# Process a job
metric_inc("app_jobs_processed")
```

### metric_add(name, n) -> bool

Adds a value to a counter. Returns `false` if metrics are disabled, the metric does not exist, or the metric is not a counter:

```za
# Record batch processing
metric_add("app_jobs_processed", 5)
```

### metric_set(name, value) -> bool

Sets a gauge to an exact value. Returns `false` if metrics are disabled, the metric does not exist, or the metric is not a gauge:

```za
# Update queue depth
metric_set("app_queue_depth", 12)
```

### metric_observe(name, value) -> bool

Records an observation (value) in a summary metric. Returns `false` if metrics are disabled, the metric does not exist, or the metric is not a summary:

```za
# Record request latency
elapsed = epoch_nano_time() - start
metric_observe("app_request_latency_ns", elapsed)
```

### Worked Example

Here is a complete script demonstrating all three metric types:

```za
# Initialize metrics (safe to call unconditionally)
metric_register("app_jobs_processed", "counter")
metric_register("app_queue_depth", "gauge")
metric_register("app_job_duration_ns", "summary")

# Simulate job processing loop
queue = [1, 2, 3, 4, 5]
foreach job in queue
    start_ns = epoch_nano_time()

    # Simulate work
    job_result = job * 2

    # Increment counter for each job
    metric_inc("app_jobs_processed")

    # Record observation
    elapsed = epoch_nano_time() - start_ns
    metric_observe("app_job_duration_ns", elapsed)

    println "Processed job {=job}: {=job_result}"
endfor

# Update gauge with final queue state
metric_set("app_queue_depth", 0)

# Query enabled state (for conditional metrics)
if metric_enabled()
    println "Metrics enabled; visit http://localhost:9091/metrics to inspect"
endif
```

When run with `za -M 9091 script.za`, the custom metrics become available at `http://localhost:9091/metrics`:

```text
# HELP app_jobs_processed Total jobs processed
# TYPE app_jobs_processed counter
app_jobs_processed 5

# HELP app_queue_depth Current queue depth
# TYPE app_queue_depth gauge
app_queue_depth 0

# HELP app_job_duration_ns Job processing duration in milliseconds
# TYPE app_job_duration_ns summary
app_job_duration_ns{quantile="0.5"} 50
app_job_duration_ns{quantile="0.9"} 70
app_job_duration_ns{quantile="0.99"} 110
app_job_duration_ns_sum 321
app_job_duration_ns_count 5
```

---

# Appendix A — Operator reference

- Arithmetic: `+ - * / % **`
- Assignment: `= += -= *= /= %=`
- Boolean: `and or not`, `&& || !`
- Bitwise: `& | ^ << >>`
- Set (maps): `| & - ^`
- Range: `..`
- Regex: `~ ~i ~f`
- Map/filter: `-> ?>`
- Path unary: `$pa $pp $pb $pn $pe`
- String unary: `$uc $lc $lt $rt $st`
- File read unary: `$in`
- File write: `$out`
- Shell: `|` and `=|`

# Appendix B — Keywords Summary

`if else endif`
`for foreach endfor`
`case is has contains or endcase`
`while endwhile`
`def end return`
`try catch then endtry`
`struct endstruct`
`enum`
`module use namespace`
`test endtest assert doc`
`async var pause |`
`debug continue break exit`
`print println log logging`
`cls at pane input prompt `
`on do`

# Appendix C — Built-in constants

`true`, `false`, `nil`, `NaN`

# Appendix D — Standard Library Categories

Za’s standard library calls are built in and require no module imports.

This appendix lists the available calls **by category**.

> This appendix does not repeat full per-function documentation. The Za REPL supports `help` and `func(...)` lookups.
> Also, the library is covered here: [za standard library](https://zalang.org/user/data/za/funpages/)

## args

**Functions (3):**

These functions are namespace-local and are called with the `args::` prefix.

args::help, args::parse, args::run

## array

**Functions (22):**

argmax, argmin, concatenate, det, det_big, find, flatten, identity, inverse,
inverse_big, mean, median, ones, rank, reshape, squeeze, stack, std, trace, variance,
where, zeros

## auth

**Functions (6):**

open_text, password_hash, password_verify, random_token, seal_text, secure_compare

## conversion

**Functions (49):**

as_bigf, as_bigi, as_bool, as_float, as_float32, as_int, as_int16, as_int32, as_int64,
as_int8, as_string, as_uint, as_uint16, as_uint32, as_uint64, as_uint8, asc, base64d,
base64e, btoi, byte, char, dtoo, f2n, format_currency, hex_decode, hex_encode,
human_size, is_number, itob, json_decode, json_encode, json_format, json_query, m2s,
maxuint, md2ansi, otod, pp, read_struct, s2m, str, table, to_typed, type, typeof,
url_decode, url_encode, write_struct

## cron

**Functions (4):**

cron_next, cron_parse, cron_validate, quartz_to_cron

## date

**Functions (18):**

date, date_human, epoch_nano_time, epoch_time, format_date, format_time, now, time_diff,
time_dom, time_dow, time_hours, time_minutes, time_month, time_nanos, time_seconds,
time_year, time_zone, time_zone_offset

## db

**Functions (10):**

db_begin, db_close, db_commit, db_exec, db_export, db_init, db_open, db_query, db_query_page,
db_rollback

## error

**Functions (13):**

error_call_chain, error_call_stack, error_default_handler, error_emergency_exit,
error_extend, error_filename, error_global_variables, error_local_variables,
error_message, error_source_context, error_source_line_numbers, error_source_location,
error_style

## ffi

**Functions (128):**

c_alloc, c_alloc_array, c_alloc_array_uninit, c_alloc_bytes, c_alloc_floats32,
c_alloc_floats64, c_alloc_int16s, c_alloc_int32s, c_alloc_int64s, c_alloc_int8s,
c_alloc_struct, c_alloc_uint16s, c_alloc_uint32s, c_alloc_uint64s, c_alloc_uint8s,
c_alloc_uninit, c_array_bulk_get_float32, c_array_bulk_get_float64,
c_array_bulk_get_int16, c_array_bulk_get_int32, c_array_bulk_get_int64,
c_array_bulk_get_int8, c_array_bulk_get_uint16, c_array_bulk_get_uint32,
c_array_bulk_get_uint64, c_array_bulk_get_uint8, c_array_bulk_set_float32,
c_array_bulk_set_float64, c_array_bulk_set_int16, c_array_bulk_set_int32,
c_array_bulk_set_int64, c_array_bulk_set_int8, c_array_bulk_set_uint16,
c_array_bulk_set_uint32, c_array_bulk_set_uint64, c_array_bulk_set_uint8,
c_array_copy_from_c_float32, c_array_copy_from_c_float64, c_array_copy_from_c_int16,
c_array_copy_from_c_int32, c_array_copy_from_c_int64, c_array_copy_from_c_int8,
c_array_copy_from_c_uint16, c_array_copy_from_c_uint32, c_array_copy_from_c_uint64,
c_array_copy_from_c_uint8, c_array_copy_to_c_float32, c_array_copy_to_c_float64,
c_array_copy_to_c_int16, c_array_copy_to_c_int32, c_array_copy_to_c_int64,
c_array_copy_to_c_int8, c_array_copy_to_c_uint16, c_array_copy_to_c_uint32,
c_array_copy_to_c_uint64, c_array_copy_to_c_uint8, c_array_get_float32,
c_array_get_float64, c_array_get_int16, c_array_get_int32, c_array_get_int64,
c_array_get_int8, c_array_get_uint16, c_array_get_uint32, c_array_get_uint64,
c_array_get_uint8, c_array_set_float32, c_array_set_float64, c_array_set_int16,
c_array_set_int32, c_array_set_int64, c_array_set_int8, c_array_set_uint16,
c_array_set_uint32, c_array_set_uint64, c_array_set_uint8, c_fclose, c_fopen, c_free,
c_free_struct, c_get_byte, c_get_byte_at_addr, c_get_double, c_get_double_at_addr,
c_get_float, c_get_float32, c_get_float32_at_addr, c_get_float_at_addr, c_get_int16,
c_get_int16_at_addr, c_get_int32, c_get_int32_at_addr, c_get_int64, c_get_int64_at_addr,
c_get_symbol, c_get_uint16, c_get_uint16_at_addr, c_get_uint32, c_get_uint32_at_addr,
c_get_uint64, c_get_uint64_at_addr, c_new_string, c_null, c_ptr_is_null, c_ptr_to_int,
c_ptr_to_string, c_set_byte, c_set_byte_at_addr, c_set_double, c_set_double_at_addr,
c_set_float, c_set_float32, c_set_float32_at_addr, c_set_float_at_addr, c_set_int16,
c_set_int16_at_addr, c_set_int32, c_set_int32_at_addr, c_set_int64, c_set_int64_at_addr,
c_set_string, c_set_uint16, c_set_uint16_at_addr, c_set_uint32, c_set_uint32_at_addr,
c_set_uint64, c_set_uint64_at_addr, c_unmarshal_struct

## file

**Functions (17):**

fclose, feof, fflush, file_mode, file_size, flock, fopen, fread, fseek, ftell, fwrite,
is_dir, is_file, perms, read_file, stat, write_file

## gzip

**Functions (4):**

gzip_compress, gzip_compress_bytes, gzip_decompress, gzip_decompress_bytes

## html

**Functions (24):**

html_escape, html_unescape, wa, wbody, wdiv, wh1, wh2, wh3, wh4, wh5, whead, wimg, wli,
wlink, wol, wp, wpage, wtable, wtbody, wtd, wth, wthead, wtr, wul

## image

**Functions (22):**

svg_circle, svg_def, svg_def_end, svg_desc, svg_ellipse, svg_end, svg_grid, svg_group,
svg_group_end, svg_image, svg_line, svg_link, svg_link_end, svg_plot, svg_polygon,
svg_polyline, svg_rect, svg_roundrect, svg_square, svg_start, svg_text, svg_title

## ini

**Functions (17):**

ini_add_key, ini_add_key_with_comment, ini_delete_key, ini_delete_section,
ini_get_global, ini_get_key, ini_get_section, ini_has_key, ini_insert_section,
ini_list_keys, ini_meta_update, ini_new_section, ini_read, ini_set_global, ini_set_key,
ini_set_section, ini_write

## internal

**Functions (97):**

ansi, argc, argv, array_colours, array_format, ast, async_wait_startup, await,
bash_versinfo, bash_version, cancel, capture_shell, clear_line, clktck, coproc,
cursoroff, cursoron, cursorx, defined, drain, dump, dup, echo, enum_all, enum_names,
eval, exec, execpath, expect, exreg, format_stack_trace, func_categories,
func_descriptions, func_inputs, func_namespace_metadata, func_outputs, funcref, funcs,
get_col, get_cores, get_mem, get_row, has_colour, has_shell, has_term, home, hostname,
import_errors, import_has_errors, interpol, key, keypress, lang, last, last_err, len,
local, lock, log_queue_status, logging_stats, mdump, os, pane_c, pane_h, pane_r, pane_w,
panic, permit, pid, ppid, release_id, release_name, release_version, resume, rlen,
set_depth, shell_pid, sizeof, system, sysvar, term, term_h, term_w, thisfunc, thisref,
timeout, tokens, trap, trylock, unlock, unmap, user, utf8supported, varbind, winterm,
zainfo, zsh_version

## list

**Functions (34):**

alltrue, anytrue, append, append_to, avg, col, concat, empty, eqlen, esplit, fieldsort,
head, insert, list_bigf, list_bigi, list_bool, list_fill, list_float, list_int,
list_int64, list_string, max, min, peek, pop, push_front, remove, scan_left, sort,
ssort, sum, tail, uniq, zip

## map

**Functions (4):**

difference, intersect, merge, symmetric_difference

## math

**Functions (36):**

abs, acos, acosh, asin, asinh, atan, atan2, atanh, cos, cosh, deg2rad, e, floor, ibase,
ln, ln10, ln2, log10, log2, logn, numcomma, phi, pi, pow, prec, rad2deg, rand, randf,
round, seed, sin, sinh, tan, tanh, ubin8, uhex32

## metrics

**Functions (7):**

metric_add, metric_deregister, metric_enabled, metric_inc, metric_observe,
metric_register, metric_set

## network

**Functions (31):**

dns_resolve, http_benchmark, http_headers, icmp_ping, icmp_traceroute, net_interfaces,
net_interfaces_detailed, netstat, netstat_established, netstat_interface,
netstat_listen, netstat_process, netstat_protocol, netstat_protocol_info,
netstat_protocols, network_stats, open_files, port_scan, ssl_cert_install_help,
ssl_cert_validate, tcp_available, tcp_client, tcp_close, tcp_ping, tcp_receive,
tcp_send, tcp_server, tcp_server_accept, tcp_server_stop, tcp_traceroute, traceroute

## notify

**Functions (7):**

ev_event, ev_exists, ev_mask, ev_watch, ev_watch_add, ev_watch_close, ev_watch_remove

## os

**Functions (44):**

can_read, can_write, cd, chmod, chown, chroot, copy, cwd, delete, dir, env, get_env,
glob, group_add, group_del, group_info, group_list, group_membership, groupname,
is_device, is_pipe, is_setgid, is_setuid, is_socket, is_sticky, is_symlink, mkdir,
mkdir_p, parent, readlink, rename, set_env, symlink, sync, temp_dir, temp_file, touch,
truncate, umask, user_add, user_del, user_info, user_list, username

## package

**Functions (5):**

install, is_installed, service, uninstall, vcmp

## pcre

**Functions (3):**

reg_filter, reg_match, reg_replace

## rt

**Functions (36):**

These functions are namespace-local and are called with the `rt::` prefix.

rt::add, rt::ansi_art, rt::ansi_art_file, rt::append, rt::bind_key, rt::clear,
rt::clipboard_get, rt::clipboard_set, rt::close, rt::color_index, rt::color_rgb,
rt::create, rt::focus, rt::focused, rt::from_md, rt::get, rt::invalidate, rt::notify,
rt::open, rt::poll, rt::post, rt::put, rt::remove, rt::render, rt::resume, rt::set,
rt::set_title, rt::size, rt::submit, rt::suspend, rt::synchronized_output,
rt::theme_default, rt::theme_from_tui, rt::theme_get, rt::theme_set, rt::unbind_key

## smtp

**Functions (13):**

email_add_header, email_base64_decode, email_base64_encode, email_extract_addresses,
email_get_attachments, email_get_body, email_parse_headers, email_process_template,
email_remove_header, email_validate, smtp_send, smtp_send_with_attachments,
smtp_send_with_auth

## string

**Functions (57):**

addansi, bg256, bgrgb, ccformat, clean, collapse, count, fg256, fgrgb, field, fields,
filter, format, get_value, grep, gsub, has_end, has_start, inset, is_utf8, join, keys,
levdist, line_add, line_add_after, line_add_before, line_delete, line_filter, line_head,
line_match, line_replace, line_tail, lines, literal, lower, match, next_match, pad, pos,
progress_bar, replace, reverse, rvalid, sgrep, split, stripansi, stripcc, stripquotes,
strpos, substr, tr, trim, trunc, upper, values, wrap, wrap_text

## sum

**Functions (5):**

md5sum, s3sum, sha1sum, sha224sum, sha256sum

## system

**Functions (21):**

cpu_info, dio, disk_usage, iodiff, mem_info, mount_info, net_devices, nio, pgrep, pkill,
ps_info, ps_map, ps_tree, resource_usage, send_signal, sys_load, sys_resources, top_cpu,
top_dio, top_mem, top_nio

## tui

**Functions (18):**

editor, selector, tui, tui_box, tui_clear, tui_input, tui_menu, tui_new, tui_new_style,
tui_pager, tui_progress, tui_progress_reset, tui_radio, tui_screen, tui_table,
tui_table_select, tui_template, tui_text

## uuid

**Functions (3):**

uuid_generate, uuid_parse, uuid_validate

## web

**Functions (30):**

download, html_escape, html_unescape, net_interfaces, web_cache_cleanup_interval,
web_cache_enable, web_cache_max_age, web_cache_max_memory, web_cache_max_size,
web_cache_purge, web_cache_stats, web_custom, web_display, web_download, web_get,
web_gzip_enable, web_head, web_max_clients, web_post, web_raw_send, web_reply,
web_reply_file, web_serve_decode, web_serve_log, web_serve_log_throttle, web_serve_path,
web_serve_start, web_serve_start_tls, web_serve_stop, web_serve_up

## yaml

**Functions (5):**

yaml_delete, yaml_get, yaml_marshal, yaml_parse, yaml_set

## zip

**Functions (7):**

zip_add, zip_create, zip_create_from_dir, zip_extract, zip_extract_file, zip_list,
zip_remove

<div style="page-break-after: always;"></div>

# Appendix E — Worked Example Script

This appendix walks through the `eg/mon` example script, showing how its display and system-inspection features are put together.

## E.1 What `eg/mon` is

The file identifies itself as a test/diagnostic script: it describes itself as a "Test script for za" and says it displays "key system resource information" in a summary view.

## E.2 Core drawing primitives

Before it gathers any system information, the script defines a small set of terminal-drawing helpers.

`clear(lstart,lend,column)` clears a range of lines by calling `clear_line` in a counted loop.

`header(t)` draws a coloured underline across the pane width, then prints a title at the top. You can see it iterating from 0 to `pane_w()-2` and printing a coloured underscore.

### Vertical and horizontal bars

The script implements its own bar widgets using block characters.

- `vbar(...)` draws a vertical bar for a percentage value, with optional label rendering. It computes unit size `us = vsize / 100f` and uses that to derive the filled height.

- `chart(...)` draws a series of vertical bars by calling `vbar` for each value in `series`. Notice that it derives a per-bar colour by substituting into a template string and evaluating it.

- `bar(...)` draws a horizontal progress bar using partial block characters for quarter steps.

## E.3 Small utility helpers

Several short helpers support later panes:

- `interface_ip(ip_in)` scans `net_devices()` and returns the first IP address of the matching interface name.

- `negreg(inp,matcher)` filters out lines that match a pattern using `continue if match(...)`.

- `shorten(s,l)` truncates long strings and uses an ellipsis if UTF‑8 is supported.

## E.4 Built-in unit test embedded in the script

`eg/mon` includes a small unit test section:

- `logging testfile "mon.test.out"` sets a test log file.

- A `test ... et` block named `"fn_ip"` asserts that the loopback interface IP starts with `127.0.0.`.

## E.5 Environment pane (`showEnv`)

`showEnv()` selects the `envs` pane, redraws its line colour, prints a header, clears a region, and prints system facts such as hostname, user, OS, locale, and distribution information.

A small OS-specific clause is shown via `case os()` where it prints the bash version only for Linux.

## E.6 Files/inodes pane (`showFiles`)

`showFiles()` is guarded to avoid Windows terminal mode: it runs only when `!winterm()`.

It reads Linux kernel counters directly from `/proc` using `$in`, then parses them using string helpers such as `field`, `tr`, and `as_float`.

If either `/proc/sys/fs/file-nr` or `/proc/sys/fs/inode-nr` could not be read, it returns early.

## E.7 Memory pane (`showMem`)

`showMem()` shows two important things:

First, it gathers memory information from **built-in calls**: it calls `mem_info()` and `sys_resources()`, then pulls named fields such as `MemoryTotal`, `MemoryFree`, `MemoryCached`, `SwapFree`, and `SwapTotal`.

Second, it optionally computes "slab" usage details when it has privileges (`access`). It iterates `mem_detailed.Slab` and derives MB sizes from object counts and sizes, then sorts via `fieldsort`.

For display, it uses `mdisplay(...)` which draws a bar and prints a compact size using `smallprint`.

It also displays Za’s own memory usage via `get_mem().alloc` and `get_mem().system`.

## E.8 Process pane (`showProcs`)

`showProcs(ct, uptime)` calls `ps_list(map(.include_cmdline true))` to obtain process info.

It builds `proc_list` as a map keyed by PID, storing a small array of derived metrics including computed CPU percentages.

To present the "top" entries, it serialises rows into a string (`shellout`), sorts with `fieldsort(..., "n", true)` and takes lines (`lines(":17")`) before applying `uniq`.

The display loop uses `fields(p," ")` and the resulting `F[...]` fields for formatted printing. It supports filtering with a regex against `proc_filter`.

## E.9 CPU pane (`showCpu`)

`showCpu(...)` pulls per-core usage from `cpu_info().Usage["cores"]` and uses `prev`/`diff` maps to compute deltas over time.

If the script is still in its initial warm-up period (`sample_start_in-->0`), it prints a message and returns the updated counter.

Core names are sorted alphanumerically (`cpuinfo.keys.sort(map(.alphanumeric true))`).

The pane can show:
- detailed per-activity counters,
- a coloured bar row built from repeated activity glyphs,
- and an optional totals column.

## E.10 Disk pane (`showHdd`)

`showHdd()` uses `disk_usage()` directly. It then filters out unwanted devices using regex conditions under a `case os()` block and continues early for skipped entries.

It assembles a sortable list of anonymous structs containing `usage_pct` from the `usage_percent` field and the mounted path.

It sorts with `ssort(sorted_disks, "usage_pct", false)` and prints a limited number of rows.

Sizes are formatted using the local `hobbitsize(...)` helper and strings are truncated with `shorten(...)`.

## E.11 Network pane (`showNet`)

`showNet(...)` selects the network pane, prints the chosen interface and its IP, then scans `nio()` for that interface.

It keeps previous byte counters (`prev_rbytes`, `prev_tbytes`) and maintains history lists `rblist` and `tblist` by shifting and appending new deltas.

The charts are plotted by mapping the history list through an expression string using `->` and then converting to integers with `.list_int`. The expression clamps values with `[0f:100f]` inside the string.

Finally it prints averaged RX/TX rates using `humansize(...)` scaled by the sampling timeout.

## E.12 Pane layout (`redef_layout`)

`redef_layout(cpu_count,pfilter)` defines the pane grid using repeated `pane define` calls.

It also initialises the network history lists to a fixed length (`net_sample_count = 40`) and draws an origin line for the network chart using a UTF‑8 glyph when supported.

## E.13 Main loop and key handling

The script exits early if there is no output channel (`term_h()==-1`).

It sets up timing (`key_timeout=1000`), determines the gateway interface (`gw_interface()`), and detects privilege level (`access=has_privileges()`).

It computes CPU tick rate via `clktck()` and aborts if unavailable.

Panes are created by calling `redef_layout(cpu_count,pfilter)` after discovering core count (`get_cores()`).

Inside the main `while !quit` loop, it redraws on window changes, captures uptime (`sys_resources().Uptime`), and calls the pane renderers.

The bottom status line prints a human date (`date_human(...)`) and frame time based on `epoch_nano_time()` deltas.

User input is handled with `keypress(key_timeout)` and a `case char(k)` dispatch. It supports changing interface (`i`), process filter (`f`), timeout (`t`), toggling CPU sections (`D`, `B`, `T`), help (`h`), quit (`q`), and redraw on Ctrl‑L (`k==12`).

On exit it restores terminal state and turns the cursor back on.

# Appendix F — C Library Imports (FFI)

## F.1 Introduction and Use Cases

Za's Foreign Function Interface (FFI) is an experimental feature that enables direct calling of C library functions from Za scripts. This allows you to leverage the vast ecosystem of existing C libraries for specialized tasks.

**When to use FFI:**

- Accessing functionality not available in Za's standard library (compression, graphics, specialized formats)
- Interfacing with system libraries (ncurses for terminal UI, libcurl for HTTP)
- Working with existing C-based tools and data formats (SQLite, JSON-C)
- Performance-critical operations implemented in optimized C code

**When NOT to use FFI:**

- Za's standard library already provides the functionality
- Shell commands are simpler and sufficient for the task
- The overhead of C interop outweighs benefits

**Platform support:** FFI is available on Unix/Linux/BSD and Windows in builds with cgo and libffi support. Minimal/no-FFI builds disable it.

## F.2 Loading Libraries with MODULE

C libraries are loaded dynamically using the `MODULE` keyword with an alias:

```za
MODULE "/path/to/library.so" AS alias_name [AUTO]
USE +alias_name
```

The `MODULE` statement loads the shared library and makes its symbols available. The `USE +alias` statement appends the alias to the namespace lookup chain. (use `USE ^alias` to push the namespace to the head of the search list instead if required).

**Common system libraries:**

```za
# Math library
module "/usr/lib/libm.so.6" as m
use +m

# C standard library
module "/usr/lib/libc.so.6" as c
use +c

# libcurl for HTTP operations
module "/usr/lib/libcurl.so.4" as curl
use +curl

# ncurses for terminal UI
module "/usr/lib/libncursesw.so.6" as nc
use +nc

# GLib utility library
module "/usr/lib/libglib-2.0.so.0" as glib
use +glib

# JSON-C for JSON parsing
module "/usr/lib/libjson-c.so.5" as json
use +json

# zlib compression
module "/usr/lib/libz.so.1" as z
use +z

# libgd for graphics
module "/usr/lib/libgd.so.3" as gd
use +gd
```

**Finding library paths:** System libraries are typically in `/usr/lib`, `/usr/lib64`, or `/lib`. Use `ldconfig -p` or `find /usr/lib -name "lib*.so*"` to locate specific libraries.

## F.3 Automatic Header Parsing with AUTO

The `AUTO` clause enables automatic discovery and parsing of C header files to extract constants, enums, and function signatures, eliminating the need to manually declare `#define` values and LIB function signatures.

> **Performance Note:** AUTO imports can be slow on large header file sets (10-30+ seconds for complex libraries like OpenGL or X11). A progress bar displays import progress. Use explicit header paths and specify only needed headers to minimize parsing time. For scripts where startup speed is critical, **manual LIB declarations are much faster** than AUTO, though you lose automatic constant extraction, function discovery, and typedef resolution—requiring you to manually declare each function signature and constant needed. Set `ZA_NO_PROGRESS=1` to disable progress display.

> **Cache control:** Parsed AUTO results are cached per module (under
> `~/.cache/za/ffi`, or the Wine/Windows virtual home). `ZA_FFI_NOCACHE=1`
> bypasses the cache (skip read and write; existing files left in place).
> `ZA_FFI_CACHE_CLEAR=1` deletes the module's cache file(s) and forces a fresh
> parse (the cache is then rebuilt).

### F.3.1 Basic Usage

**Auto-discovery** (searches standard include paths):

```za
module "libm.so.6" as m auto
use +m

# M_PI, M_E, and other math constants now available
println M_PI  # 3.141592653589793
```

**Explicit header path:**

```za
module "libc.so.6" as c auto "/usr/include/limits.h"
use +c

println INT_MAX  # 2147483647
```

**Multiple headers:**

```za
module "libgl.so" as gl auto "gl.h" "glext.h"
use +gl
```

### F.3.2 What Gets Parsed

The AUTO clause parses C headers and extracts:

1. **Integer constants** from `#define`:

   - Decimal: `#define MAX_SIZE 1024`
   - Hexadecimal: `#define COLOR_RED 0xFF0000`
   - Octal: `#define PERMS 0o644`
   - Binary: `#define MASK 0b11110000`
   - Bit shifts: `#define FLAG_ENABLED (1 << 3)`
   - Expressions: `#define BUFFER_SIZE (1024 * 1024)`

2. **Float constants** from `#define`:

   - Decimal: `#define PI 3.14159265358979323846`
   - Scientific notation: `#define AVOGADRO 6.02214076e23`

3. **String constants** from `#define`:

   - Simple strings: `#define VERSION "1.0.0"`
   - With escape sequences: `#define NEWLINE "line1\nline2"`
   - String concatenation: `#define MSG "Hello " "World"` (transformed to Za syntax)

4. **Character literals** from `#define` (converted to numeric values):

   - Simple characters: `#define TAB_CHAR '\t'` → 9
   - Escape sequences: `#define NULL_CHAR '\0'` → 0, `#define NEWLINE '\n'` → 10
   - ASCII characters: `#define LETTER_A 'A'` → 65
   - Wide character literals: `#define WCHAR_NULL L'\0'` → 0
   - Unicode prefixes: `u'x'`, `U'x'`, `u8"str"` (prefixes preserved during parsing)
   - Used in conditionals: `#if L'\0' - 1 > 0` (tests signedness of wide char)

5. **Enum definitions** (single-line or multiline):

```c
enum Status {
    OK = 0,
    ERROR = -1,
    PENDING = 100
};
```

6. **Function signatures** (auto-generates LIB declarations):

```c
size_t strlen(const char *s);
void *malloc(size_t size);
int printf(const char *format, ...);
BGD_DECLARE(gdImagePtr) gdImageCreateTrueColor(int sx, int sy);
__declspec(dllexport) void exported_function(void);
```

   - Supports simple and pointer return types
   - Supports multiline declarations
   - Supports variadic functions (...)
   - Supports extern and const qualifiers
   - Supports declaration macros (export, visibility, calling conventions)
   - Skips static inline, typedef, and private functions (_prefix)

7. **Constants referencing earlier constants**:

```c
#define BASE_SIZE 1024
#define BUFFER_SIZE (BASE_SIZE * 2)      // Works! = 2048
#define LARGE_BUFFER (BUFFER_SIZE * 4)   // Works! = 8192
```

   - Supports chained references (A → B → C)
   - Limitation: Forward references not supported (constants must be defined in order)
   - Limitation: Circular references fail gracefully (silently skipped)

8. **Typedef declarations**:

```c
typedef unsigned int uint32_t;
typedef struct Point { int x, y; } Point;
typedef Point* PointPtr;
```

   - Simple type aliases
   - Typedef chains (multi-level resolution)
   - Struct and pointer typedefs
   - Function pointer typedefs (see item 13 below)
   - Recursive resolution up to 10 levels with cycle detection
   - Module-scoped (isolated per library alias)
   - Eliminates reliance on heuristics for type guessing
   - **Not parsed**: Array typedefs (future enhancement)

9. **Preprocessor conditionals** (platform-aware parsing):

```c
#ifdef __linux__
  #define BUFFER_SIZE 2048
  int linux_only_func(void);
#endif

#ifndef __WINDOWS__
  #define UNIX_FLAG 1
#endif

#if defined(__LP64__) && VERSION > 1
  typedef unsigned long size_t;  // 64-bit
#elif VERSION == 1
  typedef unsigned int size_t;   // 32-bit legacy
#else
  typedef unsigned short size_t;  // 16-bit
#endif
```

   - Supported directives: `#ifdef`, `#ifndef`, `#if`, `#elif`, `#else`, `#endif`, `#define`, `#include`
   - **`#if` and `#elif`** with full expression evaluation:
     - Numeric comparisons: `>`, `<`, `==`, `!=`, `>=`, `<=`
     - Boolean operators: `&&`, `||`
     - `defined()` operator: `defined(MACRO)` or `defined MACRO`
     - Character literals: `#if L'\0' - 1 > 0` (converted to numeric values)
     - Undefined macros treated as 0 (C preprocessor semantics)
     - Only first true condition in if/elif/else chain activates
     - Example: `#if defined(LINUX) && VERSION > 2`
   - **`#include`** directive with recursion and cycle detection
   - Nested conditionals supported (unlimited depth via stack)
   - Platform macros auto-defined:
     - `__linux__` = "1" (on Linux/BSD systems)
     - `__unix__` = "1" (on Unix-like systems)
     - `__LP64__` = "1" (on 64-bit platforms: amd64, arm64)
     - `__GNUC__` = "4" (always, for GCC compatibility)
     - `__USE_MISC` = "1" (common feature macro)
     - `__USE_XOPEN` = "1" (X/Open compliance)
   - Inactive blocks automatically skipped (not parsed)
   - Enables parsing real system headers (stdio.h, stdlib.h, sys/types.h)
   - Debug output: Set `ZA_DEBUG_AUTO=1` to see condition evaluation
   - **Note**: C literal prefixes preserved during evaluation (`L'x'`, `u'x'`, `U'x'`, `u8"str"`)

10. **Struct definitions** (automatically registered as Za types):

```c
   typedef struct {
       int x;
       int y;
   } Point;

   typedef struct {
       uint8_t rgb[3];
       char name[32];
   } Color;
```

   - C structs found in headers can be declared with `var` (`var p Point`,
     `var c mylib::Color`) and accessed with dot notation.
   - Construct values with Za syntax: `color_t(.rgb [255, 128, 64], .alpha 200)`.
   - Structs can be passed to C functions and returned from them as Za maps.
   - Fixed-size array fields are supported in both construction and marshaling.
   - Field names accept lowercase or capitalized forms.

11. **Numeric type coercion** (comparison operators):

    - `uint8`, `uint16`, `uint32`, `uint64` can be compared with `int`/`int64`
    - Automatic value range checking and safe promotion
    - Example: `color.r == 255` works (uint8 field compared to int literal)
    - Preserves bit precision for uint64 values
    - Applies to: `==`, `!=`, `>`, `<`, `>=`, `<=`

12. **wchar_t support** (platform-aware implicit type alias):

```c
// C header
int get_wchar_size(void);
wchar_t wchar_echo(wchar_t c);
void wchar_fill_array(wchar_t *arr, int len);
```

```za
# Za code - wchar_t automatically mapped
module "./libtest.so" as tw auto "./test.h"
use +tw

size = get_wchar_size()    # Returns 4 on Linux, 2 on Windows
result = wchar_echo(65)    # wchar_t as value → uint16/uint32
wchar_fill_array(ptr, 5)   # wchar_t* as pointer → CPointer
```

    **How it works:**

    - wchar_t size detected at Za startup via `unsafe.Sizeof(C.wchar_t(0))`
    - **Linux/BSD/macOS**: wchar_t = 4 bytes → maps to `uint32`
    - **Windows**: wchar_t = 2 bytes → maps to `uint16`
    - **wchar_t** (value) → mapped to appropriate uint type
    - **wchar_t*** (pointer) → mapped to `CPointer` for wide character strings
    - No new CType needed - uses existing uint infrastructure
    - Zero runtime overhead - detection happens once at startup
    - Transparent to Za code - just pass/receive as integers

    **Compatible with typedefs:**

```c
typedef wchar_t WCHAR;
typedef WCHAR* LPWSTR;
```

    Already handled by existing typedef resolution (item 8 above).

    **Use cases:**

    - ncursesw (wide character terminal UI)
    - readline (Unicode input)
    - ICU (if using wchar_t API)
    - POSIX wcs* functions (wcslen, wcscpy, etc.)
    - Windows wide character APIs (16-bit `wchar_t` on Windows, detected at runtime)

13. **Function pointer typedefs**:

```c
typedef int (*compare_t)(const void*, const void*);
typedef void (*callback_t)(int signal);
typedef double (*math_func_t)(double);
```

   - Parses function pointer signatures from typedef declarations
   - Stores signature metadata (parameter types, return type)
   - Enables type-safe function pointer usage with `c_as_function_ptr()` and `c_call_function_ptr()`
   - Supports complex signatures with struct pointers and multiple parameters
   - Module-scoped (isolated per library alias)
   - See F.12 "Calling Function Pointers" for usage examples

14. **Function pointer fields in structs and unions**:

```c
typedef struct {
    int (*callback)(void*);
    void (*cleanup)(void);
} Handler;

typedef union {
    int (*compare)(int, int);
    void (*action)(void);
} FuncUnion;
```

   - Parses function pointer field declarations like `int (*callback)(void*)`
   - Stores signature metadata for type-safe access
   - Accessible as CPointer values in Za code
   - Can be used with `c_as_function_ptr()` and `c_call_function_ptr()`
   - Works in both struct and union definitions

**Not parsed** (automatically skipped - not errors):

- **Function-like macros**: `#define MAX(a,b) ((a)>(b)?(a):(b))`
- **Function-like macro aliases**: `#define __REDIRECT_FORTIFY __REDIRECT` (identifiers starting with `__` in macro values)
- **Type declarations**: `#define __U_CHAR unsigned char` (contains C type keywords)
- **Forward references**: `#define B (A * 2)` where A is defined later
- **Array typedefs**: `typedef int IntArray[10];`

### F.3.3 Accessing Constants

Constants are accessible via the USE chain or namespace qualification:

```za
module "libpng.so" as png auto
use +png

# Via USE chain (unqualified)
color_type = PNG_COLOR_TYPE_RGB

# Via namespace (qualified)
alpha = png::PNG_COLOR_TYPE_RGBA
```

### F.3.4 Header Auto-Discovery

When no explicit path is provided, AUTO searches for headers in standard locations:

**Search paths** (in order):

1. `/usr/include/<header>`
2. `/usr/local/include/<header>`
3. `/usr/include/<arch>-linux-gnu/<header>` (e.g., x86_64-linux-gnu)
4. `/usr/include/<libname>/<header>` (e.g., curl/curl.h)

**Header name derivation:**

- `libpng.so` → searches for `png.h`
- `libcurl.so` → searches for `curl.h`
- `libjson-c.so` → searches for `json.h`, `json-c/json.h`

### F.3.5 Checking if Constants Exist

Use the `defined()` function to check if a constant is available:

```za
module "libm.so.6" as m auto
use +m

if defined("M_PI")
    println "Pi is available: " + as_string(M_PI)
else
    println "M_PI not found"
endif
```

### F.3.6 Auto-Discovered Function Signatures

AUTO automatically parses function prototypes from headers and generates LIB declarations, eliminating manual function signature declarations.

**Without AUTO:**

```za
module "libc.so.6" as c
use +c

# Must manually declare every function
lib c::strlen(s:string) -> int64
lib c::strcmp(s1:string, s2:string) -> int
lib c::malloc(size:int64) -> pointer
lib c::free(ptr:pointer) -> void

len = strlen("hello")  # Requires manual LIB declaration above
```

**With AUTO:**

```za
module "libgd.so" as gd auto
use +gd

# Functions automatically discovered from headers - no LIB needed!
image = gdImageCreateTrueColor(400, 300)  # Works automatically
if not c_ptr_is_null(image)
    gdImageDestroy(image)                  # Works automatically
endif
```

(Note: Explicit header paths may be needed for libraries where the header filename doesn't match the alias. See F.3.4 for details.)

**What gets auto-discovered:**

- Simple functions: `int foo(int x);`
- Pointer returns: `void *malloc(size_t size);`, `char *strcpy(...);`
- Multiline declarations (automatically normalized)
- Variadic functions: `int printf(const char *fmt, ...);`
- Const/extern qualifiers: `extern size_t fread(...);`
- **Declaration macros in function signatures** (e.g., `BGD_DECLARE(type) function(...);`, `__declspec(dllexport) void func(...);`)
  - Macros are expanded before parsing to correctly identify return types
  - Supports export/calling-convention macros from libraries like libgd and Windows DLLs
  - Enables proper type inference for wrapped return types

**What gets skipped:**

- `typedef` statements
- Object-like `#define` constants (handled separately in constants section)
- `static inline` functions
- Functions starting with `_` (considered private)

**Override mechanism:**

Explicit LIB declarations override auto-discovered signatures:

```za
module "libc.so.6" as c auto
use +c

# AUTO discovers strlen, but we want to override the return type
lib c::strlen(s:string) -> int   # Override: use int instead of int64

len = strlen("hello")  # Uses our override signature
```

### F.3.7 Declaration Macros

Many C libraries use declaration macros to wrap function signatures with platform-specific attributes (calling conventions, visibility, export decorators, etc.). Za's AUTO clause automatically expands these macros to correctly identify the actual return types.

**Examples of declaration macros:**

| Library | Macro | Definition | Used For |
| --- | --- | --- | --- |
| libgd | `BGD_DECLARE(type)` | Expands to platform-specific export qualifiers | Export control on different platforms |
| Windows | `__declspec(dllexport)` | Windows DLL export decorator | DLL symbol visibility |
| GCC/POSIX | `__attribute__((visibility(...)))` | Visibility control | Symbol visibility management |
| POSIX | `WINAPI`, `__stdcall` | Calling conventions | Function calling convention specifiers |

**Problem without macro expansion:**

```c
// Header file (libgd.h)
#define BGD_DECLARE(type) BGD_EXPORT_DATA_PROT type BGD_STDCALL
BGD_DECLARE(gdImagePtr) gdImageCreateTrueColor(int sx, int sy);
```

Without expansion, Za would see this as:

```text
gdImageCreateTrueColor(...) -> void    # WRONG: No visible return type!
```

**Solution with AUTO (macro expansion enabled):**

Za automatically expands the `BGD_DECLARE` macro, then correctly parses:

```text
gdImageCreateTrueColor(...) -> void*<gdImagePtr*>   # CORRECT: Pointer return type identified
```

**How it works:**

1. AUTO scans for macro calls in function declarations (e.g., `MACRO_NAME(...) function_name(...)`)
2. Looks up the macro definition from the parsed header
3. Substitutes parameters (e.g., `type` → `gdImagePtr`)
4. Recursively expands any nested macros
5. Parses the expanded declaration to extract the real return type

**Real-world example:**

```za
module "libgd.so" as gd auto
use +gd

# AUTO automatically handles BGD_DECLARE(gdImagePtr) expansion
# No manual LIB declaration needed - return type is correctly identified as pointer
image = gdImageCreateTrueColor(400, 300)

if c_ptr_is_null(image)
    panic("Failed to create image")
endif
```

**Limitations:**

- Macro expansion is limited to function-like macros in function declarations
- Forward references in macro definitions are not supported
- Circular macro references are prevented (max 500 expansion iterations)

### F.3.8 Error Handling

If AUTO cannot find or parse headers:

- A **warning** is printed to stderr
- Module still loads successfully
- Functions remain accessible (constants unavailable)

```text
Warning: failed to parse headers for png: header file not found
  Searched: /usr/include/png.h, /usr/local/include/png.h, ...
  Hint: Specify explicit path: module "libpng.so" as png auto "/path/to/png.h"
```

### F.3.9 Complete Example

```za
# Load libgd with automatic header parsing
# Header auto-discovery finds /usr/include/gd.h
module "libgd.so" as gd auto
use +gd

# No LIB declarations needed - AUTO discovers function signatures!
# Constants and functions automatically available from gd.h

def create_image(width:int, height:int)
    # gdImageCreateTrueColor is auto-discovered function (no LIB needed)
    # Return type correctly identified as gdImagePtr despite BGD_DECLARE wrapper
    image = gdImageCreateTrueColor(width, height)

    if c_ptr_is_null(image)
        panic("Failed to create image")
    endif

    return image
end

def cleanup_image(image)
    # gdImageDestroy is also auto-discovered
    gdImageDestroy(image)
end

# Usage
img = create_image(640, 480)
println "Image created: 640x480"
cleanup_image(img)
println "Image destroyed"
```

### F.3.10 Benefits Over Manual Constants and LIB Declarations

**Before AUTO (manual constants and LIB declarations):**

```za
module "libgd.so" as gd
use +gd

# Must manually declare every constant
GD_TRUE = 1
GD_FALSE = 0

# Must manually declare every function signature
lib gd::gdImageCreateTrueColor(sx:int, sy:int) -> pointer
lib gd::gdImageDestroy(im:pointer) -> void
lib gd::gdImageColorAllocate(im:pointer, r:int, g:int, b:int) -> int
lib gd::gdImageFill(im:pointer, x:int, y:int, col:int) -> void
# ... dozens more ...
```

**After AUTO (everything automatic):**

```za
module "libgd.so" as gd auto
use +gd

# All constants and functions automatically available!
# GD_TRUE, GD_FALSE, etc. auto-discovered
# gdImageCreateTrueColor, gdImageDestroy, etc. auto-discovered
image = gdImageCreateTrueColor(400, 300)
gdImageDestroy(image)
# ... etc - no manual declarations needed!
```

**Summary of benefits:**

- No manual constant definitions
- No manual LIB function declarations
- Automatically synchronized with header file changes
- Type-safe function calls with auto-discovered signatures
- Reduces boilerplate code by 80-90%

## F.4 Declaring Function Signatures with LIB

C functions require explicit type declarations using the `LIB` keyword. This tells Za how to marshal arguments and return values.

**Syntax:**

```za
lib namespace::function_name(param1:type1, param2:type2, ...) -> return_type
```

**Supported types:**

**Integer types:**

- `int` - C 32-bit integers (int, int32_t)
- `uint` - C 32-bit unsigned integers (unsigned int, uint32_t)
- `int8` - C 8-bit signed integers (int8_t) - range: -128 to 127
- `uint8` / `byte` - C 8-bit unsigned integers (uint8_t) - range: 0 to 255
- `int16` - C 16-bit signed integers (short, int16_t) - range: -32,768 to 32,767
- `uint16` - C 16-bit unsigned integers (unsigned short, uint16_t) - range: 0 to 65,535
- `int64` - C 64-bit signed integers (long long, int64_t, off_t, ptrdiff_t)
- `uint64` - C 64-bit unsigned integers (unsigned long long, uint64_t, size_t)
- `intptr` - Pointer-sized signed integer (intptr_t) - maps to int64
- `uintptr` - Pointer-sized unsigned integer (uintptr_t) - maps to uint64

**Floating-point types:**

- `float` - C single-precision float (32-bit)
- `double` - C double-precision float (64-bit, preferred for floating-point)
- `longdouble` - C extended precision float (long double, 80-bit on x86-64)

**Other types:**

- `string` - C null-terminated string (char*)
- `pointer` - Generic pointer (void*, struct pointers)
- `void` - Return type only (function returns nothing)
- `bool` - C boolean type
- `struct<TypeName>` - Struct passed by value
- `struct TypeName` - C-style syntax, auto-converted to `struct<TypeName>`
- `struct TypeName *` - C-style pointer, auto-converted to `pointer`

**Array types:**

- `[]int` - C pointer to int array (int*)
- `[]float64` - C pointer to double array (double*)
- `[]uint8` - C pointer to unsigned char array (uint8_t*)
- `[]int64` - C pointer to long long array (long long*)
- `[]uint` - C pointer to unsigned int array (unsigned int*)
- `[]uint16` - C pointer to unsigned short array (uint16_t*)
- `[]uint64` - C pointer to unsigned long long array (uint64_t*)
- `[]int8` - C pointer to signed char array (int8_t*)
- `[]int16` - C pointer to short array (short*)
- `[]bool` - C pointer to unsigned char array (0/1 values)
- `[]string` - C pointer to string pointer array (char**)

**Examples covering all type combinations:**

```za
# Math functions (double parameters and returns)
lib m::sqrt(x:double) -> double
lib m::pow(x:double, y:double) -> double
lib m::sin(x:double) -> double
lib m::floor(x:double) -> double

# String functions (string and pointer types)
lib c::strlen(s:string) -> pointer         # Returns size_t as pointer
lib c::strcmp(s1:string, s2:string) -> int
lib c::strcpy(dest:pointer, src:string) -> pointer
lib c::strcat(dest:pointer, src:string) -> pointer

# Memory management (pointer and int)
lib c::malloc(size:int) -> pointer
lib c::calloc(nmemb:int, size:int) -> pointer
lib c::free(ptr:pointer) -> void           # void return (no value)
lib c::memcpy(dest:pointer, src:pointer, n:int) -> pointer

# File operations (string, pointer returns)
lib c::fopen(filename:string, mode:string) -> pointer
lib c::fclose(stream:pointer) -> int
lib c::fwrite(ptr:pointer, size:int, nmemb:int, stream:pointer) -> int

# Environment access (string return)
lib c::getenv(name:string) -> string

# GLib functions (various return types)
lib glib::g_strdup(str:string) -> string
lib glib::g_malloc(n_bytes:int) -> pointer
lib glib::g_free(mem:pointer) -> void
lib glib::g_random_int() -> int
lib glib::g_random_double() -> double
lib glib::g_strcmp0(str1:string, str2:string) -> int

# JSON-C functions (pointer-heavy)
lib json::json_object_new_object() -> pointer
lib json::json_object_new_string(s:string) -> pointer
lib json::json_object_new_int(i:int) -> pointer
lib json::json_object_object_add(obj:pointer, key:string, val:pointer) -> void
lib json::json_object_to_json_string(obj:pointer) -> string
lib json::json_object_put(obj:pointer) -> void

# Graphics (libgd)
lib gd::gdImageCreate(width:int, height:int) -> pointer
lib gd::gdImageColorAllocate(im:pointer, r:int, g:int, b:int) -> int
lib gd::gdImageDestroy(im:pointer) -> void

# Array parameters - automatic conversion to C pointers
lib arr::sum_int_array(data:[]int, len:int) -> int
lib arr::average_float_array(values:[]float64, len:int) -> double
lib arr::double_int_array(data:mut []int, len:int) -> void
lib arr::fill_sequence(arr:mut []int, len:int, start:int) -> void
```

**Variadic functions** (experimental):

```za
# Functions with variable arguments
lib c::printf(fmt:string, ...args) -> int
```

**Optional return types:** Functions that perform side effects without returning meaningful values use `-> void`.

## F.4.4 Arrays as Function Parameters

Za automatically converts Za arrays to C pointers when passing them to C functions. This eliminates the need for verbose manual memory allocation patterns like `c_alloc()` and `c_set_byte()`.

### Basic Usage

**Read-only arrays:**

Za arrays are automatically converted to C pointers and passed to C functions without any extra work:

```za
module "libarray.so" as arr auto "array.h"
use +arr

# Arrays are automatically converted to C pointers
data = [1, 2, 3, 4, 5]
sum = arr::sum_int_array(data, 5)  # Automatically converts to int*
println "Sum: {sum}"  # 15

# Float arrays
values = [1.5, 2.5, 3.5]
avg = arr::average_float_array(values, 3)  # Automatically converts to double*
println "Average: {avg}"  # 2.5
```

**Mutable arrays (C function modifies in place):**

Use the `mut` keyword to allow C functions to modify array contents:

```za
# Mutable array - C function can modify values
buffer = [10, 20, 30]
arr::double_int_array(mut buffer, 3)  # Values are doubled in place

println buffer[0]  # 20
println buffer[1]  # 40
println buffer[2]  # 60
```

### Supported Array Types

All numeric types are supported:

```za
# Create arrays of any supported type
int_array = [1, 2, 3, 4, 5]
float_array = [1.5, 2.5, 3.5]
byte_array = [0xFF, 0xFE, 0xFD]
uint64_array = [1000000000000, 2000000000000]

# Pass to C functions
sum = lib::process_ints(int_array, 5)
doubled = lib::scale_floats(float_array, 3, 2.0)
checksum = lib::compute_checksum(byte_array, 3)

# String arrays are also supported
args = ["program", "--option", "value"]
count = lib::count_args(args, 3)
```

### How It Works

1. **Memory allocation**: Za automatically allocates C memory for the array
2. **Data copying**: Array elements are copied to the C buffer
3. **Pointer passing**: The pointer is passed to the C function
4. **Memory cleanup**: Allocated memory is automatically freed after the call
5. **Mutable updates**: If `mut` is used, modifications are copied back to the Za array

**Example: Building pixel data**

Before (verbose):

```za
row = c_alloc(ROW_SIZE)
for x = 0 to WIDTH - 1
    offset = x * 3
    c_set_byte(row, offset, r)
    c_set_byte(row, offset + 1, g)
    c_set_byte(row, offset + 2, b)
endfor
png_write_row(png_ptr, row)
c_free(row)
```

After (automatic):

```za
row = []
for x = 0 to WIDTH - 1
    row = append(row, r)
    row = append(row, g)
    row = append(row, b)
endfor
png_write_row(png_ptr, row)  # Automatic allocation and cleanup!
```

### Edge Cases

**Empty arrays:** Handled correctly (passed as null pointers)

```za
empty = []
result = lib::sum_array(empty, 0)  # C receives NULL pointer and count=0
```

**Large arrays:** No practical size limit (limited only by available memory)

```za
large = [1..100000]  # Create array with 100,000 elements
result = lib::process(large, 100000)  # Automatically allocated and managed
```

### Benefits

- **Cleaner code**: No more verbose `c_alloc()` + loop of `c_set_byte()` calls
- **No memory leaks**: Automatic cleanup prevents leaks from forgotten `c_free()`
- **Self-documenting**: Direct array literals show the data being passed
- **Less error-prone**: Eliminates manual index calculation and offset management
- **Dynamic building**: Use `append()` to build arrays in loops without manual memory management
- **Typical reduction**: Bitmap font code: ~469 lines → ~30 lines (87% reduction)

## F.4.5 Passing Structs by Reference with `mut`

The `mut` keyword allows passing VAR-declared structs by reference to C functions, enabling C code to modify struct fields in place. This is the preferred method for "out parameters" with AUTO-registered structs.

#### Basic Usage

```za
module "libexample.so" as ex auto "example.h"
use +ex

# Declare struct variable (type from AUTO)
var result ex::ResultStruct

# Initialize fields
result.status = 0
result.value = 0

# Pass by reference - C function modifies fields
ex::compute(10, 20, mut result)

# Access modified fields directly
println "Status:", result.status
println "Value:", result.value
```

#### How It Works

1. **Declaration**: `var name namespace::Type` creates a struct variable from AUTO-parsed C header
2. **Field Access**: Use dot notation (e.g., `result.status`, `result.value`)
3. **Pass by Reference**: Use `mut` prefix when calling C functions that take pointer parameters
4. **Automatic Updates**: C modifications are immediately visible in Za without unmarshaling

#### Comparison with Manual Marshaling

**With `mut` (recommended for AUTO structs):**

```za
var color x11::XColor
color.red = 255 * 256
color.green = 128 * 256
color.blue = 0
XAllocColor(display, colormap, mut color)
# color.pixel is now set by C
```

**Manual marshaling (for non-AUTO structs):**

```za
color_ptr = c_alloc_struct("XColor")
# ... set fields via marshaling ...
XAllocColor(display, colormap, color_ptr)
color = c_unmarshal_struct(color_ptr, "XColor")
c_free_struct(color_ptr)
```

#### When to Use `mut`

**Use `mut` when:**

- Struct type is AUTO-registered from C headers
- C function needs to modify struct fields (out parameter)
- You want clean, readable code with dot notation

**Use manual marshaling when:**

- Struct is not AUTO-registered (manually defined in Za)
- Need explicit control over memory allocation
- Working with complex nested structures

#### X11 Color Allocation Example

```za
module "/usr/lib/libX11.so.6" as x11 auto "/usr/include/X11/Xlib.h"
use +x11

def alloc_colour(r, g, b)
    # Declare XColor struct from AUTO header
    var color x11::XColor

    # Set RGB values (X11 uses 16-bit: 0-65535)
    color.pixel = 0
    color.red = r * 256
    color.green = g * 256
    color.blue = b * 256
    color.flags = 0
    color.pad = 0

    # XAllocColor modifies color.pixel
    status = XAllocColor(display, colormap, mut color)

    if status == 0
        return 0  # Allocation failed
    endif

    # Return the allocated pixel value
    return color.pixel
end

# Usage
red = alloc_colour(255, 0, 0)
green = alloc_colour(0, 255, 0)
blue = alloc_colour(0, 0, 255)
```

#### Requirements

- Struct type must be registered via `AUTO` header parsing
- Struct fields are accessed with dot notation
- C function signature must accept pointer (not by-value)

When you use `mut structname`, C updates the struct in place and the changes
are immediately visible in Za. This avoids manual heap allocation, copying, and
deallocation.

#### Related Sections

- **F.3.10**: AUTO struct registration from headers
- **F.10.2**: Struct marshaling reference (alternative approach)

## F.4.6 Global Variable Fallback for `mut` Parameters

When using the `mut` keyword to pass a variable to a C function, Za now checks both local and global scopes for the variable. If a local variable with the given name doesn't exist, Za will look for a global variable with the same identifier.

### How It Works

**Variable scope resolution for `mut` parameters:**

1. First: Look for local variable in current function scope
2. Second: Look for global variable with same identifier
3. Error: If neither exists, report undefined variable

Local variables take precedence over globals, maintaining backward compatibility.

### Basic Example

```za
# Global variable
global_buffer = [10, 20, 30]

def modify_global()
    # Pass global variable to C function using mut
    arr::double_int_array(mut global_buffer, 3)
    # global_buffer is now [20, 40, 60]
    println global_buffer[0]  # 20
end

modify_global()

# Can also use global in main scope
arr::double_int_array(mut global_buffer, 3)  # Works here too
```

### Local Variable Precedence

Local variables shadow globals:

```za
global_data = [1, 2, 3]

def process()
    # Local variable shadows global
    var local_data = [10, 20, 30]

    # This modifies the local variable, not the global
    arr::double_int_array(mut local_data, 3)
    println local_data[0]     # 20
end

process()
println global_data[0]  # Still 1 (unchanged)
```

### Thread Safety

Global variable updates via `mut` parameters are protected with locks to ensure thread-safe access in concurrent scenarios.

### When to Use Global `mut` Parameters

**Good use cases:**

- Shared configuration or state modified by C functions
- Large buffers that all functions need to access
- Results from C functions that populate global state

**Avoid when:**

- Local variables would be clearer (prefer local when possible)
- Function semantics require explicit parameter passing
- You want to avoid implicit global state changes

## F.4.7 Output Parameter Declaration: `var name mut`

The `var name mut` syntax declares variables with unknown types that will be determined by the result of FFI calls. This is useful for receiving opaque pointers and complex types from C functions without pre-declaring their types.

### Basic Usage

```za
# Declare a variable with unknown type (will be determined by FFI call)
var buffer mut

# Pass to C function as output parameter - type is determined from result
arr::fill_sequence(mut buffer, 3, 100)

# Variable now has proper type (array in this case) from FFI call result
println buffer[0]  # 100
println buffer[1]  # 101
println buffer[2]  # 102

# After FFI assignment, variable can be used normally
buffer[0] = 200
println buffer[0]  # 200
```

### When to Use `var name mut`

This syntax is specifically for declaring output parameters that will receive their type and initial value from C functions. Use it when:

1. **Opaque pointers from C** - You receive a pointer to an unknown struct type:

```za
var font mut
# FreeType function fills the font pointer - type unknown until call
arr::create_font(mut font, "/path/to/font.ttf")
# font now has proper type from C function result
```

2. **Complex C types** - You need to receive struct/union types without pre-declaring them:

```za
var result mut
# C function writes struct data to result parameter
my_lib::get_struct_data(mut result)
# result gains proper type automatically from C data
```

3. **When type is truly unknown** - C function returns data with type determined at runtime:

```za
var data mut
# C function determines what data structure to create
lib::fetch_data(mut data, some_config)
# data now typed based on what C returned
```

### How Type Determination Works

When a `mut`-declared variable is used as an output parameter (`mut varname`):

1. **Before FFI call**: Type is unknown (`koutparam`), value is `nil`
2. **During FFI call**: C function writes to the variable
3. **After FFI call**: Za inspects the returned value and automatically sets:
   - `IKind`: The appropriate type constant (kint, ksint, kmap, etc.)
   - `IValue`: The actual value
   - `ITyped`: Set to true (type is now known)

### Type Mapping on Return

Supported return types are automatically determined:

| C Return Type | Za Type | IKind |
| --- | --- | --- |
| `int` | `int` | `kint` |
| `int[]` | `[]int` | `ksint` |
| `float64` | `float` | `kfloat` |
| `float64[]` | `[]float` | `ksfloat` |
| `float32` | `float32` | `kfloat32` |
| `float32[]` | `[]float32` | `ksfloat32` |
| Struct/pointer | `any` | `kany` |
| Map data | `map` | `kmap` |
| All other types | (mapped accordingly) | (appropriate kind) |

### Comparison: `var name mut` vs Pre-Declaration

**With `var name mut` (for FFI output parameters with unknown type):**

```za
var result mut
# Pass as output parameter to C function
lib::get_result(mut result)
# result now has proper type determined by C function
```

**With pre-declared type (when type is known):**

```za
var result []int  # Must know type upfront
result = []  # Initialize with empty array
lib::fill_result(mut result)  # C function fills it
```

The `var name mut` syntax is specifically for cases where the type is truly unknown at declaration time and will be determined by the FFI call.

### Key Behavior

- **Pre-declaration required**: Still must use `var name mut` syntax (prevents typos)
- **Type flexibility**: Variable type determined by first assignment, not by syntax
- **Thread-safe**: Works with both local and global variables with proper locking
- **No implicit creation**: Unlike looser languages, Za requires explicit `var` declaration
- **Full type support**: Supports all Za types including complex structs and arrays

### Examples

**Receiving array from C function as output parameter:**

```za
var filled_array mut
# Pass to C function which will fill it
lib::fill_sequence(mut filled_array, 5, 100)
# filled_array is now typed as []int with values [100, 101, 102, 103, 104]
println filled_array[0]  # 100
```

**Global output parameter:**

```za
var global_result mut

def fetch_from_c()
    # C function writes to global output parameter
    c_library::get_data(mut global_result)
    # global_result now contains C data with proper type
    println global_result
end

fetch_from_c()
```

**Using output parameters in function:**

```za
# Multiple variables with unknown types from different C calls
var config, data mut

lib::load_config(mut config, "config.ini")
lib::load_data(mut data, "data.bin")

# Both are now properly typed based on what C functions returned
if config
    println "Config loaded"
endif
```

### Advantages Over Manual Marshaling

| Aspect | `var mut` | Manual Marshaling |
| --- | --- | --- |
| Syntax | Simple: `var x mut` | Complex: `c_alloc()` + setup |
| Type declaration | Automatic | Manual via `c_unmarshal_struct()` |
| Memory management | Automatic | Manual: `c_alloc()` + `c_free()` |
| Readability | Clean | Verbose |
| Performance | Slightly faster | Overhead of allocation/deallocation |

## F.5 Calling C Functions

Once declared with `LIB`, C functions are called using `namespace::function(args)` syntax. The namespace qualifier is optional but **strongly recommended** to avoid conflicts with Za's built-in functions.

**Without namespace qualifier:** Za performs lookup in this order:

1. User-defined function (exact match in `fnlookup`)
2. Explicit namespace qualifier (`name::`)
3. USE chain: explicitly declared C functions (`LIB` declarations)
4. USE chain in order: module user-defined functions, discovered C library symbols, and standard-library category functions
5. stdlib (built-in functions)
6. Current namespace / main:: (global namespace) fallback

**With namespace qualifier:** Za calls the explicitly specified version:

```za
c::strlen(str)     # Always calls libc version
strlen(str)        # Calls libc version if c is in USE chain and LIB is declared
```

**Best practice:** Use explicit namespace qualifiers when you need a specific version. C library functions declared via `LIB` and loaded into the USE chain will shadow Za built-ins of the same name.

#### Examples

```za
use +c
# Simple calls with return values
result = m::sqrt(16.0)           # result = 4.0
power = m::pow(2.0, 8.0)         # power = 256.0
rounded = m::floor(3.7)          # rounded = 3.0

# String operations
len = c_ptr_to_int(c::strlen("Hello"))  # len = 5
cmp = c::strcmp("abc", "xyz")           # cmp < 0

# Memory allocation and use
buffer = malloc(1024)         # Allocate 1KB
memset(buffer, 0, 1024)       # Zero the buffer
free(buffer)                  # Free when done

# File operations (with namespace qualifiers to avoid clash with za's fopen/fclose)
# Important: Many C standard library functions share names with Za's built-in functions.
# For example, Za has its own `fopen()` and `fclose()` functions for file handling that return
# different types than the C versions. Always use explicit namespace qualifiers (`c::`) when
# calling C library functions to avoid accidentally calling Za's built-in version.
# See section F.11.10 for details on namespace conflicts.
fp = c::fopen("/tmp/test.txt", "w")
if !c_ptr_is_null(fp)
    # Write to file
    c::fclose(fp)
endif

# Environment variables (with namespace to avoid confusion with builtin env functions)
home = c::getenv("HOME")
path = c::getenv("PATH")
```

**Type conversions:** Za automatically converts between Za types and C types. Strings become `char*`, integers map to appropriate C integer types, and floats/doubles are preserved. Pointers remain opaque.

## F.5.2 Working with Opaque Pointers as int64 Addresses

When FFI functions return opaque pointers (like `FT_Library` from FreeType or `png_structp` from libpng), Za represents them as `int64` values rather than `CPointerValue` objects. This is necessary because opaque types cannot be materialized as concrete Za objects.

The memory access functions (`c_get_uint32`, `c_get_int32`, etc.) require a `CPointerValue` as the first parameter, which means you cannot directly use them with these opaque pointer values. To solve this, Za provides a parallel set of memory access functions that work directly with `int64` addresses.

### The Problem and Solution

**The Problem:**

```za
# Opaque pointer returned as int64 (from FreeType library)
library_handle = FT_Init_FreeType(mut ft_library)  # Returns int64
face_handle = FT_New_Face(library_handle, font_path, 0, mut face)  # Returns int64

# Calculate struct field offset
glyph_slot_ptr = face_handle + 16  # Valid arithmetic, still int64

# But this fails - c_get_uint32 expects a CPointerValue, not int64:
bitmap_width = c_get_uint32(glyph_slot_ptr, 4)  # ERROR!
```

**The Solution:**
Use the `*_at_addr` functions that accept `int64` addresses directly:

```za
# Same calculation as above
glyph_slot_ptr = face_handle + 16

# Now this works - c_get_uint32_at_addr accepts int64:
bitmap_width = c_get_uint32_at_addr(glyph_slot_ptr, 4)  # OK!
```

### Available `*_at_addr` Functions

All 21 `*_at_addr` functions follow the same pattern and work with opaque pointers (int64 addresses):

**Read functions** - signature: `function_name(address:int64, offset:int) -> type`
- `c_get_byte_at_addr(address, offset)` → int
- `c_get_uint16_at_addr(address, offset)` → int
- `c_get_int16_at_addr(address, offset)` → int
- `c_get_uint32_at_addr(address, offset)` → int
- `c_get_int32_at_addr(address, offset)` → int
- `c_get_uint64_at_addr(address, offset)` → uint
- `c_get_int64_at_addr(address, offset)` → int
- `c_get_float_at_addr(address, offset)` → float
- `c_get_float32_at_addr(address, offset)` → float32
- `c_get_double_at_addr(address, offset)` → float

**Write functions** - signature: `function_name(address:int64, offset:int, value:type)`
- `c_set_byte_at_addr(address, offset, value)` - writes byte
- `c_set_uint16_at_addr(address, offset, value)` - writes uint16
- `c_set_int16_at_addr(address, offset, value)` - writes int16
- `c_set_uint32_at_addr(address, offset, value)` - writes uint32
- `c_set_int32_at_addr(address, offset, value)` - writes int32
- `c_set_uint64_at_addr(address, offset, value)` - writes uint64
- `c_set_int64_at_addr(address, offset, value)` - writes int64
- `c_set_float_at_addr(address, offset, value)` - writes float64 as 32-bit float
- `c_set_float32_at_addr(address, offset, value)` - writes float32 (native, no bounce)
- `c_set_double_at_addr(address, offset, value)` - writes 64-bit double

All functions:
- Accept an `int64` address (from opaque pointers)
- Accept an `int` offset (byte offset within the structure)
- Return the same types as their `CPointerValue` counterparts (see F.6)
- Perform address validation (return 0 or no-op if address is null)
- Are fully compatible with C shared libraries (glibc, OpenGL, SDL, FreeType, libpng, etc.)

### When to Use

- **Use `*_at_addr` functions**: When working with opaque pointers (int64) returned from FFI calls
- **Use regular `c_get_*` / `c_set_*` functions**: When working with pointers from `c_alloc()` or other `CPointerValue` sources (see F.6)
- **Use `mut` keyword**: For AUTO-registered structs that C functions will modify

### Real-World Example: Accessing Nested Struct Fields

This example demonstrates reading nested struct fields through opaque pointers in FreeType:

```za
module "libfreetype.so.6" as ft auto
use +ft

# Initialize FreeType (returns opaque FT_Library handle as int64)
library_ptr = c_alloc(8)
ft_error = FT_Init_FreeType(library_ptr)
ft_library = c_get_int64(library_ptr, 0)  # Extract int64 from buffer
c_free(library_ptr)

# Load font (returns opaque FT_Face handle as int64)
face_ptr = c_alloc(8)
ft_error = FT_New_Face(ft_library, "/usr/share/fonts/TTF/font.ttf", 0, face_ptr)
ft_face = c_get_int64(face_ptr, 0)
c_free(face_ptr)

# Load a glyph for character 'A'
FT_Load_Char(ft_face, 65, 4)  # 4 = FT_LOAD_RENDER

# Navigate opaque struct to get bitmap dimensions
# FT_Face->glyph offset is 16 bytes
glyph_slot_ptr = ft_face + 16

# FT_GlyphSlot->bitmap is at offset 216 bytes
bitmap_ptr = glyph_slot_ptr + 216

# Read bitmap metadata using *_at_addr functions
bitmap_height = c_get_uint32_at_addr(bitmap_ptr, 0)      # rows field
bitmap_width = c_get_uint32_at_addr(bitmap_ptr, 4)       # width field
bitmap_pitch = c_get_int32_at_addr(bitmap_ptr, 8)        # pitch field
bitmap_buffer = c_get_int64_at_addr(bitmap_ptr, 16)      # buffer field (void*)

# Read pixel data from the bitmap buffer
for row = 0 to bitmap_height - 1
    for col = 0 to bitmap_width - 1
        offset = row * bitmap_pitch + col
        pixel = c_get_byte_at_addr(bitmap_buffer, offset)
        if pixel > 0
            println "Pixel ({col}, {row}): {pixel}"
        endif
    endfor
endfor
```

### Why This Is Necessary

1. **Opaque Types**: Many C libraries use opaque pointers that have no C definition available. Za cannot create `CPointerValue` wrappers for types it doesn't know.

2. **Void Pointers**: Return types like `void*` or library-specific types like `png_structp` are represented as `int64` for safety and consistency.

3. **Memory Navigation**: Once you have an opaque pointer, you need to perform arithmetic to navigate to nested struct fields, read values at known byte offsets, and pass calculated addresses to other functions.

4. **Direct Field Access**: C libraries provide accessor macros or documentation specifying byte offsets. The `*_at_addr` functions let you use this information directly without creating intermediate C structures.

### Common Access Patterns

**Pattern 1: Nested struct access**

```za
# Get address of nested struct field
nested_address = opaque_ptr + offset_to_nested_struct

# Read field from nested struct
value = c_get_uint32_at_addr(nested_address, field_offset)
```

**Pattern 2: Array element access**

```za
# Array of int32 at opaque_address, get element 5
element_5 = c_get_int32_at_addr(opaque_address, 5 * 4)  # 4 bytes per int32
```

**Pattern 3: Chain of pointers**

```za
# Read pointer field from opaque struct
pointer_field = c_get_int64_at_addr(opaque_address, pointer_offset)

# Use the pointer field as a new address
value = c_get_uint32_at_addr(pointer_field, value_offset)
```

### See Also

- **F.6 "Helper Functions for FFI"** - Contains the standard `c_get_*` and `c_set_*` functions for working with `CPointerValue` objects. Use these when working with pointers from `c_alloc()` instead of opaque int64 addresses.
- **F.2 "Automatic Type Marshaling with `mut`"** - For simpler handling of C structs that need to be modified by C functions, use the `mut` keyword with AUTO-registered types instead of manual marshaling.

## F.6 Helper Functions for FFI

Za provides built-in helper functions to work with C pointers and memory. This section covers functions that work with `CPointerValue` objects (returned from `c_alloc()` and other standard operations).

**Note:** If you're working with opaque pointers (represented as `int64` values from C library calls like FreeType or libpng), see **F.5.2 "Working with Opaque Pointers as int64 Addresses"** for the parallel `*_at_addr` functions (`c_get_uint32_at_addr`, `c_set_int32_at_addr`, etc.) that work with int64 addresses instead.

### c_ptr_is_null(ptr) -> bool

Checks if a C pointer is null.

```za
fp = c::fopen("/nonexistent", "r")
if c_ptr_is_null(fp)
    println "Failed to open file"
else
    c::fclose(fp)
endif
```

### c_ptr_to_int(ptr) -> int

Converts a C pointer to an integer. Essential for `size_t` return values.

```za
# strlen returns size_t as a pointer
len = c_ptr_to_int(c::strlen("Hello, World!"))  # len = 13
println "Length: {len}"
```

### c_alloc(size:int) -> pointer

Allocates a zero-initialized byte buffer (similar to `calloc`).

```za
buffer = c_alloc(256)
# Use buffer with C functions
c_set_byte(buffer, 0, 65)  # Set first byte to 'A'
# ...
c_free(buffer)
```

### c_free(ptr)

Frees memory allocated by `c_alloc()`.

```za
buf = c_alloc(1000)
# ... use buffer ...
c_free(buf)
```

### c_null() -> pointer

Returns a null C pointer.

```za
null_ptr = c_null()
assert c_ptr_is_null(null_ptr), "Should be null"
```

### c_fopen(path:string, mode:string) -> pointer

Opens a file and returns a `FILE*` pointer. Modes: `"r"`, `"w"`, `"a"`, `"rb"`, `"wb"`, etc.

```za
fp = c_fopen("/tmp/output.txt", "w")
if !c_ptr_is_null(fp)
    # Use with fwrite, fprintf, etc.
    c_fclose(fp)
endif
```

### c_fclose(file_ptr) -> int

Closes a `FILE*` pointer. Returns 0 on success.

```za
result = c_fclose(fp)
assert result == 0, "Failed to close file"
```

### c_set_byte(ptr:pointer, offset:int, value:int)

Sets a byte at a specific offset in a buffer.

```za
buf = c_alloc(256)
c_set_byte(buf, 0, 72)   # 'H'
c_set_byte(buf, 1, 105)  # 'i'
c_set_byte(buf, 2, 0)    # Null terminator
```

### c_get_byte(ptr:pointer, offset:int) -> int

Reads a byte at a specific offset in a buffer.

```za
buf = c_alloc(256)
c_set_byte(buf, 0, 65)
value = c_get_byte(buf, 0)  # Returns 65
println value  # 65
```

### c_get_uint16(ptr:pointer, offset:int) -> int

Reads a 16-bit unsigned integer at a specific byte offset. Useful for reading 16-bit integers from serialized data or C structures.

```za
buf = c_alloc(256)
c_set_uint16(buf, 10, 40000)
val = c_get_uint16(buf, 10)  # 40000
```

### c_get_uint32(ptr:pointer, offset:int) -> int

Reads a 32-bit unsigned integer at a specific byte offset.

```za
# Pack multiple values into buffer
header = c_alloc(16)
c_set_uint32(header, 0, 0x12345678)    # Magic number
c_set_uint16(header, 4, 2)             # Version
c_set_uint16(header, 6, 1024)          # Size

magic = c_get_uint32(header, 0)  # 0x12345678
size = c_get_uint16(header, 6)   # 1024
```

### c_get_int16(ptr:pointer, offset:int) -> int

Reads a 16-bit signed integer at a specific byte offset.

```za
buf = c_alloc(32)
c_set_int16(buf, 0, -1000)
val = c_get_int16(buf, 0)  # -1000
```

### c_get_int32(ptr:pointer, offset:int) -> int

Reads a 32-bit signed integer at a specific byte offset.

```za
coords = c_alloc(12)  # 3 x 4-byte integers
c_set_int32(coords, 0, -500)
c_set_int32(coords, 4, 1000)
c_set_int32(coords, 8, 250)

x = c_get_int32(coords, 0)   # -500
y = c_get_int32(coords, 4)   # 1000
z = c_get_int32(coords, 8)   # 250
```

### c_get_uint64(ptr:pointer, offset:int) -> uint

Reads a 64-bit unsigned integer at a specific byte offset.

```za
buf = c_alloc(16)
c_set_uint64(buf, 0, 9223372036854775807)
val = c_get_uint64(buf, 0)  # Large number
```

### c_get_int64(ptr:pointer, offset:int) -> int

Reads a 64-bit signed integer at a specific byte offset.

```za
buf = c_alloc(16)
c_set_int64(buf, 0, -9223372036854775808)
val = c_get_int64(buf, 0)  # Minimum int64
```

### c_set_uint16(ptr:pointer, offset:int, value:int)

Writes a 16-bit unsigned integer at a specific offset in a buffer.

```za
buf = c_alloc(256)
c_set_uint16(buf, 0, 65535)   # Write max uint16
value = c_get_uint16(buf, 0)  # Read back: 65535
```

### c_set_int16(ptr:pointer, offset:int, value:int)

Writes a 16-bit signed integer at a specific offset in a buffer.

```za
buf = c_alloc(256)
c_set_int16(buf, 0, -32768)  # Write min int16
value = c_get_int16(buf, 0)  # Read back: -32768
```

### c_set_uint32(ptr:pointer, offset:int, value:int)

Writes a 32-bit unsigned integer at a specific offset in a buffer.

```za
buf = c_alloc(256)
c_set_uint32(buf, 4, 4294967295)   # Write max uint32
value = c_get_uint32(buf, 4)       # Read back
```

### c_set_int32(ptr:pointer, offset:int, value:int)

Writes a 32-bit signed integer at a specific offset in a buffer.

```za
buf = c_alloc(256)
c_set_int32(buf, 4, -2147483648)  # Write min int32
value = c_get_int32(buf, 4)       # Read back
```

### c_set_uint64(ptr:pointer, offset:int, value:int)

Writes a 64-bit unsigned integer at a specific offset in a buffer.

```za
buf = c_alloc(256)
c_set_uint64(buf, 8, 18446744073709551615)  # Write max uint64
value = c_get_uint64(buf, 8)                # Read back
```

### c_set_int64(ptr:pointer, offset:int, value:int)

Writes a 64-bit signed integer at a specific offset in a buffer.

```za
buf = c_alloc(256)
c_set_int64(buf, 8, -9223372036854775808)  # Write min int64
value = c_get_int64(buf, 8)                # Read back
```

### c_get_float(ptr:pointer, offset:int) -> float

Reads a 32-bit floating-point number at a specific byte offset. Float values are stored in IEEE 754 format and are limited to about 6-7 significant digits.

```za
buf = c_alloc(256)
c_set_float(buf, 0, 3.14159)      # Write float
value = c_get_float(buf, 0)       # Read back: ~3.14159
```

### c_set_float(ptr:pointer, offset:int, value:float)

Writes a 32-bit floating-point number at a specific offset in a buffer.

```za
# Store physics constants
constants = c_alloc(12)
c_set_float(constants, 0, 9.81)    # Gravity
c_set_float(constants, 4, 299792458.0)  # Speed of light
c_set_float(constants, 8, 6.626e-34)    # Planck's constant

g = c_get_float(constants, 0)
```

### c_get_float32(ptr:pointer, offset:int) -> float32

Reads a float32 (32-bit) at a specific byte offset and returns it as a native Za `float32` — no promotion to `float64`.

```za
buf = c_alloc(256)
c_set_float32(buf, 0, 3.14159h)     # Write float32
value = c_get_float32(buf, 0)       # Read back: float32, ~3.14
```

### c_set_float32(ptr:pointer, offset:int, value:float32)

Writes a float32 at a specific offset. Accepts `float32` natively; use this when working with `[]float32` arrays to avoid the `float64` → `float32` conversion overhead of `c_set_float`.

```za
buf = c_alloc(256)
c_set_float32(buf, 0, 9.81h)    # Write native float32
```

### c_get_double(ptr:pointer, offset:int) -> float

Reads a 64-bit floating-point number (double) at a specific byte offset. Doubles provide higher precision (about 15-16 significant digits) than floats and should be used for scientific calculations.

```za
buf = c_alloc(256)
c_set_double(buf, 0, 3.141592653589793)
value = c_get_double(buf, 0)  # Read back with full precision
```

### c_set_double(ptr:pointer, offset:int, value:float)

Writes a 64-bit floating-point number (double) at a specific offset in a buffer.

```za
# Store high-precision coordinates
matrix = c_alloc(32)  # 4 doubles
c_set_double(matrix, 0, 1.0000000000000001)
c_set_double(matrix, 8, 2.7182818284590452)
c_set_double(matrix, 16, 3.1415926535897932)
c_set_double(matrix, 24, 1.4142135623730951)

val = c_get_double(matrix, 8)  # Read back with precision
```

### c_alloc_array(type_string:string, count:int) -> pointer

Allocates a zero-initialized buffer for `count` elements of a scalar type. The type string must be a primitive scalar (e.g. `"float32"`, `"float64"`, `"int"`, `"uint8"`, `"pointer"`) — no brackets, no slices, no arrays.

Pointers allocated through Za's `c_alloc*`/`c_alloc_array*` helpers record their
allocation size. Pointer-based accessors and `c_set_string` reject negative or
out-of-bounds offsets for those owned buffers; externally obtained/raw pointers
retain their unchecked FFI semantics.

```za
# Allocate 100 float32 elements (400 bytes)
verts = c_alloc_array("float32", 100)

# Allocate 50 int elements
ids = c_alloc_array("int", 50)

# Allocate 10 pointer slots (80 bytes on 64-bit)
handles = c_alloc_array("pointer", 10)
```

### c_alloc_floats32(count:int) -> pointer

Helper for `c_alloc_array("float32", count)`.

```za
buf = c_alloc_floats32(100)  # 400 bytes for 100 float32s
```

### c_alloc_floats64(count:int) -> pointer

Helper for `c_alloc_array("float64", count)`.

```za
buf = c_alloc_floats64(100)  # 800 bytes for 100 float64s
```

### c_alloc_uninit(size:int) -> pointer

Allocates a raw byte buffer **without zero-initialization**. The caller must write every byte before reading, or behavior is undefined (garbage data). Useful for performance-critical scratch buffers that are completely overwritten before use.

```za
# 10 KB scratch buffer — we will write all of it before reading
scratch = c_alloc_uninit(10240)
# ... write every byte ...
```

### c_alloc_array_uninit(type_string:string, count:int) -> pointer

Typed variant of `c_alloc_uninit` — allocates raw (non-zeroed) memory for `count` scalar elements. Same validation rules as `c_alloc_array`.

```za
# 100 float32s — will be fully written before any read
verts = c_alloc_array_uninit("float32", 100)
```

⚠️ **Warning:** Only use `_uninit` variants when you are certain every byte will be written before it is read. Otherwise, use the standard `c_alloc` / `c_alloc_array` functions which zero-initialize.

### c_array_get_float32(ptr:pointer, index:int) -> float

Reads a float32 at element `index` (offset = `index * 4`).

```za
buf = c_alloc_floats32(10)
c_array_set_float32(buf, 5, 3.14)
value = c_array_get_float32(buf, 5)  # ~3.14
```

### c_array_set_float32(ptr:pointer, index:int, value:float)

Writes a float32 at element `index` (offset = `index * 4`).

### c_array_get_float64(ptr:pointer, index:int) -> float

Reads a float64 at element `index` (offset = `index * 8`).

```za
buf = c_alloc_floats64(10)
c_array_set_float64(buf, 3, 2.718281828)
value = c_array_get_float64(buf, 3)
```

### c_array_set_float64(ptr:pointer, index:int, value:float)

Writes a float64 at element `index` (offset = `index * 8`).

### c_array_bulk_set_float32(ptr:pointer, start_index:int, values:[]any)

Writes multiple float32 values starting at element `start_index` in a single FFI call. Each element in `values` is converted to float32 and written at consecutive indices. This is significantly faster than calling `c_array_set_float32` (or `c_set_float`) in a loop because it amortizes the FFI overhead across many elements.

```za
buf = c_alloc_floats32(20)
c_array_bulk_set_float32(buf, 0, [1.0, 2.0, 3.0, 4.0, 5.0])
c_array_bulk_set_float32(buf, 5, [6.0, 7.0, 8.0])
```

Use cases: filling interleaved OpenGL VBOs, particle buffers, instance attribute arrays.

### c_array_bulk_set_float64(ptr:pointer, start_index:int, values:[]any)

Same as `c_array_bulk_set_float32` but writes float64 values (offset = `index * 8`).

### c_array_bulk_get_float32(ptr:pointer, start_index:int, count:int) -> []float

Reads multiple float32 values starting at element `start_index` and returns them as a Za array.
This is the read counterpart to `c_array_bulk_set_float32`. It performs a single FFI call to
read `count` consecutive float32 elements, then returns them as a Za array for native indexing.

```za
buf = c_alloc_floats32(16)
c_array_bulk_set_float32(buf, 0, [1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0,
                               9.0, 10.0, 11.0, 12.0, 13.0, 14.0, 15.0, 16.0])

# Read back all 16 values in one call
vals = c_array_bulk_get_float32(buf, 0, 16)
println vals[0]   # 1.0
println vals[15]  # 16.0

# Read a subset starting at element 4, length 3
subset = c_array_bulk_get_float32(buf, 4, 3)
println subset  # [5.0, 6.0, 7.0]
```

Use cases: reading back OpenGL matrices (MVP, projection, modelview), frustum planes,
instance attribute arrays, particle buffers, and any other C-side float data that needs
to be accessed from Za scripts.

### c_array_bulk_get_float64(ptr:pointer, start_index:int, count:int) -> []float

Same as `c_array_bulk_get_float32` but reads float64 values (offset = `index * 8`).

### Struct Allocation and Marshaling Functions

#### c_alloc_struct(struct_type_name:string) -> pointer

Allocates C memory for a struct type defined in Za. Returns a pointer to the allocated memory.

```za
struct Point
    x int
    y int
endstruct

ptr = c_alloc_struct("Point")
# ptr now points to C memory sized for the Point struct
```

**Important:** The struct must be defined with the `struct` keyword before calling this function.

#### c_free_struct(ptr:pointer)

Frees C struct memory allocated by `c_alloc_struct()`.

```za
ptr = c_alloc_struct("Point")
# ... use the pointer ...
c_free_struct(ptr)
```

#### c_unmarshal_struct(ptr:pointer, struct_type_name:string) -> struct

Reads C memory and converts it to a Za struct. **Note:** For AUTO-registered structs, use the `mut` keyword approach instead (see F.2), which is simpler and automatic.

**Legacy usage** (for manually-defined structs without AUTO):

```za
struct FileStat
    st_mode int
    st_size int
endstruct

# Allocate memory for C to fill
statbuf = c_alloc_struct("FileStat")

# Call C function with pointer
LIB c::stat(pathname:string, statbuf:pointer) -> int
c::stat("/etc/passwd", statbuf)

# Unmarshal C data back to Za struct
stats = c_unmarshal_struct(statbuf, "FileStat")
println "File size:", stats.st_size

c_free_struct(statbuf)
```

## Function Pointer Operations

Za provides functions for working with C function pointers, enabling callbacks from C libraries like qsort comparators, signal handlers, and event-driven libraries.

### c_as_function_ptr(pointer, signature:string) -> CFunctionPointer

Converts a C function pointer to a callable CFunctionPointer object.

**Signature format:** `"param1,param2,...->return_type"`

```za
# Get function pointer from C library
add_ptr_raw = mylib::get_add_function()  # Returns CPointer

# Convert to callable function pointer
add_ptr = c_as_function_ptr(add_ptr_raw, "int,int->int")

# Now callable with c_call_function_ptr
```

**Supported types:** All standard C types (int, float, double, pointer, string, struct types, etc.)

### c_call_function_ptr(func_ptr:CFunctionPointer, ...args) -> any

Calls a C function pointer with the provided arguments.

```za
# Create function pointer
add_ptr = c_as_function_ptr(raw_ptr, "int,int->int")

# Call it
result = c_call_function_ptr(add_ptr, 10, 20)
println result  # 30
```

**Complete example:**

```za
module "./libtest.so" as test auto "./test.h"
use +test

def main()
    # Get function pointer from C library
    add_ptr_raw = test::get_add_ptr()

    # Convert to callable function pointer
    add_ptr = c_as_function_ptr(add_ptr_raw, "int,int->int")

    # Call the function pointer
    result = c_call_function_ptr(add_ptr, 10, 20)
    println "10 + 20 = " + result  # 30

    # Works with different signatures
    compare_ptr = c_as_function_ptr(test::get_compare_ptr(), "int,int->int")
    cmp_result = c_call_function_ptr(compare_ptr, 5, 10)  # -1, 0, or 1
end
```

**Error handling:**
- Returns error if pointer is null
- Validates argument count against signature
- Validates type compatibility against the signature

**Use with AUTO-parsed function pointer typedefs:** When AUTO parses typedef declarations like `typedef int (*compare_t)(const void*, const void*)`, the type information is registered and can be used with these functions.

## Opaque Pointer Functions (int64 Addresses)

The functions described in **F.5.2 "Working with Opaque Pointers as int64 Addresses"** (`*_at_addr` variants) provide parallel access patterns for the basic functions above, but work with opaque pointers (represented as int64) instead of `CPointerValue` objects. See F.5.2 for detailed examples and guidance on when to use `*_at_addr` versus the standard `c_get_*` / `c_set_*` functions.

**Example: Reading wchar_t array values**

```za
# On Linux, wchar_t is 4 bytes
detected_size = get_wchar_size()  # Returns 4
arr_ptr = c_alloc(detected_size * 5)
wchar_fill_array(arr_ptr, 5)

# Read back array elements
for i = 0 to 4
    if detected_size == 2
        val = c_get_uint16(arr_ptr, i * 2)
    else
        val = c_get_uint32(arr_ptr, i * 4)
    endif
    println "Value {i}: {val}"
endfor
c_free(arr_ptr)
```

## F.7 Discovering Functions with help plugin

Za's help system provides runtime introspection of loaded C libraries.

### List all loaded libraries

```za
help plugin
```

**Output:**

```text
Loaded C libraries:
  m -> /usr/lib/libm.so.6 (45 symbols)
  c -> /usr/lib/libc.so.6 (200 symbols)
  json -> /usr/lib/libjson-c.so.5 (89 symbols)

Use 'help plugin <library_name>' for detailed information.
```

### Show library functions

```za
help plugin m
```

**Output:**

```text
C Library: m
Symbols found: 45

Functions:
  acos(x:double) -> double
  asin(x:double) -> double
  atan(x:double) -> double
  ceil(x:double) -> double
  cos(x:double) -> double
  floor(x:double) -> double
  log(x:double) -> double
  pow(x:double, y:double) -> double
  sin(x:double) -> double
  sqrt(x:double) -> double
  tan(x:double) -> double
  ...
```

### Search for a function

```za
help plugin find strlen
```

**Output:**

```text
Searching for function: strlen

Found in 1 library:
  • c

Looking up function signature...

Found in man page:
  size_t strlen(const char *s);

Suggested LIB declaration:
  lib c::strlen(s:string) -> int

For more details:
  • Run: man 3 strlen
  • Online: https://man7.org/linux/man-pages/man3/strlen.3.html
```

**Namespaced search:**

```za
help plugin find c::strlen
help plugin find glib::g_malloc
```

**Man page integration:** Za automatically looks up function signatures from system man pages (section 3) and suggests appropriate `LIB` declarations with C-to-Za type mappings.

### View AUTO-discovered macros

When using the AUTO clause to import C headers, `help plugin <library>` displays discovered macros with status indicators:

```za
module "libc.so.6" as pth auto "/usr/include/pthread.h"
help plugin pth
```

**Output:**

```text
C Library: pth
Path: /usr/include/pthread.h
Symbols found: 89

Discovered Macros:
  ✓ CLOCKS_PER_SEC = ((__clock_t) 1000000)
  ○ PTHREAD_CANCEL_ASYNCHRONOUS = PTHREAD_CANCEL_ASYNCHRONOUS
  ○ PTHREAD_MUTEX_INITIALIZER = { { __PTHREAD_MUTEX_INITIALIZER (PTHREAD_MUTEX_TIMED_NP) } }
  ? pthread_cleanup_push = do {
      __pthread_unwind_buf_t __cancel_buf;
      void (*__cancel_routine) (void *) = (routine);
      ...
  ? pthread_cleanup_pop = do { } while (0);
      } while (0);
      __pthread_unregister_cancel (&__cancel_buf);
      ...

Functions:
  pthread_create(thread:pointer, attr:pointer, start_routine:pointer, arg:pointer) -> int
  pthread_join(thread:uint64, retval:pointer) -> int
  ...
```

**Macro status indicators:**

| Symbol | Color | Meaning |
| --- | --- | --- |
| `✓` | Green | Successfully evaluated - value available as constant |
| `○` | Gray | Skipped - filtered out (references system macros, contains type keywords, etc.) |
| `✗` | Red | Evaluation failed - attempted but encountered error |
| `?` | Gray | Unknown - function-like macro (not evaluated, displayed for reference only) |

**Notes:**

- **Evaluated macros** (✓) are available as constants in your code
- **Function-like macros** (?) with parameters are shown for reference but not evaluated
- **Multi-line macros** preserve their original structure with backslash continuations converted to newlines
- **Skipped macros** (○) are typically system internals or macros that reference undefined identifiers
- Use `ZA_DEBUG_AUTO=1` environment variable to see detailed evaluation diagnostics

## F.8 Type Mapping Reference

**Integer types:**

| C Type | Za Type | Range | Auto-converts from Za types |
| --- | --- | --- | --- |
| `int`, `int32_t` | `int` | -2³¹ to 2³¹-1 | int, uint, int64, uint64 |
| `unsigned int`, `uint32_t` | `uint` | 0 to 2³²-1 | int, uint, int64, uint64 |
| `int8_t` | `int8` | -128 to 127 | int, int64, uint, uint64, uint8 |
| `uint8_t` | `uint8` / `byte` | 0 to 255 | uint8 (native), int, uint, int64 |
| `short`, `int16_t` | `int16` | -32,768 to 32,767 | int, int64, uint, uint64, uint8 |
| `unsigned short`, `uint16_t` | `uint16` | 0 to 65,535 | int, uint, int64, uint64, uint8 |
| `long long`, `int64_t`, `off_t` | `int64` | -2⁶³ to 2⁶³-1 | int, int64, uint, uint64 |
| `unsigned long long`, `uint64_t` | `uint64` | 0 to 2⁶⁴-1 | uint64 (native), int, int64, uint |
| `intptr_t`, `ptrdiff_t` | `int64` | Pointer-sized | int, int64, uint, uint64 |
| `uintptr_t` | `uint64` | Pointer-sized | uint64, int, int64, uint |
| `size_t` | `uint64` | Unsigned pointer-sized | uint64, int, uint |
| `ssize_t` | `int` | Signed pointer-sized | int, int64, uint, uint64 |

**Floating-point types:**

| C Type | Za Type | Notes |
| --- | --- | --- |
| `float` | `float` | 32-bit single precision |
| `double` | `double` | 64-bit double precision (preferred) |
| `long double` | `longdouble` | 80-bit extended precision (may lose precision) |

**Other types:**

| C Type | Za Type | Notes |
| --- | --- | --- |
| `void` | (none) | Return type only |
| `void*` | `pointer` | Generic pointer |
| `char*` | `string` | Null-terminated strings |
| `bool`, `_Bool` | `bool` | Boolean type |
| `struct`, `union` | `pointer` or `struct<name>` | Opaque pointer OR marshaled struct (see F.9.1, F.9.2) |

**Array types:**

| Za Type | C Equivalent | Notes |
| --- | --- | --- |
| `[]int` | `int*` | Dynamic array of integers, automatically converted to pointer |
| `[]float64` | `double*` | Dynamic array of doubles, automatically converted to pointer |
| `[]float32` | `float*` | Dynamic array of floats, automatically converted to pointer |
| `[]uint8` | `uint8_t*`, `unsigned char*` | Byte array, useful for binary data and buffers |
| `[]int64` | `long long*`, `int64_t*` | Dynamic array of 64-bit integers |
| `[]uint` | `unsigned int*` | Dynamic array of unsigned integers |
| `[]uint16` | `uint16_t*`, `unsigned short*` | Dynamic array of 16-bit unsigned integers |
| `[]uint64` | `uint64_t*`, `unsigned long long*` | Dynamic array of 64-bit unsigned integers |
| `[]int8` | `int8_t*`, `signed char*` | Dynamic array of 8-bit signed integers |
| `[]int16` | `short*`, `int16_t*` | Dynamic array of 16-bit signed integers |
| `[]bool` | `unsigned char*` | Dynamic array of booleans (0/1), useful for flags |
| `[]string` | `char**` | Dynamic array of string pointers |

**Array behavior:**

- Arrays are automatically allocated in C memory when passed to C functions
- Memory is automatically freed after the call
- Use `mut array` syntax to capture C modifications back into Za array
- Empty arrays are passed as null pointers
- Element-wise type conversions follow normal Za-to-C mapping rules

**String handling:** Za strings are automatically converted to null-terminated `char*` when passed to C. C strings returned as `string` type are copied into Za memory.

**Pointer considerations:** Pointers to structures are opaque in Za. You cannot access struct fields directly—pass pointers to C functions that know the layout.

**Struct marshaling:** Za supports marshaling structs between Za and C memory. Use `struct<typename>` in LIB declarations for automatic marshaling of input parameters. For "out parameters" where C fills the struct, use manual marshaling with `c_alloc_struct()`, `c_unmarshal_struct()`, and `c_free_struct()`.

## F.9 Complete Working Examples

### F.9.1 Math Operations (libm)

```za
module "/usr/lib/libm.so.6" as m
use +m

LIB m::sqrt(x:double) -> double
LIB m::pow(x:double, y:double) -> double
LIB m::sin(x:double) -> double
LIB m::cos(x:double) -> double
LIB m::floor(x:double) -> double
LIB m::ceil(x:double) -> double

# Calculate hypotenuse
a = 3.0
b = 4.0
c = m::sqrt(m::pow(a, 2.0) + m::pow(b, 2.0))
println "Hypotenuse: {c}"  # 5.0

# Trigonometry (angles in radians)
angle = 3.14159 / 4.0  # 45 degrees
println "sin(45°) = ",m::sin(angle)  # 0.707...
println "cos(45°) = ",m::cos(angle)  # 0.707...

# Rounding
println "floor(3.7) = ",m::floor(3.7)  # 3.0
println "ceil(3.2) = ",m::ceil(3.2)    # 4.0
```

### F.9.2 String Manipulation (libc)

```za
module "/usr/lib/libc.so.6" as c
use +c

LIB c::strlen(s:string) -> pointer
LIB c::strcmp(s1:string, s2:string) -> int
LIB c::strdup(s:string) -> pointer

# String length
len = c_ptr_to_int(c::strlen("Hello, World!"))
println "Length: {len}"  # 13

# String comparison
cmp = c::strcmp("apple", "banana")
if cmp < 0
    println "apple comes before banana"
endif

cmp2 = c::strcmp("test", "test")
println "Equal strings: {cmp2}"  # 0
```

### F.9.3 Memory Management (libc)

```za
module "/usr/lib/libc.so.6" as c
use +c

LIB c::malloc(size:int) -> pointer
LIB c::memset(ptr:pointer, value:int, num:int) -> pointer
LIB c::free(ptr:pointer) -> void

# Allocate buffer
buffer = malloc(1000)
if c_ptr_is_null(buffer)
    println "Memory allocation failed!"
    exit 1
endif

# Initialize memory
memset(buffer, 42, 1000)  # Fill with value 42

# Use buffer...

# Free when done
c::free(buffer)
println "Memory freed"
```

### F.9.4 JSON Processing (libjson-c)

```za
module "/usr/lib/libjson-c.so.5" as json
use +json

LIB json::json_object_new_object() -> pointer
LIB json::json_object_new_string(s:string) -> pointer
LIB json::json_object_new_int(i:int) -> pointer
LIB json::json_object_new_double(d:double) -> pointer
LIB json::json_object_object_add(obj:pointer, key:string, val:pointer) -> void
LIB json::json_object_to_json_string(obj:pointer) -> string
LIB json::json_object_put(obj:pointer) -> void

# Create JSON object
person = json_object_new_object()

# Add fields
json_object_object_add(person, "name", json_object_new_string("Alice"))
json_object_object_add(person, "age", json_object_new_int(30))
json_object_object_add(person, "salary", json_object_new_double(75000.50))

# Convert to JSON string
json_str = json_object_to_json_string(person)
println json_str
# Output: {"name":"Alice","age":30,"salary":75000.5}

# Cleanup
json_object_put(person)
```

### F.9.5 Array Processing

Arrays are automatically converted to C pointers when passed to C functions, eliminating manual memory management:

```za
module "libarray.so" as arr auto "array.h"
use +arr

# Read-only arrays - automatically converted to C pointers
data = [1, 2, 3, 4, 5]
sum = arr::sum_int_array(data, 5)
println "Sum: {sum}"  # 15

# Float arrays
values = [1.5, 2.5, 3.5]
avg = arr::average_float_array(values, 3)
println "Average: {avg}"  # 2.5

# Byte arrays (useful for image data, checksums, etc.)
bytes = [0xFF, 0xFE, 0xFD, 0xFC]
checksum = arr::compute_checksum(bytes, 4)
println "Checksum: {checksum}"

# Mutable arrays - C function modifies values in place
buffer = [10, 20, 30]
arr::double_int_array(mut buffer, 3)
println "After doubling: {buffer[0]}, {buffer[1]}, {buffer[2]}"  # 20, 40, 60

# Build array dynamically
row = []
for x = 0 to 2
    row = append(row, x * 100)
    row = append(row, x * 50)
    row = append(row, x * 25)
endfor
result = arr::process_rgb_row(row, 9)  # 3 pixels × 3 components
println "Processed: {result}"

# String arrays
args = ["program", "--verbose", "--output", "file.txt"]
arg_count = arr::count_args(args, 4)
println "Args: {arg_count}"
```

### F.9.6 Graphics (libgd)

```za
module "/usr/lib/libgd.so.3" as gd
use +gd

LIB gd::gdImageCreate(width:int, height:int) -> pointer
LIB gd::gdImageColorAllocate(im:pointer, r:int, g:int, b:int) -> int
LIB gd::gdImageLine(im:pointer, x1:int, y1:int, x2:int, y2:int, color:int) -> void
LIB gd::gdImageRectangle(im:pointer, x1:int, y1:int, x2:int, y2:int, color:int) -> void
LIB gd::gdImageJpeg(im:pointer, out:pointer, quality:int) -> void
LIB gd::gdImageDestroy(im:pointer) -> void

# Create image
im = gdImageCreate(200, 150)

# Allocate colors
white = gdImageColorAllocate(im, 255, 255, 255)
red = gdImageColorAllocate(im, 255, 0, 0)
blue = gdImageColorAllocate(im, 0, 0, 255)

# Draw shapes
gdImageLine(im, 10, 10, 190, 140, red)
gdImageRectangle(im, 50, 50, 150, 100, blue)

# Save to file
fp = c_fopen("/tmp/output.jpg", "wb")
if !c_ptr_is_null(fp)
    gdImageJpeg(im, fp, 90)  # Quality: 90
    c_fclose(fp)
    println "Image saved to /tmp/output.jpg"
endif

# Cleanup
gdImageDestroy(im)
```

### F.9.7 Terminal UI (ncurses)

```za
module "/usr/lib/libncursesw.so.6" as nc
use +nc

LIB nc::initscr() -> pointer
LIB nc::printw(fmt:string) -> int
LIB nc::mvaddch(y:int, x:int, ch:int) -> int
LIB nc::mvprintw(y:int, x:int, fmt:string) -> int
LIB nc::refresh() -> int
LIB nc::getch() -> int
LIB nc::endwin() -> int

# Initialize screen
stdscr = nc::initscr()

# Print text
nc::printw("Hello from Za FFI!\n")
nc::mvprintw(5, 10, "Press any key to exit...")

# Draw characters
nc::mvaddch(10, 20, 42)   # '*'
nc::mvaddch(10, 21, 42)
nc::mvaddch(10, 22, 42)

# Refresh and wait
nc::refresh()
nc::getch()

# Cleanup
nc::endwin()
```

### F.9.8 X11 Window (Xlib) - Complete AUTO Example

This example demonstrates Za's comprehensive FFI/AUTO capabilities including unions, structs, and auto-discovered constants:

```za
#!/usr/bin/za

# Import X11 with auto header parsing
module "/usr/lib/libX11.so.6" as x11 auto "/usr/include/X11/Xlib.h"
use +x11

WIDTH = 800
HEIGHT = 600

# Open connection to X server
display = XOpenDisplay(c_null())
if c_ptr_is_null(display)
    println "Error: Cannot open X display"
    exit 1
endif

screen = XDefaultScreen(display)
root = XRootWindow(display, screen)
black = XBlackPixel(display, screen)
white = XWhitePixel(display, screen)

# Create window
window = XCreateSimpleWindow(display, root, 0, 0, WIDTH, HEIGHT, 1, black, white)
XStoreName(display, window, "Za FFI X11 Window")

# Select events (using auto-generated constants)
event_mask = x11::ExposureMask | x11::KeyPressMask | x11::ButtonPressMask
XSelectInput(display, window, event_mask)

# Show window
XMapWindow(display, window)
XFlush(display)

println "Window created! Press Ctrl+C in window to close"

# Event loop with XEvent union
event_ptr = c_alloc_struct("XEvent")
running = true

while running
    XNextEvent(display, event_ptr)
    event = c_unmarshal_struct(event_ptr, "XEvent")

    event_type = event["type"]

    if event_type == x11::KeyPress
        key_event = event["xkey"]
        state = key_event["state"]
        keycode = key_event["keycode"]

        println "Key pressed: keycode=" + as_string(keycode)

        # Check for Ctrl+C (Control key + 'c' key)
        if (state & x11::ControlMask) != 0 and keycode == 54
            println "Ctrl+C detected - exiting"
            running = false
        endif
    endif
endwhile

# Cleanup
c_free(event_ptr)
XDestroyWindow(display, window)
XCloseDisplay(display)
println "Done!"
```

**Key features demonstrated:**

- **AUTO header parsing** from `/usr/include/X11/Xlib.h`
- **Auto-generated constants** (`ExposureMask`, `KeyPressMask`, `ControlMask`)
- **Union handling** (`XEvent` union with proper unmarshaling)
- **Struct field access** (nested: `event["xkey"]["state"]`)
- **No LIB declarations needed** - all functions discovered from header
- **Complete integration** - ~50 lines for a working X11 window

Full code: `eg/ffi-x11-window`

## F.10 Advanced Topics

### F.10.1 Opaque Structure Pointers

C structures are handled as opaque pointers. Za doesn't need to know the internal layout:

```za
module "/usr/lib/libglib-2.0.so.0" as glib
use +glib

LIB glib::g_list_append(list:pointer, data:pointer) -> pointer
LIB glib::g_list_length(list:pointer) -> int
LIB glib::g_list_free(list:pointer) -> void

# GList is a struct, but we treat it as an opaque pointer
list = c_null()
list = glib::g_list_append(list, "Item 1")
list = glib::g_list_append(list, "Item 2")
list = glib::g_list_append(list, "Item 3")

length = glib::g_list_length(list)
println "List length: {length}"  # 3

glib::g_list_free(list)
```

### F.10.2 Struct Marshaling Between Za and C

Za supports bidirectional struct marshaling for passing data between Za and C libraries.

#### Three Ways to Use Structs with C

**Note:** For AUTO-registered structs, consider using the `mut` keyword pattern (see F.4.5) for cleaner syntax with out parameters.

1. **Opaque pointers** (`pointer`): When C library manages the struct internally
2. **Marshaled structs**: VAR-declared AUTO structs passed by reference (recommended for out parameters)
3. **Manual marshaling** (`struct<Name>`): When you define the struct in Za and pass data to/from C

#### Defining Structs

Use Za's existing `struct` keyword:

```za
struct Point
    x int
    y int
endstruct
```

#### Automatic Marshaling (Input Parameters)

Use `struct<typename>` in LIB declarations for automatic marshaling:

```za
module "libexample.so" as ex
use +ex

struct Point
    x int
    y int
endstruct

# C function: void draw_point(Point pt)
LIB ex::draw_point(pt:struct<Point>) -> void

# Create Za struct and call - automatic marshaling
point = Point(.x 100, .y 200)
ex::draw_point(point)
```

Za automatically:

1. Allocates C memory for the struct
2. Marshals Za struct fields to C memory layout
3. Passes pointer to C function
4. Frees C memory after the call

#### Using AUTO with Out Parameters (Recommended)

When C functions fill struct data using AUTO-registered structs, use the `mut` keyword for clean, automatic handling:

```za
module "libc.so.6" as c auto "/usr/include/sys/stat.h"
use +c

def get_file_info(filepath)
    # Declare struct variable from AUTO-parsed C header
    var info c::stat

    # Call C function that fills the struct
    # The mut keyword passes by reference, allowing C to modify fields
    result = c::stat(filepath, mut info)

    if result != 0
        return null
    endif

    # Fields are directly accessible - no unmarshaling needed
    return info
end

# Use it
info = get_file_info("/etc/passwd")
if info != null
    println "Size: {info.st_size} bytes"
    println "Owner: UID {info.st_uid}"
    println "Mode: {info.st_mode}"
endif
```

**How it works:**

1. **AUTO clause**: Loads struct definitions from C headers automatically
2. **var declaration**: Creates a struct variable using the C type directly (c::stat)
3. **mut keyword**: Passes the struct by reference, so C can modify fields in-place
4. **Direct access**: Fields are accessible with dot notation - no marshaling required
5. **Automatic cleanup**: Memory is managed automatically

#### Supported Field Types

| Za Field Type | C Equivalent | Notes |
| --- | --- | --- |
| `int` | `int`, `long`, `int32_t` | Signed integer |
| `float` | `float` | Single precision |
| `double` | `double` | Double precision |
| `bool` | `_Bool`, `int` | Converted to 0/1 |
| `string` | `char*` | Allocated as C string |
| `pointer` | `void*` | Raw pointer value |
| `[int]` | `int[N]` | Fixed-size arrays |

**Supported**: Fixed-size arrays in structs, union types, struct-by-value parameters/returns, nested structs/unions, function pointer fields

#### Struct-by-Value Support

Za fully supports C functions that pass or return structs by value (not pointers). This is handled automatically when using the `AUTO` clause or when struct definitions are registered with the FFI system.

**Return by value:**

```za
module "libexample.so" as ex auto "example.h"
use +ex

# C function: Color make_color(uint8_t r, uint8_t g, uint8_t b, uint8_t a)
# Automatically discovered and callable
color = ex::make_color(255, 128, 64, 200)

# Access fields directly
println "R: {color.rgb[0]}, G: {color.rgb[1]}, B: {color.rgb[2]}"
println "Alpha: {color.alpha}"
```

**Pass by value:**

```za
# C function: int get_average_rgb(Color c)
avg = ex::get_average_rgb(color)
println "Average RGB: {avg}"
```

**Fixed-size arrays in structs:**

```za
# C struct: typedef struct { int id; int values[5]; int count; } DataBlock;
block = ex::make_data_block(42, 10, 20, 30, 40, 50)

# Access array elements
println "ID: {block.id}"
println "First value: {block.values[0]}"
println "Third value: {block.values[2]}"
println "Count: {block.count}"

# Pass back to C
sum = ex::sum_data_block(block)
println "Sum: {sum}"  # Prints: Sum: 150
```

**Key features:**

1. **Automatic marshaling**: Za handles struct layout conversion automatically
2. **Array expansion**: Fixed-size arrays like `uint8_t rgb[3]` work correctly
3. **Round-trip fidelity**: Data is preserved when passing structs C → Za → C
4. **Type safety**: Validates struct definitions exist before calling C functions

**Notes:**

- Struct-by-value is distinct from pointer-based struct passing (`pointer` type)
- When using `AUTO` clause, struct definitions are parsed from headers automatically
- For manual `LIB` declarations, ensure struct definitions match C layouts exactly

#### Union Support

Za supports C unions through the AUTO clause. Unions are instantiated using Za's `map()` constructor with a single active field:

**Creating unions in Za:**

```za
# C union: typedef union { int int_value; float float_value; } Number;

# Instantiate with one active field
num1 = map(.int_value 42)
num2 = map(.float_value 3.14)

# Pass to C function
result = process_number(num1)  # C receives union with int_value active
```

**Receiving unions from C:**

```za
# C function returns union by value
color = make_color_union(255, 128, 64)

# Access union fields as map keys
println "R: {color["rgb"][0]}"
println "Alpha: {color["alpha"]}"
```

**Why one field?** In C, a union is a special data structure where all fields share the same memory location. Only one field can hold valid data at a time - setting one field overwrites all others. Za enforces this by requiring map literals with exactly one field when creating unions.

**Union marshaling rules:**

1. **Creating unions**: Use `map()` with exactly ONE field (the active union member)
2. **Multi-field error**: `map(.field1 value1, .field2 value2)` fails - unions require exactly one active field
3. **Empty map error**: `map()` with no fields fails - unions require exactly one field
4. **Invalid field error**: Field name must match a union member defined in C header

**Key features:**

- Unions returned from C are unmarshaled as Za maps
- All union fields are accessible via map keys (C memory is reinterpreted)
- Only the active field (set in C) contains valid data
- Nested structs within unions work correctly
- Nested unions within structs work correctly
- Function pointer fields in unions work correctly
- Field validation ensures type safety

#### Best Practices

1. **Match C layouts**: Ensure Za struct field order and types match the C definition
2. **Free memory**: Always call `c_free_struct()` on manually allocated structs
3. **Use automatic when possible**: For input parameters, `struct<typename>` handles cleanup
4. **Manual for out parameters**: When C fills the struct, use alloc → call → unmarshal → free pattern
5. **Platform differences**: Struct layouts can vary by platform - test on target systems

#### When to Use Each Mode

**Use opaque pointers** (`pointer`) when:

- C library creates and manages the struct internally
- You only pass the pointer between C functions
- Example: PNG structs created by `png_create_read_struct()`

**Use marshaled structs** (`struct<Name>`) when:

- You create the data in Za and pass to C (input parameters)
- Example: geometry calculations, configuration structs

**Use manual marshaling** when:

- C function fills the struct with data (out parameters)
- Example: `stat()`, `readdir()`, system calls that return structured data

### F.10.3 Complex Data Structures

Working with complex C data structures via pointers:

```za
# JSON arrays
module "/usr/lib/libjson-c.so.5" as json
use +json

LIB json::json_object_new_array() -> pointer
LIB json::json_object_array_add(arr:pointer, val:pointer) -> int
LIB json::json_object_array_length(arr:pointer) -> int

arr = json::json_object_new_array()
json::json_object_array_add(arr, json::json_object_new_int(10))
json::json_object_array_add(arr, json::json_object_new_int(20))
json::json_object_array_add(arr, json::json_object_new_int(30))

length = json::json_object_array_length(arr)
println "Array length: {length}"  # 3

json_str = json::json_object_to_json_string(arr)
println json_str  # [10,20,30]

json::json_object_put(arr)
```

### F.10.4 Multi-Library Integration

Combining multiple C libraries in one script:

```za
# Load multiple libraries
module "libm.so.6" as m
module "/usr/lib/libc.so.6" as c
module "/usr/lib/libglib-2.0.so.0" as glib
use +m
use +c
use +glib

# Declare functions from different libraries
LIB m::sqrt(x:double) -> double
LIB c::malloc(size:int) -> pointer
LIB c::free(ptr:pointer) -> void
LIB glib::g_random_double() -> double

# Use functions together
random_val = glib::g_random_double() * 100.0
sqrt_val = m::sqrt(random_val)

buffer = c::malloc(1024)
# ... use buffer ...
c::free(buffer)
```

### F.10.5 Error Handling Strategies

Check return values and null pointers:

```za
# File operations with error checking
fp = c_fopen("/tmp/test.dat", "w")
if c_ptr_is_null(fp)
    println "[ERROR] Failed to open file"
    exit 1
endif

# Write data
bytes_written = c::fwrite(buffer, 1, 100, fp)
if bytes_written != 100
    println "[ERROR] Write failed: expected 100, wrote {bytes_written}"
    c_fclose(fp)
    exit 1
endif

# Close and check
result = c_fclose(fp)
if result != 0
    println "[ERROR] Failed to close file properly"
    exit 1
endif

println "File operations completed successfully"
```

### F.10.6 Memory Management Patterns

**Pattern 1: Allocate-Use-Free**

```za
buffer = c::malloc(1024)
if !c_ptr_is_null(buffer)
    # Use buffer
    c::memset(buffer, 0, 1024)
    # ... operations ...
    c::free(buffer)
endif
```

**Pattern 2: Resource wrapper with cleanup**

```za
def safe_file_operation(filename, data)
    fp = c_fopen(filename, "w")
    if c_ptr_is_null(fp)
        return false
    endif

    # Use file
    c::fwrite(data, 1, len(data), fp)

    # Always cleanup
    c_fclose(fp)
    return true
end
```

**Pattern 3: Library-managed memory**

```za
# Some libraries manage their own memory
obj = json::json_object_new_object()
# ... use object ...
json::json_object_put(obj)  # Library's cleanup function
```

## F.11 Callback Functions

Za supports passing Za functions to C as callbacks (function pointers). This enables integration with C APIs that require callbacks such as `qsort_r()`, `pthread_create()`, signal handlers, and event-driven libraries.

### F.11.1 How Callbacks Work

Use the callback API as follows:

1. Register a Za function with `c_register_callback()`.
2. Receive a callback object with `.trampoline` and `.handle` fields.
3. Pass these to the C function (`trampoline` is the function pointer; `handle` carries context).
4. When C calls back, Za invokes your function.
5. Call `c_unregister_callback()` when done.

### F.11.2 Supported Callback Signatures

Za supports the following callback signatures.

**Core Signatures:**

| Signature | C Type | Use Case |
| --- | --- | --- |
| `ptr,ptr->int` | `int (*)(void*, void*, void*)` | qsort_r comparators |
| `int,int->int` | `int (*)(int, int, void*)` | Integer comparators |
| `ptr->ptr` | `void* (*)(void*)` | pthread_create threads |
| `int,ptr,ptr->void` | `void (*)(int, siginfo_t*, void*)` | sigaction handlers |
| `int->void` | `void (*)(int)` | Simple signal handlers |
| `double->double` | `double (*)(double, void*)` | Math transformations |
| `float->float` | `float (*)(float, void*)` | Single-precision math |
| `double,double->double` | `double (*)(double, double, void*)` | Binary math ops |
| `ptr,ptr,ptr->int` | `int (*)(void*, void*, void*, void*)` | 3-argument comparators |
| `void->void` | `void (*)(void*)` | Simple callbacks |
| `ptr->void` | `void (*)(void*, void*)` | Cleanup/destructors |
| `ptr,ptr->void` | `void (*)(void*, void*, void*)` | Iteration callbacks |
| `ptr,int->void` | `void (*)(void*, int, void*)` | Buffer processors |
| `ptr,int->int` | `int (*)(void*, int, void*)` | Buffer validators |
| `ptr,ptr->bool` | `int (*)(void*, void*, void*)` | Predicate filters |
| `int->int` | `int (*)(int, void*)` | Hash functions |
| `string->void` | `void (*)(char*, void*)` | Logging callbacks |
| `string->int` | `int (*)(char*, void*)` | String validators |
| `int,int->void` | `void (*)(int, int, void*)` | Progress callbacks |

Any signature can be used - Za automatically generates the appropriate closure at runtime. Example custom signatures:

```za
# Triple integer comparator
c_register_callback("my_func", "int,int,int->int")

# Quad pointer callback
c_register_callback("my_func", "ptr,ptr,ptr,ptr->ptr")

# Mixed types
c_register_callback("my_func", "int64,float,double->uint32")
```

**Supported Types:** `int8`, `uint8`, `int16`, `uint16`, `int32`/`int`, `uint32`/`uint`, `int64`, `uint64`, `float`, `double`, `ptr`/`pointer`, `string`, `bool`, `void`

**Note:** Most callbacks require C APIs that support a **context parameter** (also called `user_data`, `thunk`, or `arg`). This is where the `.handle` is passed.

### F.11.3 Example: qsort_r with Custom Comparator

```za
module "libc.so.6" as c
use +c

# qsort_r takes a comparator function and context parameter
LIB c::qsort_r(base:pointer, nmemb:int, size:int, compar:pointer, arg:pointer) -> void

# Define a Za comparator function
def compare_ints(a_ptr, b_ptr)
    # Extract int values from pointers (requires c_ptr_read functions)
    a = c_ptr_read_int(a_ptr, 0)
    b = c_ptr_read_int(b_ptr, 0)

    if a < b
        return -1
    endif
    if a > b
        return 1
    endif
    return 0
end

# Create array and get pointer
arr = [5, 2, 8, 1, 9, 3]
arr_ptr = get_array_pointer(arr)  # Obtain a pointer to the array data

# Register callback
cb = c_register_callback("compare_ints", "ptr,ptr->int")

# Sort using Za comparator
c::qsort_r(arr_ptr, 6, 4, cb.trampoline, cb.handle)

# Cleanup
c_unregister_callback(cb)

# arr is now sorted
```

### F.11.4 Example: Thread Creation

```za
module "libpthread.so.0" as pthread auto "/usr/include/pthread.h"
use +pthread

# Define thread function
def worker_thread(arg)
    thread_id = c_ptr_to_int(arg)
    println "Thread {thread_id}: Starting work"

    for i = 1 to 5
        println "Thread {thread_id}: Work iteration {i}"
        pause(100)
    endfor

    println "Thread {thread_id}: Work completed"
    return c_null()
end

# Register callback
cb = c_register_callback("worker_thread", "ptr->ptr")

# Create thread - allocate memory for pthread_t handle
VAR thread_handle pointer
VAR thread_arg pointer

thread_handle = c_alloc(8)     # pthread_t storage
thread_arg = c_alloc(8)         # Thread argument
c_set_byte(thread_arg, 0, 42)   # Pass ID = 42

result = pthread::pthread_create(thread_handle, c_null(), cb.trampoline, thread_arg)

if result == 0
    # pthread_join needs the pthread_t VALUE, not pointer
    thread_id = c_get_uint64(thread_handle, 0)
    pthread::pthread_join(thread_id, c_null())
    c_unregister_callback(cb)
else
    println "Failed to create thread"
    c_unregister_callback(cb)
endif

# Cleanup
c_free(thread_handle)
c_free(thread_arg)
```

### F.11.5 Custom Callback Signatures

Za automatically generates closures for custom callback signatures at runtime. This enables integration with any C API that uses callbacks.

#### Example: Custom 3-Parameter Callback

```za
module "libcustom.so" as custom
use +custom

# Hypothetical C API that takes a callback with 3 integers
LIB custom::process_data(callback:pointer, context:pointer) -> int

def my_processor(a, b, c)
    println "Processing: " + as_string(a) + ", " + as_string(b) + ", " + as_string(c)
    return a + b + c
end

# Register with custom signature
cb = c_register_callback("main::my_processor", "int,int,int->int")

# Use it - Za automatically generates the closure
result = custom::process_data(cb.trampoline, cb.handle)

c_unregister_callback(cb)
```

#### Example: Mixed Type Callback

```za
# Define callback with mixed types
def mixed_callback(int_val, float_val, ptr_val)
    println "Got int: " + as_string(int_val)
    println "Got float: " + as_string(float_val)
    println "Got pointer: " + sf("%p", ptr_val)
    return 42  # Return int
end

# Any combination of supported types works
cb = c_register_callback("main::mixed_callback", "int32,float,ptr->int64")

# Za creates the appropriate closure automatically
```

#### Type Mapping Reference

| Za Signature Type | C Type | Size |
| --- | --- | --- |
| `int8` | `int8_t` | 1 byte |
| `uint8` / `byte` | `uint8_t` | 1 byte |
| `int16` | `int16_t` | 2 bytes |
| `uint16` | `uint16_t` | 2 bytes |
| `int32` / `int` | `int32_t` / `int` | 4 bytes |
| `uint32` / `uint` | `uint32_t` / `unsigned int` | 4 bytes |
| `int64` | `int64_t` | 8 bytes |
| `uint64` | `uint64_t` | 8 bytes |
| `float` | `float` | 4 bytes |
| `double` | `double` | 8 bytes |
| `ptr` / `pointer` | `void*` | Platform size |
| `string` | `char*` | Platform size |
| `bool` | `int` (0/1) | 4 bytes |
| `void` | `void` | - |

### F.11.6 Callback Lifecycle

**Registration:**

```za
cb = c_register_callback(function_name, signature)
# Returns: map with .trampoline and .handle fields
```

**Usage:**

```za
# Pass to C function that accepts function pointer + context
c::some_function(cb.trampoline, other_args, cb.handle)
```

**Cleanup:**

```za
c_unregister_callback(cb)
# Must be called when C will no longer call the callback
```

### F.11.7 Thread Safety

**Important:** Callbacks are serialized with a mutex to protect Za's interpreter. This means:

- Multiple concurrent callbacks from different threads are safe
- Callbacks execute sequentially, never in parallel
- Performance may be impacted with high-frequency callbacks from many threads

### F.11.8 Limitations

1. **Context parameter required:** Most callbacks need C APIs with a context/user_data parameter. Simple callbacks without context (like old `signal()`) have limited support.

2. **No closure capture:** Callback functions cannot capture variables from enclosing scope. They only access their parameters and global variables.

3. **Manual cleanup required:** You must call `c_unregister_callback()` or memory will leak. Unregister before the callback might be called again.

4. **Function must exist:** The Za function must remain defined while the callback is registered. Don't redefine or delete callback functions while in use.

5. **Error handling:** Callback errors cannot propagate to C. Errors return safe default values (0, nil) to C.

6. **Limitations:** While any signature can be registered, callbacks currently do not support:

   - Struct-by-value or union-by-value parameters or returns (use pointers instead)
     - *Note:* Regular FFI calls DO support struct/union-by-value (see F.9.3, F.9.4)
     - This limitation applies only to callbacks due to libffi closure restrictions
   - Variadic callbacks (callbacks with `...` parameters)
   - These will be rejected with a clear error message

7. **Performance consideration:** Callback generation adds a small runtime marshaling cost (~1-2μs per call). This is negligible for most use cases.

### F.11.9 Best Practices

1. **Always cleanup:** Use try/catch blocks to ensure callbacks are unregistered:

```za
cb = c_register_callback("my_func", "ptr,ptr->int")
try
    # Use callback
catch e
    c_unregister_callback(cb)
    throw e
endtry
c_unregister_callback(cb)
```

2. **Check return values:** Many C APIs return error codes. Check them before assuming success.

3. **Simple callback logic:** Keep callback functions simple. Complex logic increases risk of errors that can't be reported to C.

4. **Document context usage:** When using callbacks with C APIs, document which parameter is the context.

5. **Test thread safety:** If C library uses threads, test that callbacks work correctly with concurrent invocations.

### F.11.10 Choosing File Operation Functions

Za provides **three different ways** to open and close files. Understanding when to use each is important for correct behavior.

#### The Three Variants

| Variant | Type | Returns | Use Case |
| --- | --- | --- | --- |
| `fopen()` / `fclose()` | Za built-in | `pfile` (Za file handle) | Za file operations (read_file, write_file, etc.) |
| `c_fopen()` / `c_fclose()` | Za helper | `CPointer` (FILE*) | Convenient wrapper for C file operations |
| `c::fopen()` / `c::fclose()` | FFI direct | `pointer` / `int` | Direct C library calls via FFI |

#### When to Use Each

**1. Za Built-in: `fopen()` / `fclose()`**

Use for Za's file operations. Returns a `pfile` type.

```za
# Za file operations
fp = fopen("/tmp/data.txt", "w")
fwrite(fp, "Hello, World!")
fclose(fp)
```

**2. Za Helper: `c_fopen()` / `c_fclose()`**

Convenient wrapper for C FILE* operations. Returns `CPointer` type with proper type tag.

```za
# Using C library functions with Za helper
fp = c_fopen("/tmp/output.jpg", "wb")
if !c_ptr_is_null(fp)
    gdImageJpeg(image, fp, 90)  # Pass to C library function
    c_fclose(fp)
endif
```

**3. FFI Direct: `c::fopen()` / `c::fclose()`**

Direct FFI call to libc. Returns raw pointer / int error code.

```za
module "libc.so.6" as c
use +c

LIB c::fopen(filename:string, mode:string) -> pointer
LIB c::fclose(stream:pointer) -> int

fp = c::fopen("/tmp/test.txt", "w")
result = c::fclose(fp)
assert result == 0, "fclose failed"
```

#### Common Pitfall: Wrong Function Called

**Problem - Namespace collision:**

```za
module "libc.so.6" as c
use +c

LIB c::fopen(filename:string, mode:string) -> pointer
LIB c::fclose(stream:pointer) -> int

# WITHOUT namespace qualifier - calls C library version (libc is in USE chain)
fp = fopen("/tmp/file", "w")      # Returns FILE* pointer, not Za pfile
result = fclose(fp)                # Returns int, not void
```

If you need the **Za built-in** version while the C library is still in the USE chain,
use the `std::` namespace bypass:

```za
std::fopen("/tmp/file", "w")         # Returns pfile (Za built-in), ignores USE chain
```

Alternatively, remove the library from the USE chain so the built-in is no longer
shadowed (this only works at the top level, not inside functions):

```za
use -c                               # Remove libc from USE chain
fp = fopen("/tmp/file", "w")         # Returns pfile (Za built-in)
```

**Best practice:** Use explicit namespace qualifiers when you need a specific version:

```za
# WITH namespace qualifier - calls C library version explicitly
fp = c::fopen("/tmp/file", "w")   # ✓ Returns FILE* pointer
result = c::fclose(fp)             # ✓ Returns int error code
assert result == 0, "fclose failed"

# std:: bypass - calls Za built-in explicitly, even with C library in USE chain
fp = std::fopen("/tmp/file", "w")  # ✓ Returns pfile (Za built-in)
```

#### Best Practices

1. **Use explicit namespace qualifiers** when you need a specific variant: `c::fopen()` for C library, `std::fopen()` for Za built-in (bypasses USE chain shadowing)
2. **Prefer Za helpers** (`c_fopen`) over direct FFI for most C library usage
3. **Check return types** - if function returns unexpected type, you're calling wrong version
4. **Consult help** - use `help find fopen` to see all available versions

#### Other Functions with Multiple Variants

| Function | Za Built-in | C Library | Behavior Difference |
| --- | --- | --- | --- |
| `getenv` | Za environment vars | C getenv | Different variable sources |
| `system` | Za system calls | C system() | Different error handling |

See section 24 ("Modules and namespaces") for namespace resolution rules.

## F.12 Limitations and Best Practices

**Limitations:**

1. **Manual memory management:** Unlike Za's garbage collection, C memory must be manually freed with `free()` or library-specific cleanup functions.

2. **Preprocessor macros:** C `#define` constants are not symbols in the .so file, but can be extracted using the `AUTO` clause (see F.3). For simple cases without headers, define them in Za:

```za
# With AUTO clause (recommended):
module "libc.so.6" as c auto
use +c
# EOF, NULL, etc. now available from stdio.h

# Without AUTO (manual definition):
NULL = c_null()
EOF = -1
```

3. **Platform-specific behavior:** Some libraries behave differently across platforms. Test thoroughly.

4. **Struct field access:** Za now supports struct marshaling for passing data between Za and C:

   - Define structs in Za and automatically pass to C using `struct<typename>` syntax
   - Read C struct data into Za using `c_unmarshal_struct()`
   - Direct field access works within Za structs (e.g., `point.x`)
   - Nested structs and fixed-size arrays in structs are fully supported

5. **Size_t special handling:** Functions returning `size_t` require `c_ptr_to_int()` conversion.

**Best Practices:**

1. **Prefer Za standard library:** If Za has built-in functionality, use it instead of FFI.

2. **Check for null pointers:** Always verify pointers before use:

```za
ptr = c::malloc(1000)
if c_ptr_is_null(ptr)
    println "Allocation failed"
    exit 1
endif
```

3. **Free all allocated memory:** Track allocations and ensure cleanup:

```za
buf = c::malloc(1000)
try
    # Use buffer
catch e
    c::free(buf)
    throw e
endtry
c::free(buf)
```

4. **Document C library versions:** Different library versions may have incompatible ABIs.

5. **Test edge cases:** C libraries often have undefined behavior on invalid inputs. Test boundary conditions.

6. **Prefer `mut` for AUTO structs:** When using AUTO-registered struct types, use `var` + `mut` pattern instead of manual marshaling for cleaner code and better performance. See section F.4.5 for details.

7. **Use help plugin for discovery:** Leverage `help plugin find` to get correct signatures from man pages.

8. **Wrap C operations in Za functions:** Create higher-level abstractions:

```za
def json_create_person(name, age)
    obj = json::json_object_new_object()
    json::json_object_object_add(obj, "name",
        json::json_object_new_string(name))
    json::json_object_object_add(obj, "age",
        json::json_object_new_int(age))
    return obj
end
```

9. **When in doubt, use shell commands:** If FFI becomes complex, consider using Za's shell integration instead.

10. **Keep local copies for distribution:** When distributing FFI-capable scripts, include local copies of both `.so` and `.h` files in the same directory as your script:

```za
# Use relative paths for portability
module "./mylib.so" as mylib auto "./mylib.h"
use +mylib
```

   Benefits:

   - Ensures script works regardless of system library paths
   - Locks to specific library version (prevents ABI breakage)
   - Makes script self-contained and portable
   - Avoids dependency on system-installed libraries
   - Users don't need to install development packages for headers

## F.13 Platform Support and Build Requirements

FFI is available in builds that include cgo and libffi support.

- **Unix/Linux:** FFI uses `dlopen()`/libffi. Some minimal or static builds, including Alpine/musl variants, omit FFI; use an FFI-enabled build for those scripts.
- **Windows:** FFI-enabled builds load DLLs and resolve exported symbols. libffi must be available beside the script or on the system search path. Callback/closure support is available; POSIX signal-handler callbacks are Unix-only.
- **Requirements:** FFI requires a build with cgo/libffi enabled, a C compiler at build time, and libffi at runtime. If FFI is unavailable, `MODULE` statements produce an error explaining that the feature is not supported in the build.
- **Fallback:** Use Za's standard library or shell commands with external tools.

---

*This appendix documents Za's experimental FFI feature. The API may change in future versions. Test thoroughly before relying on FFI in production.*

# Appendix G — RTUI Tutorial

This appendix teaches RTUI from the ground up. Each section explains the
concept before showing code, then walks through the options and events used in
the example. For per-option and per-event reference tables, see
[Appendix H — RTUI Reference](#appendix-h-rtui-reference).

Run complete examples from the repository root:

```sh
./za my_rtui_script.za
```

RTUI requires an interactive terminal or PTY.

## G.1 Your first RTUI program

An RTUI application has five phases: open a session, build a widget tree,
render, process events, and restore the terminal. The `try`/`catch` block is
important because it guarantees terminal cleanup even if the script throws.

```za
rt::open()
try
    panel = rt::create("panel")
    rt::set(panel, map(
        .x: 2, .y: 1, .width: 44, .height: 8,
        .layout: "vertical", .padding: 1, .spacing: 1,
        .title: "My first RTUI app"
    ))
    rt::add(0, panel)

    hello = rt::create("label")
    rt::set(hello, map(.text: "Press q or Ctrl-C to quit", .style_role: "accent"))
    rt::add(panel, hello)

    progress = rt::create("progress")
    rt::set(progress, map(.value: 42, .min: 0, .max: 100, .expand: true))
    rt::add(panel, progress)

    rt::render()
    quit = false
    while not quit
        ev = rt::poll(200)
        continue if ev == nil
        if ev["type"] == "key"
            if ev["key"] == "ctrl_c" or (ev["key"] == "char" and ev["ch"] == "q")
                quit = true
            endif
        endif
    endwhile
catch err
    try
        rt::close()
    catch cerr
    endtry
    throw err
endtry
rt::close()
```

What each part does:

- `rt::open()` enters the alternate screen, enables raw keyboard and mouse
  input, hides the cursor, and creates an empty root widget (`0`). Do not mix
  `println`, logging, or blocking TUI/input calls into an active session.
- `rt::create("panel")` returns a handle. `rt::set(handle, options)` stores
  validated options; changing options later updates only changed cells.
- `rt::add(0, panel)` attaches the panel to the root. Root layout is
  absolute/1-based, so `x: 2, y: 1` places the panel at column 2, row 1.
  `width`/`height` are in terminal cells. `padding: 1` insets the panel's
  content; `spacing: 1` puts one blank row between children. `title` draws a
  title in the top border using the `panel_title` theme role.
- A `label` is a single-line or wrapped text widget. `style_role: "accent"`
  asks the theme for the `accent` style instead of the default `base` style.
- `progress` normalizes `value` between `min` and `max`; `expand: true` asks
  the vertical panel to give it the remaining content height.
- `rt::render()` draws the initial frame. In a poll loop you normally do not
  call it after every update; RTUI redraws changed cells automatically.
- `rt::poll(200)` waits up to 200 ms. It returns `nil` on timeout, a `key`
  event map for keyboard input, or another event map such as `mouse`,
  `select`, or `change`. `continue if ev == nil` keeps the loop alive so
  animations and tooltips keep ticking.
- `rt::close()` leaves raw mode/alternate screen and restores the cursor. It
  is idempotent, so calling it from a catch block and again at the end is safe.

## G.2 Widgets, nesting, and layouts

Every widget has a parent except root `0`. Parents own layout: a `panel` or
`container` stacks children vertically by default, but `.layout: "horizontal"`
places them side by side. The root uses absolute positioning by default.
Options such as `x`, `y`, `width`, and `height` are used directly by absolute
layouts and as sizing hints where the parent layout supports them.

```za
rt::open()
try
    header = rt::create("label")
    rt::set(header, map(.x: 2, .y: 1, .text: "Dashboard", .style_role: "accent"))
    rt::add(0, header)

    row = rt::create("container")
    rt::set(row, map(
        .x: 2, .y: 3, .width: 60, .height: 10,
        .layout: "horizontal", .spacing: 1
    ))
    rt::add(0, row)

    left = rt::create("panel")
    rt::set(left, map(.title: "Left", .flex: 1))
    rt::add(row, left)

    right = rt::create("panel")
    rt::set(right, map(.title: "Right", .flex: 2))
    rt::add(row, right)

    rt::render()
catch err
    try
        rt::close()
    catch cerr
    endtry
    throw err
endtry
rt::close()
```

In this example the horizontal container has 60 columns and one column of
spacing. Its remaining width is shared by `flex` weight: Left gets one third
and Right gets two thirds. `flex` is weight, not a fixed cell count. If a child
uses a fixed `width` instead, it keeps that width (clamped by
`min_width`/`max_width`). `width_pct`/`height_pct` express percentages of the
available main-axis space. `align` (`left`/`center`/`right`) controls
cross-axis placement inside a parent, and `valign`
(`top`/`middle`/`bottom`) applies where the layout supports it.

### Choosing a layout

- **Absolute root (`0`)**: place top-level widgets explicitly with `x`, `y`,
  `width`, and `height`. This is convenient for fixed dashboards and demos.
- **`panel` / `container`**: vertical stack by default. Use horizontal layout
  for toolbars, side-by-side panes, or rows. `panel` adds a border and title by
  default; `container` has no border by default.
- **`scroll_view`**: lays children out vertically in a clipped viewport and
  adds a scrollbar when content exceeds the viewport. Child `flex` values act
  as explicit row heights.
- **`grid`**: lays children into `columns` cells (default 2) with `spacing`.
- **`dock`**: places each child according to its `dock` option:
  `top`, `bottom`, `left`, `right`, or `fill`. Docked children consume strips
  of the remaining content area in child order.
- **`tabs`**: shows one child page at a time. Page labels come from `items` or
  child titles; Left/Right/Home/End and header clicks switch pages.
- **`split_pane`**: divides space between its first two children using
  `orientation` and `ratio` (default `0.5`).
- **`splitter`**: divides space among N children using `ratios`; opt into
  interactive divider dragging with `resizable: true` and `linked` overflow
  redistribution.
- **`panel_area`**: tiles direct panel children into implicit rows without
  wrapper containers. `tile_break: true` starts a new row; `tile_row_span`
  makes a child span consecutive rows; `spacing` and `row_spacing` control
  gaps. Non-scrollable areas distribute height using `tile_row_weight` (or
  explicit `tile_row_height` when scrollable). Setting `resizable` and
  `reorderable` enables panel-edge resizing and title-bar moves.

Use `rt::get(handle)` after layout or render to inspect the computed geometry
(`allocated_x`, `allocated_y`, `allocated_width`, `allocated_height`) as well
as normalized options and child handles. Geometry is recomputed after terminal
resize and panel changes.

## G.3 Events, focus, and forms

Keyboard focus moves among visible, enabled, focusable widgets. `Tab` and
`Shift-Tab` traverse focus; mouse clicks focus the hit widget; `rt::focus(id)`
and `rt::focused()` read or change focus programmatically. A focused widget
uses the theme's `focused` style, while unfocused selection uses `selected`.

`rt::poll()` returns maps whose `type` identifies what happened:

- `key`: keyboard input. `key` names non-printable keys (`left`, `enter`,
  `tab`, `esc`/`escape`, `ctrl_c`, `page_up`, function keys, etc.); printable
  input arrives with `key: "char"` and `ch`. Boolean `shift`, `alt`, and `ctrl`
  report modifiers. ESC-prefixed printable ASCII bytes, including digits and
  punctuation (for example `ESC 2` for Alt+2), are delivered as `char` with
  `alt: true`. Test `ev["key"] == "char"` before reading `ev["ch"]` when you
  want literal letters.
- `mouse`: `action` is `press`, `release`, `move`, `wheel_up`, or `wheel_down`;
  `button` is 1 (left), 2 (middle), or 3 (right); `row`/`col` are 1-based.
  Press events carry `click_count` (`2` means double-click).
- `focus`: `widget` and `old_widget`.
- Widget events: `change`, `select`, `activate`, `submit`, `toggle`, `sort`,
  and others. They carry the emitting widget's handle plus relevant fields.

A small form:

```za
rt::open()
try
    form = rt::create("panel")
    rt::set(form, map(
        .x: 2, .y: 1, .width: 48, .height: 12,
        .layout: "vertical", .padding: 1, .spacing: 1,
        .title: "Greeting"
    ))
    rt::add(0, form)

    name = rt::create("input")
    rt::set(name, map(.placeholder: "Your name", .text: ""))
    rt::add(form, name)

    agree = rt::create("checkbox")
    rt::set(agree, map(.text: "Remember me"))
    rt::add(form, agree)

    save = rt::create("button")
    rt::set(save, map(.text: "Save"))
    rt::add(form, save)

    status = rt::create("status_bar")
    rt::set(status, map(.text: "Ready"))
    rt::add(form, status)

    rt::render()
    quit = false
    while not quit
        ev = rt::poll(200)
        continue if ev == nil
        if ev["type"] == "key"
            if ev["key"] == "ctrl_c" or (ev["key"] == "char" and ev["ch"] == "q")
                quit = true
            endif
            continue
        endif
        case ev["type"]
        is "submit"
            rt::set(status, map(.text: "Hello, " + ev["value"].as_string))
        is "change"
            if ev["widget"] == agree
                rt::set(status, map(.text: ev["checked"] ? "Agreed" : "Not agreed"))
            endif
        is "activate"
            if ev["widget"] == save
                rt::set(status, map(.text: "Saved"))
            endif
        endcase
    endwhile
catch err
    try
        rt::close()
    catch cerr
    endtry
    throw err
endtry
rt::close()
```

Why those handlers work:

- `input` is a single-line editor. Printable keys and bracketed paste insert
  text; Left/Right/Home/End move by grapheme cluster; Shift+arrows select;
  Ctrl-A/Ctrl-E move to line start/end; Ctrl-U/Ctrl-K delete to line
  start/end; Alt-Left/Alt-Right and Ctrl-Left/Ctrl-Right move by word
  (Shift extends selection); Alt-A selects all; Ctrl-Z/Ctrl-Y undo/redo;
  Ctrl-C/Ctrl-X/Ctrl-V copy, cut, and paste through the RTUI clipboard;
  Backspace/Delete remove selections or adjacent clusters. Enter emits
  `submit` with `value`/`text`, while every edit emits `change` with
  `value`, `text`, and `cursor`. `max_length` limits length; `masked: true`
  hides display without hiding event values, and disables clipboard copy/cut
  for the masked input.
- `checkbox` toggles on Enter, Space, or click. With `tristate: true`, it
  cycles unchecked → checked → mixed (`indeterminate: true`); `change` events
  include `checked`, `indeterminate`, `state`, and `value`.
- `button` activates on Enter, Space, or left click and emits `activate`.
- `status_bar` fills its area with the `status` style and draws `text` on the
  left and optional `detail` on the right.
- `text_area` adds multiline editing: Enter inserts a newline, Ctrl-S emits
  `submit`, Escape emits `cancel`, and Up/Down preserve display columns across
  lines and wide glyphs. The same readline-style `Ctrl-A/E/U/K`, `Alt-A`, and
  word-movement bindings apply, with line operations scoped to the current
  line. It scrolls internally with `scroll`/`scroll_x`.
- `rt::append(handle, value)` appends text to `input`/`text_area`, rows to a
  table, items to list-like widgets, or lines to a log view.

## G.4 Tables, trees, and data widgets

A `table` takes `headers` and `rows`. Rows may be arrays of cells or maps with
`cells`, optional `children`, `expanded`, `id`, `style_role`, and per-cell
`cell_styles`. Cell text ellipsizes by default (`ellipsis: false` opts out), so
items are stored.

```za
table = rt::create("table")
rt::set(table, map(
    .x: 2, .y: 2, .width: 54, .height: 8,
    .headers: ["NAME", "STATUS"],
    .rows: [
        ["api", "running"],
        ["worker", "idle"]
    ],
    .sortable: true,
    .multi_select: true
))
rt::add(0, table)
```

How to use it:

- Focus the table and use arrows/Home/End/PageUp/PageDown to move. `selected`
  is the current row index in `rt::get()`. Selection emits `select` with
  `index`, `values`, `value` (the copied cell array), and `row`.
  Double-click/Enter emits `activate` with the same payload.
- Setting `sortable: true` makes header clicks emit `sort` with `column`,
  `descending`, and `label`. RTUI does not reorder rows itself; sort your data
  and call `rt::set(table, map(.rows: sorted_rows))`. `sort_column` and
  `sort_desc` control the displayed `▲`/`▼` indicator.
- `multi_select: true` enables Ctrl-click row selection and includes
  `selected_rows` in selection events. Ctrl-C copies selected rows as
  tab-separated text and emits `copy` with `text` and `rows`, also placing it
  in the RTUI clipboard.
- `column_widths` overrides automatic widths; `resizable_columns` (default
  true) lets you drag header separators or the trailing header space. Drags
  emit `column_resize_start`/`column_resize`/`column_resize_end` with
  `column`, `width`, and `widths`; Escape restores the prior widths and sets
  `cancelled: true`. Non-`hscroll` tables grow into unused width first, while
  `hscroll: true` enables horizontal scrolling and independent column resizing.
  Horizontal scrolling clips cells to the table content rectangle; cells in a
  scrollable table are ellipsized only when they exceed their column width,
  not merely because the column extends past the current viewport edge.
- `.tree: true` treats rows with `children` as expandable nodes. Branch
  prefixes use `tree_column` and `tree_role`; Left/Right/Enter/Space or
  clicking a prefix toggles a branch and emits `toggle`. Row maps can provide
  `id` so selection/toggle events identify the node by `id` too.

Related data views:

- `tree` renders nested maps/strings with `text`, `expanded`, and `children`;
  selection events include `text` and `depth`.
- `select_list` and `radio_group` provide simple single-column choices with
  `items` and `selected` (zero-based).
- `file_selector` browses directories using `path`; Enter on a directory updates
  `path` and emits `navigate`, while Enter on a file emits `activate` with its
  full path. Typed characters jump to matching names, and the mouse wheel moves
  the selection through the list. With `draggable: true`,
  file rows carry their full path in drag payloads.
- `fuzzy_selector` is an editable type-to-filter list: `text` is the query,
  Up/Down chooses a filtered item, and Enter emits `activate` with the chosen
  value. `command_palette` is the same widget for maps carrying
  `command`/`label`/`value`, adding `command`/`label` to activation events.
- `log_view` displays `items` as scrolling log lines and follows the tail by
  default (`follow: true`). Up/Down/PageUp/PageDown/Home/End and the wheel
  scroll; reach the bottom again to resume following. Optional `syntax` applies
  either an inline Micro-compatible definition or a named system syntax file
  (such as `"yaml"`, `"json"`, `"sh"`, or `"dockerfile"`) to each line for
  read-only highlighting; a missing system file leaves the view plain text.
- `markdown` renders headings, paragraphs, emphasis/code/links, lists, quotes,
  fenced code, tables, and rules with theme roles. Use
  `rt::from_md(markdown)` to create and populate one.
- `chart` plots `values` or `series` maps. `chart` selects `bar`, `stacked`,
  `sparkline`, `line`, `braille`, `blocks`, `area`, `scatter`, `histogram`,
  `pie`, or `donut`. `series` entries accept `values` (and `points` for
  explicit x/y scatter data), optional `label`, `gradient`, and style fields
  such as `style_role`, `fg`, `bg`, and attributes. Enable `axes`, `legend`,
  `grid`, and `thresholds` as needed; axis captions use `x_label`, `y_label`,
  and `x_labels`.

### Canvas art and ANSI backgrounds

`canvas` is for cell-accurate art. `items` accepts rows as strings, string
arrays, or arrays of cell maps (`glyph`/`char`/`text` plus `style_role`,
`fg`, `bg`, and text attributes). For ANSI or plain text art, pass a string
through `.ansi` or a parsed file through `.items`; `rt::ansi_art(text)` parses
an in-memory string and `rt::ansi_art_file(path)` reads a file. The parser
emulates an ANSI screen buffer with cursor movement, autowrap, same-row
overwrite, erase display/line, cursor save/restore, CR/LF/BS/TAB, and SGR
colors/attributes (16-color, 256-color, truecolor), plus optional `auto`/
`utf8`/`cp437` decoding. If a trailing SAUCE metadata record is present, its
width and height define the opaque screen frame; trailing comments/metadata
are clipped and the parser stops at the SAUCE EOF marker. ANSI art is
fixed-cell art: use `art_fit: "none"` for native rendering; nearest-neighbor
fit modes scale or crop cells and can distort block art/text.

```za
canvas = rt::create("canvas")
rt::set(canvas, map(
    .x: 2, .y: 1, .width: 84, .height: 27,
    .items: rt::ansi_art_file("banner.ans"),
    .art_fit: "none", .art_align: "center", .art_valign: "middle",
    .art_offset_x: 0, .art_offset_y: 0
))
rt::add(0, canvas)

panel = rt::create("panel")
rt::set(panel, map(
    .x: 2, .y: 14, .width: 40, .height: 10, .title: "ANSI background",
    .background_ansi: $in "logo.ans",
    .background_fit: "contain",
    .background_align: "center",
    .background_valign: "middle"
))
rt::add(0, panel)
```

Fitting and positioning work on the terminal cell grid:

- `art_fit` (canvas) is `none` (default; native cell size, clipped),
  `contain`, `stretch`, or `cover`. `background_fit` adds `tile` (the default
  for `background`) and accepts the same four modes.
- `contain` scales up or down while preserving the art's cell aspect ratio;
  `stretch` fills width and height independently; `cover` fills and crops.
  Scaling is terminal-cell nearest-neighbor sampling/repetition—not font or
  image scaling—and repeats/samples characters, so keep ANSI art at
  `art_fit: "none"` for faithful rendering. Wide glyphs may become a
  single-cell marker when downscaled.
- `art_offset_x`/`art_offset_y` pan native canvas art in cells (subtracted
  after alignment, before clipping). Combine them with
  `art_align: "left"`/`art_valign: "top"` when an artwork is larger than the
  viewport; the gallery example does this for panning.
- `art_align`/`art_valign` and `background_align`/`background_valign` choose
  `left`/`center`/`right` and `top`/`middle`/`bottom` placement or cropping.
- Plain `background` is a tiled text pattern by default; use
  `background_art` (canvas rows) or `background_ansi` (string) for ANSI art.
  Backgrounds draw behind widget content and borders using `background_role`
  as the base style, with per-cell art styles layered over it.
- RTUI is cell-art only: there are no image protocols (Kitty/Sixel/iTerm2)
  or smooth raster scaling. For art derived from images, convert it to ANSI
  or Unicode cell text before passing it to RTUI.

## G.5 Inputs, dates, times, and colors

Beyond text inputs, RTUI provides specialized controls:

- **`checkbox_group`**: `items` may be strings or maps with `label`,
  `checked`, `indeterminate`, `disabled`, `description`, `help`, `tooltip`, and
  `accessible_label`. Up/Down moves the cursor; Space/Enter toggles. `change`
  events include `checked_indices`, `checked_items`, `checked_labels`,
  `indeterminate_items`, `mixed`, and `group_state`.
- **`switch`**: a compact toggle with optional `text` label and theme glyphs
  `switch_on`/`switch_off`; emits `change` with `checked`.
- **`radio_group` / `select_list`**: choose one item from `items`; Enter/Space
  or select events report `index`/`value`.
- **`slider`**: numeric `value` between `min` and `max` with `step`; arrows,
  PageUp/PageDown, Home/End, and clicks update it and emit `change`.
- **`spinner`**: animated glyph frames from `items` at `interval_ms`; set
  `interval_ms: 0` and `selected` for a static frame.
- **`calendar`**: `date` is `YYYY-MM-DD`; arrows move day/week, PageUp/PageDown
  change month, Home/End jump to month bounds, and Enter/Space activates.
  `min_date`/`max_date` bound selection. `disabled_dates` accepts date strings
  or `{start, end}`/`{date}` maps; `marked_dates` highlights dates with
  `marked_role`; `month_names` (12 strings) and `weekday_names` (7 strings
  starting Sunday) localize labels; `week_start` is 0 (Sunday) or 1 (Monday,
  default). Set `range_select: true` and use Shift+arrow/Shift+click to extend
  a range from `date`; events include `range_start`, `range_end`, and `range`.
- **`time_picker`**: `time` is `HH:MM` or `HH:MM:SS`; Left/Right select a
  segment (including AM/PM when `hour12: true`), Up/Down/Page keys change it,
  and Home/End jump. `show_seconds` defaults true. `timezone` is a display
  label and `timezone_offset` (minutes, −840..840) adds `offset_minutes` and
  `utc_time` to events and converts the displayed fixed-offset time.
- **`datetime_picker`**: combines calendar and time in one widget. Press `t`
  (or set `time_focused: true`) to switch keyboard focus between date and time;
  events include `datetime` (`YYYY-MM-DDTHH:MM:SS`) plus date/time fields.
- **`color_picker`**: `color` accepts a packed color, named color, or
  `#rgb`/`#rrggbb` string. `items` optionally overrides the palette. In
  `palette` mode arrows navigate swatches and Enter/Space commits; `m` toggles
  to `rgb` mode, where Left/Right choose R/G/B, Up/Down/Page keys/Home/End edit
  the channel, and `+`/`-` step it. `change`/`activate` events carry `color`
  (packed integer), `hex`, `value`, `r`, `g`, `b`, `channel`, and `mode`.

Color strings and ANSI helpers:

```za
picker = rt::create("color_picker")
rt::set(picker, map(.color: "#336699", .picker_mode: "palette"))
rt::add(0, picker)

# Later, in the event loop:
#   rt::set(picker, map(.color: ev["hex"]))
#   ansi = fgrgb(ev["hex"])
#   ansi = bgrgb(ev["r"], ev["g"], ev["b"])
```

Color values in RTUI options and themes may be packed integers from
`rt::color_rgb(r, g, b)` or `rt::color_index(n)`, named colors (`black`, `red`,
`green`, `yellow`, `blue`, `magenta`, `cyan`, `white`, `gray`/`grey`, and
`bright_*` variants), or `#rgb`/`#rrggbb` strings. `transparent`/`none`/
`default` map to no color (`0`). `fgrgb` and `bgrgb` accept either three
numeric components or one such color string and return ANSI truecolor escape
sequences when ANSI output is enabled.

## G.6 Themes and styling

RTUI themes are validated maps layered over built-in defaults. Apply a partial
theme with `rt::theme_set()`; omitted roles inherit the base theme.

```za
rt::theme_set(map(
    .styles: map(
        .base: map(.fg: "#d8e2f0", .bg: "#0e121a"),
        .brand: map(.fg: "#78c8ff", .bold: true)
    ),
    .formats: map(.progress_percent: "{value}/{max} ({percent}%)")
))

label = rt::create("label")
rt::set(label, map(.text: "Themed label", .style_role: "brand"))
```

Key styling rules:

- A style role map contains `fg`/`bg` colors and optional boolean attributes
  `bold`, `dim`, `italic`, `underline`, `blink`, `reverse`, `hidden`,
  `crossed`. A role that omits `fg`/`bg` inherits those colors from `base`.
  Supplying explicit colors clears inherited `reverse` unless you also set
  `reverse` explicitly.
- Widgets select a role with `style_role` (default `base`), `border_role`
  (default `panel_border`), `title_role` (`panel_title`), `fill_role`,
  `empty_role`, `label_role`, and `tree_role`. Direct widget `fg`/`bg` and
  attribute flags override the role.
- `focused` is the current keyboard cursor; `selected` is persistent
  selection when unfocused; `cursor` is the text insertion caret. Keeping them
  distinct makes focus easy to follow. `hover`, `pressed`, and `button_focus`
  style interactive buttons; `dragging` and `drop_target` indicate drag state;
  `marked`, `tooltip`, and `tooltip_border` support calendar marks and
  tooltips. Syntax highlighting applies a role's foreground and attributes over
  the widget's base style; a syntax role inherits the widget background unless
  that role explicitly defines `bg`, allowing intentional token backgrounds
  (or simply omitting `bg` so tokens share the editor/input background).
- `border_styles` defines named glyph sets using keys `tl`, `tr`, `bl`, `br`,
  `tm`, `bm`, `lm`, `rm`, `iv`, and `ih`; every glyph must be one printable
  cell. `borders` maps roles (including `default`, `panel`, `modal`,
  `focused`, `dragging`, `drop_target`, `tooltip`) to those styles. Built-ins
  include `single`, `rounded`, `double`, `heavy`, `dashed`, `ascii`, and `none`.
- `glyphs` overrides UI glyph names such as `selection`, `checkbox_checked`,
  `checkbox_mixed`, `switch_on`, `switch_off`, `scrollbar_thumb`,
  `color_swatch`, `arrow_up`, `tree_branch`, and progress sets `progress_h`/
  `progress_v` with `filled`, `partial`, `empty`, `head`.
- `formats` customize progress text (`progress_percent`, `progress_count`,
  `progress_both`, `progress_none` or a widget `format` template). Valid
  placeholders are `{percent}`, `{value}`, `{max}`, `{remaining}`, `{width}`.
- `color_mode` is `auto`, `truecolor`, `256`, `16`, or `mono`. Colors are
  quantized to the selected terminal capability; `mono` strips color while
  retaining attributes.
- Theme validation rejects unknown sections/keys, invalid colors, malformed
  glyphs/formats, unknown style references, and bad color modes; a failed
  update leaves the active theme unchanged. `rt::theme_get()` returns the
  normalized map. `rt::theme_from_tui()` converts legacy TUI style maps into
  an RTUI theme map.

Accessibility metadata is available through `accessible_role`,
`accessible_label`, `accessible_description`, and `dir`. It is exposed by
`rt::get()` for external tooling; terminal-level RTL shaping is not
implemented.

## G.7 Mouse, tooltips, drag and drop, and panels

Mouse events are enabled automatically. Hovering updates `hoverID` and emits
`hover_enter`/`hover_leave`; pressing selects/focuses the hit widget; double
clicks are reported via `click_count == 2` and activate list/table/calendar
items like Enter. Right-click presses keep the normal `mouse` event with
`context: true` and also queue a `type: "context"` event with widget/item
metadata.

Any widget can set `.tooltip: "text"`. Hovering shows a themed overlay after
`tooltip_delay_ms` (root option, default 500 ms). Widgets without a tooltip
fall back to `accessible_description`; table/list/tree/selector/checkbox/
calendar items can supply `tooltip`, `description`, or `help` metadata.
`tooltip_role` and `tooltip_border_role` override theme roles; defaults are
`tooltip` and `tooltip_border` (rounded border). Tooltip text word-wraps to fit
the terminal width while preserving explicit newlines; the box is kept inside
the screen margins and height-truncated with `…` when needed. Tooltips dismiss
on leave, click, or Escape and do not take focus.

Drag and drop uses declarative options:

```za
source = rt::create("table")
rt::set(source, map(
    .headers: ["FILE"], .rows: [["report.txt"]],
    .draggable: true, .drag_type: "file"
))
rt::add(0, source)

target = rt::create("panel")
rt::set(target, map(
    .x: 30, .y: 1, .width: 24, .height: 6, .title: "Drop here",
    .droppable: true, .drop_types: ["file"],
    .drop_filter: map(.prefix: "report")
))
rt::add(0, target)
```

- `draggable: true` makes a widget/items draggable; `drag_type` names the
  payload type (defaults to the widget kind). `drag_data` supplies a custom
  payload for generic widgets; `drag_threshold` (default 2 cells) prevents
  accidental drags.
- `droppable: true` accepts drops; `drop_types` whitelists types (`"*"` is a
  wildcard). `drop_filter` adds declarative checks: `prefix`, `contains`,
  `keys`, `match` (map subset), `min_items`, and `max_items`.
- Events are `drag_start`, `drag_enter`, `drag_leave`, `drop`, and `drag_end`.
  Payload fields include `source`, `source_index`, `item`, `value`,
  `drag_type`, and target fields `target`, `target_index`, `target_item`,
  `zone`, `x`, `y`. Multi-selected table rows include `items`, `values`,
  `indices`, and `count`.
- `drag_ghost` (default true) draws a label near the pointer; dragging near the
  top/bottom of scroll views, panel areas, tables, log views, or Markdown
  auto-scrolls. Escape cancels and emits `drag_end` with `cancelled: true`
  (outside release emits `dropped: false`). Source and target rectangles use
  `dragging`/`drop_target` styles.

Scrollbars on tables, scroll views, and scrollable `panel_area`s can be
clicked and dragged: the thumb moves proportionally, emitting `scroll` with
`dragging: true` during drag and `scroll_end` on release (Escape restores the
starting offset with `cancelled: true`).

Panel layouts add richer interactions:

- `resizable: true` on horizontal/vertical containers or `panel_area` enables
  panel-edge resizing; `splitter` enables divider resizing. Constraints use
  child `min_width`/`min_height` and `max_*`; `linked: true` redistributes
  remaining space to other siblings. Resize events are
  `resize_start`/`resize`/`resize_end` with `widget`, `index` (where useful),
  `ratios`, `sizes`, and `axis` on `panel_area`.
- `reorderable: true` on containers/`panel_area` lets movable children
  (`movable`, default true) be dragged by title bar or with `move_modifier`
  (`alt` default, `ctrl`, `shift`, or `none`). Drops resolve the deepest
  visible reorderable container under the pointer, allowing reparenting
  between containers and implicit rows; events are
  `move_start`/`move`/`move_end` with source/target container and child handles.
- In `panel_area`, a direct child can be `floating: true` with
  `float_x`/`float_y` (1-based within area content), `float_width`,
  `float_height`, and `float_z`. Floating panels draw above tiled panels,
  raise on click, move by title drag, and resize from left/right/bottom edges
  or corners. Dragging a tiled panel outside the area detaches it; with
  `dock_modifier` (default `ctrl`) dropping onto a tiled panel redocks it.
  `floating: false` returns it to tiled layout.
- `modal` (alias `dialog`) is an opaque panel overlay that restricts focus to
  descendants while visible; it uses the `modal` border role and restores
  previous focus when hidden/removed.
- Escape cancels active panel moves and panel/floating/splitter resizes,
  restoring the pre-drag snapshot and emitting `move_end`/`resize_end` with
  `cancelled: true`.

## G.8 Effects and background updates

Attach an effect to a widget with `effect` to animate a reveal. Effects are
driven by `rt::poll()` and emit `effect_end` when complete.

- `wipe` reveals by clipping in `effect_direction` (`left` default, `right`,
  `up`, `down`); `slide` translates content into place; `fade` blends colors
  through the theme's color mode with quantized fallback; `dissolve` reveals
  cells with a stable hash pattern; `clear` is a reveal mask useful for
  clearing overlays. Hiding a widget with an effect records a clearing overlay
  over its old rectangle.
- `effect_ms` is duration (default 300), `effect_loop` repeats, `effect_easing`
  is `linear`, `ease_in`, `ease_out`, or `ease_in_out`, and `effect_fps`
  (1–120, default 30) controls frame cadence (root or per-widget).
- Root `reduced_motion: true` completes active effects immediately and emits
  `effect_end` with `reduced_motion: true`; use it for accessibility.

Background tasks should not mutate widgets directly. Use `rt::submit(handle,
options[, timeout_ms])`: updates for the same handle coalesce and are applied
before the next poll/render/get. A positive timeout waits for queue space, a
negative timeout waits until space/close/cancel, and `0` is nonblocking.
`rt::post(event_map[, timeout_ms])` queues custom events for `rt::poll()`.
Both queues are bounded at 256 entries; full queues return errors or use the
requested backpressure wait. Updates for destroyed widgets are skipped; apply
failures on live widgets emit `update_error` with `widget` and `error`. Only
one task should call `rt::poll()` per session; concurrent calls error.

## G.9 Suspending for external tools

Do not run an interactive CLI or editor while RTUI owns the terminal. Use
`rt::suspend()` to restore the terminal, run the external command, then
`rt::resume()` to re-enter raw/alternate mode and redraw:

```za
rt::suspend()
try
    # run the external interactive command here
catch err
    rt::resume()
    throw err
endtry
rt::resume()
```

`text_area` is intentionally a simple editor; suspend/resume is the intended
handoff for full-featured external editors. Closing while suspended leaves
the terminal restored. While suspended, render/poll report a suspended-session
error; call resume before continuing the UI loop.

## G.10 Testing and troubleshooting

- RTUI requires a real terminal or PTY. Outside a TTY, `rt::open()` errors.
- Always wrap the session in `try`/`catch` and close in the catch path as well.
  `rt::close()` is idempotent and safe to call twice.
- Never mix `println`, logging, or blocking immediate TUI/input calls into an
  active session; use widgets, files, or `rt::post` instead. On exit, call
  `rt::close()` before printing normal output.
- Text is sanitized: ANSI/OSC escape sequences and C0/C1 controls are stripped,
  invalid UTF-8 is rejected, and combining marks/wide/emoji clusters are kept
  intact. Wide glyphs occupy two cells; widgets clip to parent content.
- If geometry is surprising, inspect `rt::get(handle)` after render for
  `allocated_x/y/width/height`, `children`, and resolved table column widths.
- Prefer a positive `rt::poll(200)` timeout rather than busy-looping with `0`.
  `nil` means timeout, not failure; always handle ignored events cleanly.
- Test interactions under a PTY harness; existing tests under `tests/` and
  `eg/rt` examples show how to drive keyboard/mouse input deterministically.

## G.11 Examples to study

- `./za eg/rt/ansigallery/ansigallery.za [base_url]` — ANSI art gallery
  example using a native-cell `canvas`.
- `./za eg/rt/filebrowser/filebrowser.za [directory]` — directory browser and
  text viewer with `text_area`, status bar, and suspend/resume integration.
- `./za eg/rt/themegallery/themegallery.za` — interactive theme gallery with
  a menubar, modal, charts, collections, and `theme_from_tui`.
- `./za eg/rt/minesweeper/minesweeper.za` — colour/Unicode game with menus,
  keyboard/mouse input, and custom styling.
- `./za eg/rt/mandelbrot/mandelbrot.za [mode] [cols rows] [max_iter]` — animated
  RGB half-block renderer using manual `rt::put` rendering.
- `./za eg/rt/fps/fps.za [mode] [seconds] [cols] [rows]` — widget and manual
  renderer throughput benchmark.
- `./za eg/rt/mon/mon.za` — full dashboard using panel areas, charts, tables,
  themes, and persisted table widths.
- `./za eg/rt/logviewer/logviewer.za [logfile]` — real log browser with file
  selection, drag-and-drop loading, dates, charts, tooltips, and color picker.

For exhaustive option, widget, event, and theme documentation, continue to
[Appendix H — RTUI Reference](#appendix-h-rtui-reference).

# Appendix H — RTUI Reference

This appendix documents every RTUI function, widget, shared option, event, and
theme component. For a guided introduction and complete examples, see
[Appendix G — RTUI Tutorial](#appendix-g-rtui-tutorial).

## H.1 Conventions and value types

- Handles are non-negative integers. Handle `0` is the root widget. Most widget
  functions return an error if a handle is unknown or an option is invalid.
- Geometry (`x`, `y`, `width`, `height`, padding, spacing, float positions) is
  measured in terminal cells. Coordinates are 1-based.
- Options are merged onto existing widget state by `rt::set()`. Validation is
  atomic: if any option in the update is invalid, the widget is unchanged.
- Strings are sanitized before rendering: C0/C1 controls, terminal escapes,
  and invalid UTF-8 are rejected or stripped as documented in H.7.
- Numeric options accept Za integer/number values; integers are truncated only
  where the option is documented as integer. `float` values are used for
  `flex`, `value`/`min`/`max`/`step`, chart data, and percentages.
- Arrays accept Za list syntax `[...]`; maps use `map(.key: value, ...)` syntax
  (or `.key value` without the colon).
- **Colors** accept:
  - Packed RTUI colors from `rt::color_rgb(r, g, b)` or
    `rt::color_index(n)`.
  - Named colors: `black`, `red`, `green`, `yellow`, `blue`, `magenta`,
    `cyan`, `white`, `gray`/`grey`, and `bright_red`, `bright_green`,
    `bright_yellow`, `bright_blue`, `bright_magenta`, `bright_cyan`,
    `bright_white`.
  - Hex strings `#rgb` and `#rrggbb` (case-insensitive).
  - `transparent`, `none`, `default`, or `""` to clear a color (`0`).
- **Style roles** in widget options must exist in the active theme; the
  default theme supplies all roles listed in H.6. `rt::theme_set()` can add
  custom roles.
- The theme `color_mode` quantizes RGB colors when rendering; packed values
  remain available for introspection through `rt::get()`.

## H.2 Functions

| Function | Arguments and return | Behavior |
| --- | --- | --- |
| `rt::open()` | none → bool | Enters raw mode, alternate screen, hides the cursor, enables mouse reporting, and creates the root. Only one session may be open. Fails outside a TTY or when raw/alternate/cursor/mouse setup fails; failed setup restores already-changed state. |
| `rt::close()` | none → bool | Restores mouse mode, cursor, alternate screen, and terminal attributes. Idempotent; safe in catch blocks. Clears queued updates/events and marks the session closed. |
| `rt::size()` | none → `[cols, rows]` | Refreshes and returns current terminal dimensions. Poll also detects resizes and emits a `resize` event. |
| `rt::clear()` | none → bool | Clears the desired cell buffer without changing widget state. Useful for manual rendering; next render repaints. |
| `rt::invalidate()` | none → bool | Forces the next render to redraw the full screen instead of using differential updates. |
| `rt::put(row, col, text)` | int, int, string → int | Places sanitized text at a 1-based cell in manual-renderer mode (when no widgets are used). Returns cells placed. Ignored/clipped at bounds. |
| `rt::render()` | none → bool | Lays out and renders immediately, draining pending `rt::submit()` updates first. In composed mode draws changed cells; in manual mode draws cells from `rt::put`. |
| `rt::color_rgb(r, g, b)` | 0..255 ints → packed color | Packs an RGB color for theme/widget `.fg`/`.bg`/`.color` options. Rejects out-of-range components. |
| `rt::color_index(index)` | 0..255 int → packed color | Packs an indexed terminal palette color. |
| `rt::theme_default()` | none → bool | Restores the built-in default theme and invalidates the renderer. |
| `rt::theme_set(map)` | theme map → bool | Validates and applies a partial or complete theme over defaults. Unknown sections/keys, malformed colors/glyphs/formats, and bad references fail atomically. |
| `rt::theme_get()` | none → map | Returns the active normalized theme map with `styles`, `borders`, `border_styles`, `glyphs`, `formats`, and `color_mode`. |
| `rt::create(type)` | widget type string → handle | Creates a widget in detached state. Accepts canonical names and aliases from H.4. Unknown types error. |
| `rt::set(handle, options)` | handle, map → bool | Validates and merges widget options; handle `0` configures root/session options. Triggers effects, floating clamping, layout invalidation, and option-specific refreshes (file selector, menubar). |
| `rt::get(handle)` | handle → map | Returns normalized options plus computed/read-only fields (H.8), current `focused` state, and allocated geometry after laying out the current tree. |
| `rt::add(parent, child)` | handles → bool | Reparents/attaches a widget under root or another widget. Rejects cycles and non-widget handles. |
| `rt::remove(handle)` | handle → bool | Detaches and destroys a widget and all descendants; cannot remove root. Restores modal/focus state as needed. |
| `rt::append(handle, value)` | handle, any → bool | Appends to `items` for list-like widgets, appends a row to a table, appends text to an input/text area, or appends a line to a log view. |
| `rt::from_md(markdown)` | string → handle | Creates a scrollable `markdown` widget with the given text and returns its handle (not attached). |
| `rt::ansi_art(text[,encoding])` | string, optional encoding → array | Parses plain/ANSI art through a screen-buffer emulator into canvas cell rows. Supports SGR reset/attributes, standard/bright 16-color, 256-color, and truecolor; cursor up/down/forward/back, CNL/CPL, CHA/VPA/CUP/HVP, save/restore cursor; erase display/line, insert/delete characters; CR/LF/BS/TAB and autowrap; and private mode `?7` autowrap toggling. Optional encoding is `auto` (default: valid UTF-8 else CP437), `utf8`, or `cp437`. Trailing SAUCE metadata supplies the fixed screen width/height (opaque padded frame); trailing comments are clipped. Stops at 0x1a SAUCE EOF. |
| `rt::ansi_art_file(path[,encoding])` | path, optional encoding → array | Reads the file and decodes/parses it like `rt::ansi_art` (including SAUCE dimensions and screen emulation); returns an error if unreadable or encoding is unsupported. |
| `rt::poll([timeout_ms])` | optional int → event map or nil | Applies pending updates, advances effects/tooltips, renders dirty state, then waits for the next event. `0` is nonblocking; positive waits up to that many milliseconds; negative waits indefinitely until event/close/cancel. Returns `nil` on timeout/close/cancel. Only one task may poll a session at a time. |
| `rt::focus(handle)` | handle → bool | Assigns keyboard focus when the widget is focusable/enabled/visible. A negative handle clears focus. Emits/queues a `focus` event when focus changes. |
| `rt::focused()` | none → handle | Returns the current focus handle or `-1`. |
| `rt::post(event[, timeout_ms])` | event map, optional int → bool | Enqueues a custom event map (requires non-empty string `type`) on the bounded event queue. The next poll returns it in order. Positive timeout waits for space; negative waits until space/close/cancel. |
| `rt::submit(handle, options[, timeout_ms])` | handle, options map, optional int → bool | Queues an asynchronous widget update. Updates for the same handle coalesce; poll/render/get drain them in order and validate identically to `rt::set()`. Updates for destroyed widgets are skipped; application failures emit `update_error`. Timeout semantics match `post`. Queue capacity is 256. |
| `rt::bind_key(spec, action)` | key spec string, action string → bool | Registers a custom key binding. Matching key input returns an `action` event with `binding` and `action`. Specs include `ctrl_l`, `f5`, `char:q`, etc. Empty specs/actions error. |
| `rt::unbind_key(spec)` | string → bool | Removes a custom key binding. |
| `rt::clipboard_set(text)` | string → bool | Stores text in the RTUI clipboard and emits OSC 52 when the terminal is active. Empty text clears storage without emitting. |
| `rt::clipboard_get()` | none → string | Returns the RTUI clipboard text. |
| `rt::set_title(title)` | string → bool | Sets terminal title/icon name with OSC 0 using a sanitized single-line title. |
| `rt::notify(title, body)` | strings → bool | Emits a terminal notification using OSC 9 (`title: body` when body is non-empty). Control characters are sanitized. |
| `rt::synchronized_output(enabled)` | bool → bool | Wraps future frame writes in DEC synchronized-output markers (`CSI ?2026h`/`l`). |
| `rt::theme_from_tui(style[, base])` | TUI style map, optional theme map → map | Converts legacy TUI style map fields (`bg`, `fg`, `hi_bg`, `hi_fg`, `select_bg`, `select_fg`, `border` glyphs/colors) into a validated RTUI theme map over optional base theme. |
| `rt::suspend()` | none → bool | Restores terminal modes/screens for running an external interactive command; marks session suspended. Render/poll report suspended-session errors until resume. |
| `rt::resume()` | none → bool | Re-enters raw/alternate/cursor/mouse state, refreshes size, invalidates buffers, redraws. |

## H.3 Common options

These options are accepted by multiple widget kinds. Widget-specific options
are documented in H.4; read-only fields returned by `rt::get()` are in H.8.

### Placement, sizing, and layout

| Option | Type / default | Behavior |
| --- | --- | --- |
| `x`, `y` | int / `1` | 1-based position in absolute layouts and as placement hints in containers. Values must be ≥ 1. |
| `width`, `height` | int / `0` | Requested cell width/height; `0` means intrinsic/preferred size or layout allocation. |
| `min_width`, `min_height` | int / `0` | Minimum size enforced during layout/resizing. |
| `max_width`, `max_height` | int / `0` | Maximum size (0 = unlimited). |
| `flex` | number ≥ 0 / `0` | Main-axis weight in horizontal/vertical containers; remaining space is shared by weight. In `scroll_view`, acts as explicit row height. |
| `width_pct`, `height_pct` | number 0..100 / `0` | Percentage sizing relative to available parent main-axis space. |
| `expand` | bool / kind-dependent | Asks the parent to give the widget remaining space. Panels, containers, root, spacer, scroll_view, grid, dock, splitter default true; most leaves false. |
| `layout` | string / kind-dependent | Container child layout: `absolute`, `vertical`, `horizontal`, `grid`, or `dock`. Panels/containers default `vertical`; root `absolute`. |
| `padding` | int or map / `0` | Inner inset. An int applies all sides; map keys `top`, `right`, `bottom`, `left` (non-negative). |
| `spacing` | int / `0` | Gap between adjacent children in vertical/horizontal/grid/panel_area/splitter layouts and extra spacing in panel areas. |
| `row_spacing` | int / `0` | Vertical gap between implicit rows in `panel_area`; defaults to `0`. |
| `align` | string / `"left"` | Cross-axis alignment: `left`, `center`, `right` (aliases `start`/`end`). |
| `valign` | string / `"top"` | Vertical alignment: `top`, `middle`, `bottom` (alias `center`). |
| `orientation` | `horizontal`/`vertical` / `"horizontal"` | Orientation for progress, slider, split_pane, splitter, and scroll-related layout where applicable. |
| `columns` | int ≥ 1 / `2` | Column count for `grid` containers (also valid on other kinds though unused). |
| `dock` | `top`/`bottom`/`left`/`right`/`fill` / none | Dock edge for children of a `dock` container. |
| `ratio` | number 0..1 / `0.5` | Split fraction for `split_pane`. |
| `ratios` | array of positive numbers / empty | Weights for `splitter` children; number of entries should match visible children. |
| `direction` | `ltr`/`rtl`/`btt`/`ttb` / none | Direction for charts (`up`/`down` are aliases for `btt`/`ttb`) and directional widgets. |
| `dock_modifier` | `alt`/`ctrl`/`shift`/`none` / `"ctrl"` | Modifier required to dock a floating panel onto a tiled target. |
| `move_modifier` | `alt`/`ctrl`/`shift`/`none` / `"alt"` | Modifier for moving a panel in a reorderable container. |
| `child_order` | array of child handles / none | Reorders existing children to the listed order; must contain each child exactly once. |
| `tab_index` | int / `0` | Stable-sort priority for Tab focus order; lower values come first. |

### Visibility, state, and accessibility

| Option | Type / default | Behavior |
| --- | --- | --- |
| `hidden` | bool / `false` | Excludes a widget from layout/hit-testing/rendering. Hiding a widget with an effect creates a clearing overlay. |
| `enabled` | bool / `true` | Disabled widgets render with `disabled`, reject input/activation, and cannot receive focus. Disabling cancels active drags/resizes. |
| `focusable` | bool / kind-dependent | Allows keyboard focus and inclusion in Tab order. Interactive leaves default true; panels/labels default false unless set. |
| `scrollable` | bool / `false` | Enables scrolling in `panel_area` (and affects scroll layout); scrollable panel areas use explicit row heights and accept vertical scrolling. |
| `accessible_role`, `accessible_label`, `accessible_description` | strings / `""` | Accessibility metadata returned by `rt::get()`. `accessible_description` is used as tooltip fallback when no explicit tooltip exists. |
| `dir` | `ltr`/`rtl`/`auto` / `""` | Text direction metadata exposed via `rt::get()`; terminal-level shaping is not implemented. |

### Borders, styling, and backgrounds

| Option | Type / default | Behavior |
| --- | --- | --- |
| `border` | bool or style name / `"none"` except panel/modal `"default"` | `true` means `default`; `false` means `none`; otherwise a built-in or custom border style name. `default` resolves via the theme border role for the widget kind. |
| `title` | string / `""` | Title drawn in the top border; uses `title_role`. |
| `text` | string / `""` | Primary text/content for labels, buttons, checkboxes, switches, inputs, text areas, status bars, fuzzy selectors, and menus. Setting text on inputs resets cursor/selection/scroll; on fuzzy selectors resets filter selection; on markdown resets scroll. |
| `style_role` | theme role / `"base"` (some kinds default differently) | Base style role for normal content. Button defaults to `button`, input/text_area to `input`, status to `status`, tree prefix uses `tree_role`. Unknown roles error. |
| `border_role` | theme role / `"panel_border"` | Color/style for border glyphs. Invalid roles error. |
| `title_role` | theme role / `"panel_title"` | Color/style for panel titles. |
| `fill_role` | theme role / `"progress_fill"` | Fill style for progress, slider, and chart base series. |
| `empty_role` | theme role / `"progress_empty"` | Unfilled style for progress/slider and chart empty/background role (`graph_background` baseline). |
| `label_role` | theme role / `"progress_label"` | Role for progress/slider labels. |
| `tree_role` | theme role / `"muted"` | Style for tree/table branch connector prefixes. |
| `fg`, `bg` | color / inherited | Per-widget foreground/background override; accepts packed colors, names, hex strings, or clear values. |
| `bold`, `dim`, `italic`, `underline`, `blink`, `reverse`, `hidden_attr`, `crossed` | bool / inherited off | Text attribute overrides; `hidden_attr` is the hidden-text attribute (not widget visibility). |
| `background` | string / `""` | Plain multiline text pattern rendered on the widget background (e.g. `"· "` or plain ASCII/Unicode art). Replaces any `background_art`/`background_ansi` value. Positioning/scaling uses `background_fit`/`background_align`/`background_valign`; default `tile` repeats the pattern from the top-left. |
| `background_art` | array / empty | Canvas-style art rows rendered as the widget background (use `rt::ansi_art(text)` or `rt::ansi_art_file(path)`, or raw cell maps). Replaces `background`. Not wrapped in escape parsing again; cell maps may set style roles/colors/attributes. |
| `background_ansi` | string / `""` | Convenience option that parses plain/ANSI SGR art immediately into `background_art` and clears `background`. Also clears background text if both were set. |
| `background_fit` | `tile`/`none`/`contain`/`stretch`/`cover` / `"tile"` | How background art/pattern fits the widget rectangle. `tile` repeats rows/pattern; `none` natural size; `contain` scales up/down preserving cell-grid aspect; `stretch` fills width and height independently; `cover` scales to fill and crops overflow. |
| `background_align` | `left`/`center`/`right` / `"left"` | Horizontal placement/crop origin for background art when smaller/larger than the widget. |
| `background_valign` | `top`/`middle`/`bottom` / `"top"` | Vertical placement/crop origin for background art. |
| `background_role` | theme role / `"muted"` | Base theme style for background text/art; per-cell style maps override it. |
| `art_fit` | `none`/`contain`/`stretch`/`cover` / `"none"` | Scaling/fit mode for `canvas` content (`none` keeps natural cell size and clips; others fit the canvas content box). Scaling samples/repeats terminal cells and is not faithful for fixed-cell ANSI art. |
| `art_align` | `left`/`center`/`right` / `"left"` | Horizontal alignment/crop origin for canvas content inside its content rectangle. Use `left` when panning oversized art. |
| `art_valign` | `top`/`middle`/`bottom` / `"top"` | Vertical alignment/crop origin for canvas content. Use `top` when panning oversized art. |
| `art_offset_x`, `art_offset_y` | int ≥ 0 / `0` | Native canvas pan offsets in cells, applied after alignment and before clipping. Use with `art_align`/`art_valign` `left`/`top` for oversized art; clips at content bounds. |
| `format` | `percent`/`count`/`both`/`none` or template / `"percent"` | Progress display format. Templates may use `{percent}`, `{value}`, `{max}`, `{remaining}`, `{width}`. |

### Tooltips

| Option | Type / default | Behavior |
| --- | --- | --- |
| `tooltip` | string / `""` | Text shown in a hovering tooltip after delay; falls back to `accessible_description` if empty. |
| `tooltip_delay_ms` | int ≥ 0 / `500` | Hover delay before showing a tooltip. Set on root for all widgets or per widget. `0` shows immediately. |
| `tooltip_role` | theme role / `"tooltip"` | Body style for tooltip overlay. |
| `tooltip_border_role` | theme role / `"tooltip_border"` | Border glyph style for tooltip overlay. |

### Numeric, selection, and text state

| Option | Type / default | Behavior |
| --- | --- | --- |
| `value`, `min`, `max` | number / `0`, `0`, `100` | Scalar value and range for progress, slider, and charts. `min`/`max` on charts fix axis bounds and disable auto-scaling. |
| `step` | number > 0 / `1` | Increment for slider/step values. |
| `checked` | bool / `false` | Check/toggle state for checkbox, switch, and checkbox-group initial state. |
| `indeterminate` | bool / `false` | Mixed state for checkbox; setting true clears `checked`. |
| `tristate` | bool / `false` | Enables three-state toggling for checkbox. |
| `items` | array / kind-dependent | Choices for list/radio/checkbox_group/menu/dropdown/menubar, items for file/fuzzy selectors, frames for spinner, canvas rows, or palette colors for color_picker. |
| `selected` | int ≥ 0 / `0` | Zero-based active index for lists, menus, dropdowns, tabs, radio groups, spinner frames, color picker palette, table rows, etc. Out-of-range values error where validated; renderers clamp. |
| `placeholder` | string / `""` | Placeholder text for empty input/text_area. |
| `syntax` | YAML string, map, filetype name, or `nil` / none | For `text_area` and `log_view`: inline Micro-compatible definition (YAML string or map) or a filetype name such as `"yaml"`/`"json"`/`"dockerfile"`/`"sh"` loaded from the system-wide syntax directory (`/usr/local/share/za/syntax` or `/usr/share/za/syntax` on Unix; the platform's equivalent system-wide data directory on Windows). Missing or unreadable files silently leave the widget plain text. Inline definitions support ordered regex rules and `start`/`end` regions with nested `rules` and `skip`; groups map to theme roles with optional top-level `roles` overrides. Invalid inline regex/structures fail `rt::set()`. |
| `detail` | string / `""` | Right-aligned detail text for `status_bar`. |
| `max_length` | int ≥ 0 / `0` | Input character limit; 0 means unlimited. |
| `cursor` | int ≥ 0 / end of text | Input/text_area cursor position in runes; setting clamps to text length and clears selection. |
| `masked` (alias `password`) | bool / `false` | Displays input characters as mask glyphs while preserving actual text/events. |
| `read_only` (alias `readonly`) | bool / `false` | For `input`/`text_area`: allows navigation, selection, copy, and wheel scrolling but suppresses edits, paste/cut, undo, and submit events. |
| `activate_on_select` | bool / `false` | For `menu`: a single mouse click on an item emits `activate` immediately instead of waiting for a double-click. Keyboard activation is unchanged. |
| `filterable` | bool / `false` | For `menu`: enables the type-to-filter query row. Non-filterable menus keep existing navigation/activation behavior. |
| `filter_text` | string / `""` | Initial query for a filterable menu; setting it clamps `selected` to the first visible match. |
| `filter_mode` | `prefix`/`contains`/`fuzzy` / `"prefix"` | Match mode for filterable menu queries. |
| `filter_placeholder` | string / `""` | Placeholder shown in the filter row when `filter_text` is empty. |
| `open` | bool / `false` | Whether dropdown/menubar popup is open. |
| `scroll`, `scroll_x` | int ≥ 0 / `0` | Vertical and horizontal scroll offsets for scrollable widgets/inputs/tables/log views/markdown. Exact clamping is widget-specific. |
| `follow` | bool / true for log_view | Whether `log_view` follows the end of its items; scrolling up clears follow, reaching bottom restores it. |

### Data display options

| Option | Type / default | Behavior |
| --- | --- | --- |
| `headers` | array / empty | Column header labels for `table`. |
| `rows` | array / empty | Table rows: arrays or maps (`cells`, `children`, `expanded`, `id`, `style_role`, `cell_styles`). Validated/normalized on set. |
| `column_widths` | array of ints ≥ 0 / auto | Initial/explicit table column widths. `rt::get()` returns `resolved_column_widths`. |
| `ellipsis` | bool / `true` for table | Truncate clipped cell/table text with an ellipsis; labels/other widgets may opt in. |
| `wrap` | bool / `false` | Word-wrap labels and markdown text instead of single-line clipping. |
| `hscroll` | bool / `false` | Enables horizontal scrolling for tables. |
| `resizable_columns` | bool / `true` for table | Enables drag-resizing table columns; setting false restores/prevents resize state. |
| `multi_select` | bool / `false` | Enables Ctrl-click multi-row selection and copy for tables. |
| `sortable` | bool / `false` | Header clicks emit `sort` events. |
| `sort_column` | int ≥ -1 / `-1` | Column index that displays the sort indicator. |
| `sort_desc` | bool / `false` | Displays descending indicator when sortable/active. |
| `tree` | bool / `false` | For tables, enables hierarchical row maps with children; for tree widgets, this option is accepted as a compatibility flag. |
| `tree_column` | int ≥ -1 / `-1` | Table column that receives tree connectors; -1 disables. |
| `tree_role` | theme role / `"muted"` | Color/style for tree connector prefixes. |
| `path` | string / `"."` | Directory for `file_selector`; changing it refreshes entries and resets selection if different. |
| `values` | array of numbers / empty | Chart data for a single implicit series. |
| `series` | array of maps / empty | Chart series maps with `values` or `points`, optional `label`, `gradient`, and style fields (`style_role`, `fg`, `bg`, attributes). |
| `gradient` | bool / `false` | Enables gradient-style rendering for progress meters/chart series/terminal effects where supported. |
| `gradient_roles` | array of theme roles / empty | Theme roles used as color stops for meter/chart gradients. |
| `chart` | string / `"bar"` | Chart mode: `bar`, `stacked`, `sparkline`, `line`, `braille`, `blocks`, `area`, `scatter`, `histogram`, `pie`, or `donut`. |
| `resample` | `peak`/`window`/`latest` / `"peak"` | Chart history resampling; `window`/`latest` map newest samples one-to-one. |
| `graph_background` | bool / `false` | Draws dim braille baseline glyphs in empty chart rows using `empty_role`. |
| `axes`, `legend`, `grid` | bool / `false` | Chart options: value axis/ticks, legend row, and guide lines. (`grid` is also a layout/container concept, but the option key targets chart grid.) |
| `thresholds` | array of numbers/maps / empty | Chart reference lines. Maps accept `value`, optional `label`, `style_role` (default `warning`). Labels are rendered on the plot. |
| `x_labels` | array of strings / empty | X-axis tick labels distributed across the plot width. |
| `x_label`, `y_label` | strings / `""` | Axis captions/titles for charts. |
| `x_min`, `x_max` | numbers / auto | Explicit scatter x bounds; if both are set and `x_max > x_min`, they override auto-bounds. |

### Effects and animation

| Option | Type / default | Behavior |
| --- | --- | --- |
| `effect` | `wipe`/`slide`/`fade`/`dissolve`/`clear`/`none` / off | Starts a reveal animation; `none`/empty disables. Setting an effect restarts it. Hidden widgets use clearing overlays. |
| `effect_ms` | int ≥ 0 / `300` | Animation duration in milliseconds; 0 uses 300 internally. |
| `effect_direction` | `left`/`right`/`up`/`down` / `"left"` | Direction for wipe/slide reveals. |
| `effect_loop` | bool / `false` | Loops reveal progress instead of stopping at 1. |
| `effect_easing` | `linear`/`ease_in`/`ease_out`/`ease_in_out` / `"linear"` | Easing applied to effect progress. |
| `effect_fps` | int 1..120 / `30` | Animation frame cadence (minimum active cadence is used). Root default applies unless overridden per widget. |
| `reduced_motion` | bool / `false` | Root option: finishes active effects immediately and emits `effect_end` with `reduced_motion: true`; prevents new reveal animation. |

### Drag, drop, and interaction

| Option | Type / default | Behavior |
| --- | --- | --- |
| `draggable` | bool / `false` | Allows the widget/its items to start drags after threshold. |
| `droppable` | bool / `false` | Accepts drops on the widget or its items. |
| `drag_type` | string / widget kind | Payload type used for source drags and `drop_types` checks. |
| `drag_data` | any / widget text/title/kind fallback | Custom payload for generic widgets; item maps may override `drag_type`/`drag_data` and set `draggable: false`. |
| `drop_types` | array of strings / any | Whitelist of accepted drag types; `"*"` accepts any. Empty accepts all. |
| `drag_threshold` | int ≥ 1 / `2` | Pointer movement in cells before drag activates. |
| `drag_ghost` | bool / `true` | Shows a small label near the pointer during drag. |
| `drop_filter` | map / none | Declarative acceptance checks: `prefix`/`contains` (stringified payload), `keys` (required map keys), `match` (required key/value pairs), `min_items`/`max_items` (payload count). |

### Resizing, reordering, and floating

| Option | Type / default | Behavior |
| --- | --- | --- |
| `resizable` | bool / `false` (splitter/panel containers opt-in) | Enables panel-edge/divider/corner resizing depending on widget kind. Can be toggled at runtime without geometry jumps. |
| `linked` | bool / `false` | Lets resize overflow redistribute to further siblings in splitter/panel groups. |
| `reorderable` | bool / `false` | Enables panel reordering/reparenting by title-bar drag or modifier drag in containers/panel_area. |
| `movable` | bool / `true` | Allows a child to participate in reorder moves; set false to pin it. |
| `tile_break` | bool / `false` | In `panel_area`, starts a new implicit row before this child (first child always starts one). |
| `tile_row_height` | int / `0` | Explicit row height in scrollable panel areas (0 = auto/preferred). |
| `tile_row_weight` | positive number / `1` effective | Relative row height weight in non-scrollable panel areas. |
| `tile_row_span` | int ≥ 1 / `1` | Number of consecutive rows a panel spans; later rows skip its occupied column. |
| `floating` | bool / `false` | Detaches a direct child of `panel_area` into an overlay positioned by float options. |
| `float_x`, `float_y` | int / `1` | 1-based relative position within the panel area's content for floating panels. |
| `float_width`, `float_height` | int / area half/clamped | Floating panel size; 0/omitted defaults/clamps against content and min sizes. |
| `float_z` | int / next highest on conversion | Stacking order among floating panels; higher draws/hit-tests above lower. |
| `dock_modifier` | modifier string / `"ctrl"` | Modifier held while dropping a floating panel onto a tiled panel to redock it. |

### Widget-specific options not covered above

The remaining options are documented with their widgets in H.4:
`date`, `min_date`, `max_date`, `range_end`, `range_select`, `disabled_dates`,
`marked_dates`, `marked_role`, `month_names`, `weekday_names`, `week_start`,
`time`, `show_seconds`, `hour12`, `timezone`, `timezone_offset`,
`time_focused`, `color`, `picker_mode`, `interval_ms`, and `indeterminate`
(detail in H.4). `tooltip_role`/`tooltip_border_role`, `style_role`,
`border_role`, `title_role`, `fill_role`, `empty_role`, `label_role`,
`tree_role` are theme-role options described in H.3/H.6.

## H.4 Widget reference

### Basic containers and leaves

- **`label`** — Displays `text` with `style_role`; no interaction. `wrap: true`
  wraps long text to the allocated width using word/grapheme wrapping;
  otherwise lines are clipped/ellipsized when `ellipsis: true`. Alignment uses
  `align`/`valign`; padding and background patterns apply.
- **`panel`** — Vertical container with a border and optional `title` by
  default. Border uses `border`/`border_role`; content is inset by border and
  padding. Panels clip children to their content rectangle and can be
  resized/reordered/floated when their parent enables it. A panel title is
  drawn in the top border with `title_role`.
- **`container`** — Plain grouping widget with no default border; defaults to
  vertical layout and `expand: true`. Used for rows (`layout: "horizontal"`),
  columns, or custom composite widgets. Supports `resizable` panel-edge
  resizing and reordering when its layout is horizontal/vertical.
- **`spacer`** — Empty flexible gap; defaults to `expand: true` and has no
  content or interaction. Useful in toolbars/rows to push widgets apart.
- **`progress`** — Displays a bar/meter for `value` between `min` and `max`.
  `orientation: "horizontal"` (default) or `"vertical"` chooses bar direction.
  `format` selects `percent`, `count`, `both`, `none`, or a template using
  `{percent}`, `{value}`, `{max}`, `{remaining}`, `{width}`; `fill_role`,
  `empty_role`, and `label_role` style fill/empty/label. Setting `gradient`
  uses the `meter` glyph (`■` by default) with `gradient_roles` color stops.
- **`canvas`** — Cell-accurate art surface. `items` is an array of rows; each
  row may be a plain string, an array of strings, or an array of cell maps.
  A cell map uses `glyph` (aliases `char`/`text`) for the glyph and optional
  style fields: `style_role`, `fg`, `bg`, and boolean attributes `bold`, `dim`,
  `italic`, `underline`, `blink`, `reverse`, `hidden`, `crossed`. Plain
  strings use the widget's `style_role` (or `disabled` when disabled); map
  cells layer their style over that base. Rows are drawn left-to-right from
  the top-left of the canvas content rectangle and clipped to it; there is no
  direct interaction.
  - **Supplying art:** use `items` for inline cell arrays, or `ansi` with a
    plain/ANSI SGR string. `rt::ansi_art(text)` / `rt::ansi_art_file(path)`
    return normalized cell rows for use with `items` or backgrounds; for
    example `rt::set(canvas, map(.ansi: $in "banner.ans"))` or
    `rt::set(canvas, map(.items: rt::ansi_art_file("banner.ans")))`.
  - **Position/scale/pan:** `art_fit` is `none` (default; native size,
    clipped), `contain` (scale preserving cell-grid aspect), `stretch` (fill
    width/height independently), or `cover` (fill and crop). `art_align`
    (`left`/`center`/`right`) and `art_valign` (`top`/`middle`/`bottom`)
    position the result inside the content box. Scaling is nearest-neighbor
    at the terminal-cell level—it repeats or samples glyphs, so use
    `art_fit: "none"` for faithful ANSI art. `art_offset_x`/`art_offset_y`
    pan native art in cells after alignment; pair them with `left`/`top`
    alignment to scroll through art larger than the viewport. Set the canvas
    layout/size (e.g. a full-width panel) to provide the native 80-column
    viewport.
  - **ANSI support/limits:** the parser emulates an ANSI screen buffer, not
    just row splitting: cursor movement/positioning, autowrap, same-row
    overwrite, erase display/line, save/restore cursor, SGR reset/attributes,
    foreground/background 16-color/256-color/truecolor, optional CP437/UTF-8
    decoding, and SAUCE frame dimensions. Unsupported terminal controls
    (scroll regions, alternate character sets, sixel/graphics, etc.) are
    skipped or ignored; this is not an image protocol and does not render
    fonts or raster images.
- **`background` / `background_art` / `background_ansi`** — Every widget can
  draw a background behind/under its content. `background` takes a plain
  multiline text pattern; `background_art` takes canvas-style rows (for
  example from `rt::ansi_art_file`), and `background_ansi` takes a raw
  plain/ANSI string and parses it immediately. Setting one replaces the
  other. Background styling uses `background_role` (default `muted`) as the
  base, optionally overridden per cell by art map styles. `background_fit`
  defaults to `tile` (repeat rows/pattern across the rectangle, closest to
  the historical `background` behavior) and also accepts `none`, `contain`,
  `stretch`, and `cover`; `background_align` (`left`/`center`/`right`) and
  `background_valign` (`top`/`middle`/`bottom`) control placement/cropping.
  Backgrounds are drawn before borders and child content and are clipped to
  the widget rectangle.

### Interactive controls

- **`button`** — Clickable text button. Renders `[text]` when space permits,
  centers text, and uses `button`, `button_focus`, `hover`, `pressed`, and
  `disabled` roles. Focusable; Enter, Space, or left click emits `activate`
  with `widget` and optional `click_count`. No persistent state.
- **`checkbox`** — Single checkbox with optional `text`. `checked` is boolean;
  `tristate: true` cycles unchecked → checked → mixed using `indeterminate`
  and theme glyphs `checkbox_checked`/`checkbox_unchecked`/`checkbox_mixed`.
  Enter/Space/click emits `change` with `checked`, `indeterminate`, `state`
  (`unchecked`/`checked`/`mixed`), and `value`.
- **`switch`** — Toggle control using `checked` and optional `text`, displayed
  with `switch_on`/`switch_off` glyphs. Enter/Space/click toggles and emits
  `change`.
- **`checkbox_group`** — Multi-check list using `items` (strings or maps with
  `label`, `checked`, `indeterminate`, `disabled`, `description`, `help`,
  `tooltip`, `accessible_label`). `selected` tracks the cursor row; Up/Down
  moves, Space/Enter toggles the focused row (disabled rows reject toggles).
  Descriptions render in muted style when width permits. `change` events carry
  `index`, `checked`, `label`, `description`, `accessible_label`,
  `checked_indices`/`checked_items`/`checked_labels`,
  `indeterminate_items`, `mixed`, `group_state`, and `indeterminate_items`.
- **`radio_group`** (alias `radio`) — Single-choice list using `items` and
  `selected`. Renders `radio_on`/`radio_off` glyphs. Up/Down/Left/Right/Home/
  End/Page keys move selection and emit `select`; Enter/Space/click emits
  `activate` (double-click also activates). Wheel changes selection.
- **`select_list`** (aliases `select`, `list`) — Single-choice text list like
  radio_group without radio glyphs; uses `selection` glyph for current item.
  Same navigation/events as radio_group.
- **`slider`** — Horizontal/vertical value control using `value`, `min`,
  `max`, `step`, and optional `format`, `fill_role`, `empty_role`,
  `label_role`, `orientation`. Arrow keys step ±1, Page keys step ±10% range,
  Home/End jump to min/max, mouse clicks set proportional value; changes emit
  `change` with `value`.
- **`spinner`** — Animated single-cell indicator cycling through `items`
  frames every `interval_ms` (default 100). Set `interval_ms: 0` and
  `selected` to display one frame statically. No events.
- **`input`** (alias `text_input`) — Single-line editor with `text`,
  `placeholder`, `max_length`, `cursor`, `masked`/`password`, `read_only`. Grapheme-aware
  Left/Right/Home/End, Shift+arrow selection, Ctrl-A select all,
  Backspace/Delete, Undo/Redo (Ctrl-Z/Ctrl-Y), copy/cut/paste
  (Ctrl-C/X/V; copy/cut disabled when masked), mouse click/drag selection,
  double-click word selection.
  Enter emits `submit`; edits emit `change` (`value`/`text`/`cursor`);
  cursor moves emit `cursor` (with `selection_start`); paste input uses
  bracketed paste when available. Alt/Ctrl-modified character keys are not
  inserted and pass through as key events for shortcuts. `rt::get()` exposes
  `selection_start` and `selection_text` for selection-aware actions (masked
  inputs return `""` for `selection_text`).
- **`text_area`** (aliases `textarea`, `multiline`) — Multiline editor with
  the same grapheme/selection/undo/clipboard behavior, plus Enter inserts
  newline, Up/Down preserve display column across wrapped/wide text, Home/End
  are line-local, PageUp/PageDown scroll vertically, cursor stays visible via
  internal `scroll`/`scroll_x`. Ctrl-S emits `submit`; Escape emits `cancel`;
  changes/cursor emit `change`/`cursor` with `row` and `col`. With
  `read_only: true`, navigation and selection remain available for copying but
  edits/undo/submit are suppressed. Optional
  `syntax` enables highlighting from either an inline Micro-compatible YAML
  definition (YAML string or parsed map) or a system syntax file referenced by
  filetype name (for example `"yaml"` or `"dockerfile"`, loaded from
  `/usr/local/share/za/syntax/<filetype>.yaml` or
  `/usr/share/za/syntax/<filetype>.yaml` on Unix (or the platform's
  system-wide data directory); no per-user directories are searched).
  `ZA_SYNTAX_DIR` may specify a platform path-list of additional system syntax
  directories searched first. Missing or unreadable system files fall back to
  plain text without error. Inline
  definitions support ordered regex rules and `start`/`end` region rules with
  nested `rules` and `skip`; rule groups such as `statement`, `type`,
  `constant.string`, `constant.number`, `constant.bool`, `comment`, `preproc`,
  `symbol.operator` map to theme roles (`accent`, `success`, `warning`,
  `muted`, `marked`, etc.; override with a top-level `roles` map). Syntax regexes use
  Go/RE2; invalid inline definitions are rejected by `rt::set()`. Flat-rule
  definitions cache and recompute highlight spans per changed line; definitions
  containing multiline regions tokenize the document when content changes.
  Read-only
  `syntax_enabled`, `syntax_filetype`, and `syntax_rule_count` are exposed by
  `rt::get()`.
- **`status_bar`** (alias `status`) — One-line reverse-styled status area
  filled with the `status` role; `text` is left-aligned and `detail` is
  right-aligned. No interaction.

### Tables, trees, menus, and tabs

- **`table`** — See G.4 for guided usage. Options: `headers`, `rows`,
  `column_widths`, `ellipsis` (default true), `hscroll`,
  `resizable_columns` (default true), `multi_select`, `sortable`,
  `sort_column`, `sort_desc`, `tree`, `tree_column`, `tree_role`, `selected`,
  `scroll`/`scroll_x`. Rows are arrays or maps with `cells`, `children`,
  `expanded`, `id`, `style_role`, `cell_styles` (per-cell role names).
  Clicking/keyboard selects rows; Enter/double-click activates; Ctrl-C copies;
  header clicks emit `sort`; column separator drags emit column-resize events;
  tree rows emit `toggle` on branches and include `id` when present. It draws
  a vertical scrollbar when rows exceed height. Vertical viewport position is
  maintained independently of `selected`: keyboard/wheel selection movement
  scrolls minimally to keep the selected row visible, mouse clicks select the
  clicked visible row without recentering the viewport, and dragging the
  scrollbar thumb updates the viewport without changing selection. Setting
  `.selected` to a new row ensures it is visible; setting the same selected
  value does not reset the user's scroll position.
- **`tree`** — Nested node list. `items` entries are strings or maps with
  `text`, optional `expanded` (default true), and recursive `children`.
  `selected` is the visible-row index. Up/Down/Home/End/Page keys navigate;
  Left/Right/Enter/Space or clicking a branch toggles expansion and emits
  `toggle` (`widget`, `index`, `expanded`, `text`/`value`); selection emits
  `select` with `text`, `value`, `index`, `depth`. The mouse wheel moves the
  selected row by three and emits `select`, scrolling the viewport to keep it
  visible. `tree_role` styles branch connectors (`tree_branch`/`tree_last`
  glyphs). Wraps in a scroll viewport.
- **`menu`** — Vertical menu of `items` (strings or maps with `label`,
  `value`/`command`, `enabled`, `checked`, `separator`). Focusable; arrow/
  Home/End/Page navigation changes `selected`, Enter/Space activates and emits
  `activate`; pointer hover moves `selected` to enabled items, and clicking
  selects/activates (single-click activation with `activate_on_select: true`).
  Draws selection glyph and optional checkmarks/shortcuts. Set
  `filterable: true` to add a `> query` line at the top: printable typing edits
  the query, Backspace/Ctrl-U edit or clear it, Escape clears a non-empty query
  before closing, and navigation/activation operate on the filtered items.
  `filter_text` sets the initial query, `filter_mode` is `prefix` (default),
  `contains`, or `fuzzy`, and `filter_placeholder` is shown when empty. Filter
  edits emit `change` with `query`, `text`, `value`, `selected`, and `count`;
  `activate`/`select` values refer to filtered items. `filtered_count` reports
  the visible match count via `rt::get`.
- **`dropdown`** — One-line collapsed selector showing selected item and
  `arrow_down` glyph; `.open: true` expands items. Enter/Space/click opens or
  commits; arrows navigate; mouse movement over an open list updates
  `selected`; `open`, `select`, `activate`, and `close` events are emitted as
  appropriate. `selected` is the committed index.
- **`menubar`** (alias `menu_bar`) — Horizontal menu bar with popup dropdowns.
  `items` are top-level maps (`label`, `items`); leaves accept `label`,
  `command`/`value`, `shortcut`, `enabled`, `checked`, `separator`, nested
  `items`, and mnemonic markers (`&File`, `&&` literal ampersand, explicit
  `mnemonic`). `open`, `menu_path`, `selected` expose state. Left/Right choose
  top-level menus; Down/Enter/Space opens; arrows/Home/End/Page navigate
  (skipping disabled/separators); Enter/Space activates/opens submenus;
  Left/Right close/move between menus/submenus; mnemonic letters and Alt+key
  activate; F10 toggles; Escape closes one level; Tab closes; mouse moves over
  popup items update the highlighted path and open submenus, hovering another
  top-level entry switches the open popup, and clicks activate or dismiss
  outside clicks. Events: `open`, `select`, `close`, `activate` with
  `path`/`indices` and item metadata.
- **`tabs`** — Page container. `items` tab labels (or child titles) and child
  pages; only the `selected` page lays out/focuses/renders. Header displays
  labels separated by `│`; Left/Right/Home/End and header clicks select tabs
  and emit `select` (`index`, `selected`, `value`). Uses `selected`/`focused`
  styles depending on focus.

### Layout and scrolling containers

- **`grid`** — Layout-only container with `columns` (default 2) and `spacing`;
  allocates visible children into a regular grid, distributing remainder
  cells to early rows/columns. Children are laid out in child order. No
  special interaction.
- **`dock`** — Layout-only container using each child's `dock` option:
  `top`, `bottom`, `left`, `right`, or `fill`. Docked strips consume remaining
  content in child order, with `spacing` gaps. No special interaction.
- **`split_pane`** (alias `split`) — Divides content between the first two
  visible children according to `orientation` (`horizontal` = side-by-side,
  `vertical` = stacked) and `ratio` (0..1, default 0.5). Draws a single-cell
  divider between children. Use `splitter` for interactive resizing.
- **`splitter`** — N-child tiling split container using `orientation`,
  `ratios` weights, and single-cell dividers. `resizable` defaults false;
  setting true enables divider dragging (respecting child min/max) and emits
  `resize_start`/`resize`/`resize_end`. `linked: true` redistributes overflow
  across further siblings; dividers highlight on hover/drag; Escape cancels
  and restores geometry. Toggling `resizable` preserves current geometry.
- **`scroll_view`** — Vertical viewport that lays out children as rows and
  clips to content. `scroll`/`scroll_max` track offset; mouse wheel,
  PageUp/PageDown, Home/End scroll (and child interactions work normally
  within the viewport). Draws a scrollbar using `scrollbar_track`/
  `scrollbar_thumb` glyphs; scrollbar thumb dragging is supported. Positive
  child `flex` values act as explicit row heights, allowing row resizing and
  reordering when enabled.
- **`panel_area`** — Container for direct panel children arranged in implicit
  rows. `tile_break` starts a new row; `tile_row_span` spans rows and aligns
  side columns; `tile_row_height` is used in scrollable mode while
  `tile_row_weight`/`flex`/`expand` distribute non-scrollable height. Supports
  `spacing`/`row_spacing`, `scrollable`, `resizable` panel-edge resizing
  (`axis` in resize events), `reorderable` panel moves (with min-width fit
  checks, wrap/new-row drops, cross-container reparenting), and floating
  children (`floating`, `float_*`, `dock_modifier`). Floats are drawn above
  tiled rows, clamp to content, raise on click, move by title drag, resize
  from edges/corners, detach when dragged outside, and redock onto tiled
  targets with the dock modifier. Move/resize events use `move_*`/`resize_*`
  and include rectangle/axis/docking fields; Escape cancels and restores the
  snapshot.
- **`modal`** (alias `dialog`) — Panel-like opaque overlay using `modal`
  border role and title styling. While visible/enabled, focus is restricted to
  its descendants (plus the modal itself if focusable); showing/adding saves
  previous focus and moves focus inside; hiding/removing restores saved focus
  when eligible. It clears its rectangle even with default zero style so
  underlying widgets do not show through.

### File and selection widgets

- **`file_selector`** (alias `file_picker`) — Directory browser using `path`.
  On creation/path change it lists `..`, directories (with trailing `/`), and
  files. Up/Down/Home/End/PageUp/PageDown, mouse wheel, and clicking select
  rows; Enter or single-click on a directory/`..` navigates (emits `navigate`
  with updated `path`), single-click on a file selects it, and double-click or
  Enter on a file emits `activate` with full path; typed characters jump to
  matching entries. A duplicate-click guard prevents a double-click on a
  directory from immediately activating an item in the newly opened directory.
  When `draggable: true`, rows expose full file path as drag payload.
  `scroll` maintains the viewport independently of selection, so mouse clicks
  do not shift the list under the pointer.
- **`fuzzy_selector`** (alias `fuzzy`) — Editable filter list: shows query line
  with `> ` prompt and filtered `items` below. Typing/Backspace/Ctrl-U/Escape
  edit the query and emit `change` with `query`/`count`; Up/Down/Page keys
  choose filtered item; Enter emits `activate` with selected value. `text`
  sets/gets query; `selected` is index within the filtered list; wheel scrolls
  selection.
- **`command_palette`** (alias `palette`) — Same filtering/navigation as
  fuzzy_selector for item maps with `label` and `command`/`value` (or plain
  strings). Activation includes `command` and `label` when available.

### Date, time, color, and art widgets

- **`calendar`** — Month grid date picker. Options: `date` (`YYYY-MM-DD`),
  `min_date`, `max_date`, `week_start` (0 Sunday, 1 Monday default),
  `range_select`, `range_end`, `disabled_dates` (strings or `{date}` /
  `{start,end}` maps), `marked_dates` + `marked_role` (default `marked`),
  `month_names` (12), `weekday_names` (7 starting Sunday). Arrow keys move
  day/week, PageUp/PageDown change month, Home/End jump to month bounds,
  Enter/Space activate, clicking selects; disabled dates cannot be selected.
  With `range_select: true`, Shift+arrow/Shift+click extends from the range
  anchor; plain movement resets it. `change`/`activate` include `date`,
  `year`, `month`, `day`, `range_start`, `range_end`, `range`; timezone is
  included when configured on a datetime context.
- **`time_picker`** — Segmented time editor. Options: `time` (`HH:MM` or
  `HH:MM:SS`), `show_seconds` (default true), `hour12`, `timezone` label,
  `timezone_offset` minutes (−840..840), `time_part` (active segment). Left/
  Right choose segments; Up/Down/PageUp/PageDown/Home/End adjust; Enter/Space
  activate. Changes emit `change` with `time`, `hour`, `minute`, `second`,
  `part`; `hour12` adds `hour12`, `display_hour`, `period` (AM/PM); timezone
  adds `timezone`, `offset_minutes`, `utc_time`. Part len includes period when
  12-hour mode is on.
- **`datetime_picker`** — Calendar + time row composite. Uses calendar and
  time options together. `time_focused` selects whether keyboard input edits
  date or time; `t` toggles between them; clicking date vs time row selects
  the part. Events include all component fields plus `date`, `time`, and
  `datetime` (`YYYY-MM-DDTHH:MM:SS`).
- **`color_picker`** — Palette/RGB color editor. Options: `color` (packed,
  named, or `#rgb`/`#rrggbb`), `items` (custom array of color values),
  `picker_mode` (`palette` default or `rgb`). Palette mode arranges swatches
  in 8/12-column grid sized to widget width; Left/Right/Up/Down move selection
  and Enter/Space commits. RGB mode uses Left/Right to choose R/G/B, Up/Down/
  Page/Home/End to edit the channel, `+`/`-` steps, Enter/Space activates;
  `m` toggles mode in either mode. `change`/`activate` events carry `color`
  (packed int), `hex` (`#rrggbb`), `value` (same hex), `r`, `g`, `b`,
  `channel`, `mode`. Swatches use `color_swatch`/`color_selected` glyphs.
### Chart and markdown

- **`chart`** — All chart options are in H.3. Behavior: `chart: "bar"` draws
  vertical blocks per point (overlaying series); `"stacked"` accumulates
  series per x value; `"sparkline"` draws a one-row block ramp (highest series
  per column); `"line"` draws point markers connected conceptually by index;
  `"braille"` plots high-resolution 2×4 dot history; `"blocks"` and `"area"`
  draw eighth-block columns (area is the same filled-column renderer); `"area"`
  uses blocks; `"scatter"` draws points using `points` x/y or `values` as
  implicit x indices; `"histogram"` bins values across plot width; `"pie"` and
  `"donut"` render circular slices from series sums (or values of a single
  series) with donut cutting a hole. `legend` draws series labels in a top
  row, `axes` draws y ticks/axis and optional x labels/captions (reserving
  rows as needed), `grid` draws guide rows, `thresholds` draw reference lines
  and labels, `direction: "down"`/`"ttb"` and `"up"`/`"btt"` flip vertical
  orientation. `min`/`max` fix y bounds; otherwise auto-scale includes data and
  thresholds. `resample` controls braille/blocks history mapping. `gradient`
  brightens rows toward series foreground; `graph_background` fills empty
  braille rows with `empty_role`.
- **`markdown`** — Renders `text` using Markdown parsing shared with legacy
  `md2ansi`: headings, paragraphs, emphasis, inline code/links/images, lists,
  blockquotes, fenced code blocks, pipe tables, and horizontal rules. Word
  wrapping respects width; `scroll` controls vertical scrolling via keys
  (Up/Down/Page/Home/End) and wheel; focusable; `rt::from_md` creates one.

## H.5 Event reference

All events are maps with a `type` key. Widget events include the emitting
widget handle in `widget`. Input events may carry modifiers `shift`, `alt`,
`ctrl`; optional fields are omitted or nil.

| Event | Emitted by / meaning | Important fields |
| --- | --- | --- |
| `key` | Keyboard input from `rt::poll` | `key` name, `code`, `ch` for printable/char, modifiers |
| `mouse` | Mouse action from `rt::poll` | `action` (`press`/`release`/`move`/`wheel_up`/`wheel_down`), `button`, one-based `row`/`col`, modifiers; `click_count` on press; `context: true` and `widget`/item metadata on right press |
| `paste` | Bracketed paste input | `text` |
| `focus` | Focus changed | `widget`, `old_widget` |
| `action` | Registered key binding | `binding`, `action` |
| `change` | Widget state edits | `widget`; widget-specific fields (see H.4): input `value`/`text`/`cursor`; checkbox `checked`/`indeterminate`/`state`; group indices/states; calendar date/range; time fields; color `color`/`hex`/`r`/`g`/`b`/`mode`; slider `value`; fuzzy query/count |
| `select` | List/tree/tab/menu selection | `widget`, `index`, `selected`, `value`; tree adds `text`, `depth`; table adds `values`, `row`, optional `id`, `selected_rows`; menu adds path/indices |
| `activate` | Button/list/table/tree/calendar/menu activation | `widget` + selected item/date/value fields; `click_count` when mouse-originated |
| `submit` | Input Enter / text_area Ctrl-S | `widget`, `value`/`text`, cursor where applicable |
| `cancel` | Text_area Escape | `widget`, `value`/`text` |
| `cursor` | Input/text_area cursor movement | `widget`, `cursor`, optional `selection_start`; text_area `row`/`col` |
| `toggle` | Tree/table tree branch expand/collapse | `widget`, `index`/`selected`, `expanded`, `text`/`value`, optional `id` |
| `sort` | Sortable table header click | `widget`, `column`, `descending`, `label` |
| `open` / `close` | Dropdown/menubar popup state | `widget`, `open`; menubar adds `path`/`indices`, close adds `reason` |
| `scroll` | Scrolling/scrollbar/wheel/keys | `widget`, `scroll` (offset), optional `follow` for log view, `dragging: true` for scrollbar drag; horizontal table scroll may include `scroll_x` |
| `scroll_end` | Scrollbar thumb release/cancel | `widget`, `scroll`, `cancelled: true` on Escape |
| `copy` | Table Ctrl-C copy | `widget`, `text`, `rows` |
| `navigate` | File selector directory change | `widget`, `path` (and current selector state) |
| `context` | Right-click secondary event | `widget`, `button`, one-based `x`/`y`/`row`/`col`, item/value/date metadata when hit |
| `hover_enter` / `hover_leave` | Hovered widget changed | `widget`, `x`, `y` (one-based) |
| `drag_start` | Drag threshold crossed | Source payload fields (`source`/`source_widget`, `source_index`/`index`, `item`, `value`, `drag_type`, plus `values`/`text`/`path` for item sources; multi-item `items`/`values`/`indices`/`count`), `widget`, `x`, `y` |
| `drag_enter` / `drag_leave` | Drag target changed | Payload fields plus `target`/`target_widget`/`widget`, `target_index`, `target_item`, `zone`, `x`, `y` |
| `drop` | Successful release over accepted target | Same as `drag_enter` plus source payload and modifier booleans `ctrl`/`shift`/`alt` |
| `drag_end` | Drag cancelled/outsides/no target | Payload fields, `source`, `dropped` (`false`), `cancelled` (`true` for Escape) |
| `resize` | Terminal dimensions changed | `width`, `height` (plus resize drag events separately below) |
| `resize_start` / `resize` / `resize_end` | Splitter/panel-edge/floating/container resize drag | `widget` (area/panel/composite), `index` (boundary/row), `axis` (`horizontal`/`vertical` for panel_area), `ratios`/`sizes`; floating adds `floating`, `edge`, `x`, `y`, `width`, `height`; end may add `cancelled` |
| `column_resize_start` / `column_resize` / `column_resize_end` | Table column separator drag | `widget`, `column`, `width`, `widths`; end adds `cancelled` on Escape |
| `move_start` / `move` / `move_end` | Panel move/reorder/floating/docking | `widget` (target container/area), `from_widget`, `child`, `from`/`index`/`to`, `floating`, optional `docking`/`undock`/`drop_edge`; floating adds `x`/`y`/`width`/`height`/`z`; end adds `moved`/`docked` and `cancelled` on Escape |
| `effect_end` | Reveal/clear effect completed | `widget`, `effect`, optional `clear: true`, `reduced_motion: true` when completed by reduced-motion mode |
| `update_error` | Queued `rt::submit` failed for live widget | `widget`, `error` |

## H.6 Theme reference

Theme maps passed to `rt::theme_set()` or returned by `rt::theme_get()` accept
these optional top-level sections:

- `styles` (alias `colors`) — map of role name to style map.
- `border_styles` — map of border style name to either a glyph map (`tl`,
  `tr`, `bl`, `br`, `tm`, `bm`, `lm`, `rm`, `iv`, `ih`) or an alias of an
  existing border style.
- `borders` — map of border role name to an existing border style name.
- `glyphs` — map of glyph names to strings, plus `progress_h`/`progress_v`
  maps.
- `formats` — map of format names to validated template strings.
- `color_mode` — `auto`, `truecolor`, `256`, `16`, or `mono`.

### Default style roles

Colors below are indexed defaults (`idx n`); roles may be overridden with any
valid color/attribute map. Unspecified `fg`/`bg` inherit from `base`; explicit
colors clear inherited `reverse` unless `reverse` is also specified.

| Role | Default | Semantic use |
| --- | --- | --- |
| `base` | no colors/attributes | Default text/widget style; set `fg`/`bg` here to theme globally. |
| `muted` | fg idx 8 | Secondary text, metadata, axis/grid lines, tree prefixes, descriptions, background patterns. |
| `accent` | fg idx 6, bold | Headings/calendar titles, today highlight, emphasis, selected header accents. |
| `success` | fg idx 2 | Positive status, chart series, log INFO. |
| `warning` | fg idx 3 | Warnings, default threshold style, chart/WARN series, marked dates (via `marked`). |
| `error` | fg idx 1 | Errors, destructive actions, ERROR chart series. |
| `marked` | fg idx 5, bold | Calendar marked dates (`marked_role`). |
| `tooltip` | fg idx 15, bg idx 4 | Tooltip body fill/text. |
| `tooltip_border` | fg idx 6, bg idx 4 | Tooltip border glyphs. |
| `panel` | no colors/attributes | Panel fill/base (zero style does not paint unless changed/modal). |
| `panel_border` | fg idx 8 | Border glyph color, scrollbar track/thumb default, splitter dividers. |
| `panel_title` | fg idx 6, bold | Panel titles and table header text. |
| `focused` | fg idx 0, bg idx 6, bold | Current keyboard cursor row/item and focused splitter/panel handles. |
| `selected` | fg idx 15, bg idx 4 | Persistent selection when unfocused, selected tabs, range calendar dates. |
| `input` | no colors/attributes | Input/text_area base style. |
| `cursor` | fg idx 0, bg idx 3, bold | Text insertion caret in inputs/text_area. |
| `button` | no colors/attributes | Default button base style. |
| `hover` | underline | Hovered button role. |
| `pressed` | reverse+bold | Pressed button role. |
| `dragging` | fg idx 0, bg idx 5, bold | Picked-up panel/drag source/ghost style. |
| `drop_target` | fg idx 0, bg idx 2, bold | Drop target overlay/filled position. |
| `button_focus` | fg idx 0, bg idx 6, bold | Focused button style. |
| `status` | reverse | Status bar fill/text style. |
| `disabled` | fg idx 8, dim | Disabled widgets/items and out-of-range dates. |
| `progress_fill` | fg idx 2 | Progress/slider fill and default chart series. |
| `progress_empty` | fg idx 8 | Progress/slider empty area and chart empty/baseline role. |
| `progress_label` | no colors/attributes | Progress/slider label style. |

### Default border styles and roles

Built-in border styles: `single` (`┌─┐│└┘┼`), `rounded` (`╭─╮│╰╯┼`),
`double` (`╔═╗║╚╝╬`), `heavy` (`┏━┓┃┗┛╋`), `dashed` (`┌┄┐┆└┘┼`), `ascii`
(`+-+|` style with `+` joins), and `none` (spaces). Custom `border_styles`
entries can use maps with keys `tl`, `tr`, `bl`, `br`, `tm`, `bm`, `lm`, `rm`,
`iv`, `ih`; each glyph must be one printable cell. Border role defaults:

| Role | Default style | Used by |
| --- | --- | --- |
| `default` | single | Fallback when a widget requests `border: "default"`. |
| `panel` | rounded | Panels/modal default role selection. |
| `modal` | double | Modal overlays. |
| `focused` | heavy | Move/resize/focus feedback on panels/splitters. |
| `dragging` | heavy | Active panel drag border. |
| `drop_target` | double | Drop target feedback border. |
| `tooltip` | rounded | Tooltip overlay border. |

### Default glyphs and progress glyphs

| Glyph | Default | Use |
| --- | --- | --- |
| `selection` | `›` | Current row/menu/list marker |
| `cursor` | `│` | Text cursor glyph where applicable |
| `checkbox_checked` | `[x]` | Checked checkbox |
| `checkbox_unchecked` | `[ ]` | Unchecked checkbox |
| `checkbox_mixed` | `[-]` | Mixed/tristate checkbox |
| `switch_on` | `●` | Checked switch |
| `switch_off` | `○` | Unchecked switch |
| `color_swatch` | `██` | Color picker swatch (must be 2 cells wide) |
| `color_selected` | `›` | Selected color swatch marker |
| `radio_on` | `(o)` | Selected radio item |
| `radio_off` | `( )` | Unselected radio item |
| `arrow_up` / `arrow_down` / `arrow_left` / `arrow_right` | `↑`/`↓`/`←`/`→` | Direction indicators/dropdown arrow |
| `divider_h` / `divider_v` | `─`/`│` | Splitter/tab/divider glyphs |
| `tree_branch` / `tree_last` | `├─`/`└─` | Tree connectors |
| `scrollbar_track` / `scrollbar_thumb` | `░`/`█` | Scrollbar rendering |
| `meter` | `■` | Gradient progress meter cell |

`progress_h` defaults: `filled: "█"`, `partial: "▌"`, `empty: "░"`; `head` is
optional (empty by default). `progress_v` defaults: `filled: "█"`,
`partial: "▁"`, `empty: "░"`; `head` optional. Progress glyph objects accept
`filled`, `partial`, `empty`, and `head` keys; `partial`/`head` allow empty
strings, while filled/empty must be one cell.

### Formats and color modes

- Default format templates: `progress_percent: "{percent}%"`,
  `progress_count: "{value}/{max}"`,
  `progress_both: "{percent}% ({value}/{max})"`, `progress_none: ""`.
- Valid placeholders: `{percent}`, `{value}`, `{max}`, `{remaining}`,
  `{width}`.
- `color_mode`:
  - `auto` / `truecolor`: keep full RGB colors.
  - `256`: map RGB to nearest xterm-256 palette color; indexed colors pass
    through.
  - `16`: map RGB to nearest 16-color palette index.
  - `mono`: drop colors, retaining text attributes (bold/dim/etc.).
- `rt::theme_from_tui()` converts legacy TUI `bg`/`fg`/`hi_*`/`select_*` codes
  and border glyph maps; explicit colors clear inherited `reverse` so
  highlight bars behave as expected. It returns a theme map suitable for
  `rt::theme_set()`.

## H.7 Input, rendering, and platform behavior

- **Session ownership:** while open, RTUI owns raw input, alternate screen,
  cursor visibility, mouse reporting, and OSC clipboard/notification output.
  Calling `println`/`pf`/logging or blocking input/TUI functions can corrupt
  the screen; write to files or use widgets/events instead.
- **Polling:** `rt::poll()` first drains pending `rt::submit()` updates, ticks
  effects and tooltip timers, renders dirty state, then returns queued events
  or input. Only one task may poll at once (concurrent calls return an error).
  Timeout `0` never blocks, positive waits up to N ms, negative blocks until
  event/close/cancel.
- **Input parsing:** supports UTF-8 input, bracketed paste (`ESC[200~`), SGR
  mouse reports, legacy X10 mouse reports, arrow/navigation/function keys,
  Shift+Tab, Ctrl-letter keys, Alt encodings (ESC+key, xterm modifyOtherKeys,
  kitty keyboard), and F10. Escape detection uses a short partial-input grace
  window so standalone ESC works alongside sequences.
- **Text sanitization:** NUL/control characters and terminal escape/OSC
  sequences in widget text are stripped/rejected; text is clipped to parent
  content. Grapheme clusters (combining marks, variation selectors, emoji
  modifiers, keycaps, ZWJ sequences, regional-indicator flags) stay attached.
  East Asian wide and emoji-presentation glyphs occupy two cells. Unsupported
  control characters do not become terminal commands.
- **Geometry:** widgets are clipped to parent content rectangles; border and
  padding reduce content area; global root fills terminal; resizing terminal
  refreshes sizes and emits `resize`.
- **Platforms:** Unix-like terminals and Windows consoles with virtual-terminal
  support. Outside a TTY or when raw/VT setup fails, `rt::open()` errors.
  `rt::suspend()`/`rt::resume()` restore/restart terminal modes for external
  interactive commands. Mouse reporting enables click, drag, and any-motion
  tracking (`?1000`/`?1002`/`?1003` plus SGR `?1006`) so hover states and
  tooltips work without pressing a button; teardown disables all tracking.
- **Out of scope:** terminal images (Kitty/Sixel/iTerm2), CSS/HTML styling,
  terminal-level RTL shaping, and true alpha/compositing layers are not part
  of RTUI. Accessibility metadata (`accessible_*`, `dir`) is exposed for
  external tooling, not enforced by the terminal.

## H.8 `rt::get()` additional fields

`rt::get(handle)` returns all normalized options (see H.3/H.4), plus:

| Field | Meaning |
| --- | --- |
| `type` | Canonical widget kind string |
| `parent`, `children` | Parent handle (-1 for root) and ordered child handle array |
| `focused` | Boolean whether this widget currently has focus |
| `allocated_x`, `allocated_y` | 1-based computed top-left position |
| `allocated_width`, `allocated_height` | Computed cell dimensions |
| `selection_start`, `selection_text` | For `input`/`text_area`: selection anchor rune index (`-1` when none) and currently selected substring. Masked inputs always return `""` for `selection_text` while `selection_start` remains available. |
| `datetime`, `hex`, `time_part`, `color_channel`, `checked_indices`, `resolved_column_widths`, `selected_rows`, `effect_active`, `state`, `group_state`, `mixed`, etc. | Read-only computed/derived state for the relevant widget types |
| `thresholds`, `drop_filter`, `series`, `items`, `rows`, `ratios` | Normalized copies of options (arrays/maps) safe to inspect |

Writes to read-only fields via `rt::set()` are ignored or rejected as unknown
options; use the documented option names from H.3/H.4 to modify state.
