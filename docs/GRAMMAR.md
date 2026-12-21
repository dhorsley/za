# Za Syntax Reference (de facto EBNF)

Version: za 1.3.0
Source: `docs/handbook/handbook.md`, `za_tests/**`, interpreter sources (`lexer/`, `phraser.go`, `actor.go`), and empirical `za -e` probes.

This is a **syntax-level** reference. It describes the surface grammar the interpreter
accepts — it does not describe type rules, scoping semantics, or runtime behaviour.
It is written as readable EBNF prose so it can be reused (e.g. to drive a syntax checker,
editor highlighting, or documentation) independent of any particular tooling.

## Notation

```
A ::= B C      sequence
A ::= B | C    choice
[ B ]          optional
B*             zero or more
B+             one or more
"kw"           literal keyword / terminal
<x>            terminal class described in words
-- comment
```

Terminals are case-insensitive keywords unless quoted as identifiers. Whitespace is
insignificant between tokens. Newlines are significant only where a statement boundary
matters; Za otherwise treats end-of-line as a statement terminator.

Note: Za blocks are **keyword-delimited**, never brace-delimited (`if ... endif`,
`def ... end`, `for ... endfor`, ...). Literal curly braces appear in Za only inside
string interpolation (`{name}`, `{=expr}`, `{name:fmt}`) and shell substitution
(`${...}`).

## 1. Lexical structure

```
comment        ::= "#" <any text to end of line>
identifier     ::= <letter|"_"> (<letter|digit|"_">)*
keyword        ::= "var" | "if" | "endif" | ...   -- see statement keyword list (§3.3)
```

### 1.1 String literals

```
string_literal ::= `"` <char | escape | interpolation>* `"`
                 | "`" <char | escape | interpolation>* "`"
escape         ::= "\" <any char>          -- C-like sprintf escapes
interpolation  ::= "{" identifier "}"
                 | "{" identifier ":" <format> "}"
                 | "{=" expression "}"
                 | "{=" expression ":" <format> "}"
```

Double-quoted and backtick strings may span multiple source lines. Backtick strings avoid
escaping inner double quotes. Interpolation may be disabled via policy controls.

Unterminated strings (missing closing quote) are a syntax error.

### 1.2 Numeric literals

```
int_literal     ::= [ "0x" | "0o" | "0b" ] <digits>
float_literal   ::= <digits> "." <digits>
                  | <digits> "f"           -- float64 suffix
                  | <digits> "h"           -- float32 suffix
bigi_literal    ::= <digits> "n"
bigf_literal    ::= <digits> "." <digits> "n"
```

Literal type is determined by suffix/decimal point: plain digits → int; `.` or `f` →
float; `h` → float32; `n` → bigi; `n` with `.` → bigf.

### 1.3 Built-in constants

```
builtin_const   ::= "true" | "false" | "nil" | "NaN"
```

## 2. Expressions

```
expression       ::= ternary_expr
ternary_expr     ::= or_expr [ "?" or_expr ":" or_expr ]   -- `?` / `:` ternary
or_expr          ::= and_expr ( ( "or" | "||" | "|" ) and_expr )*   -- `|` also set-union on maps
and_expr         ::= not_expr ( ( "and" | "&&" | "&" ) not_expr )*  -- `&` also set-intersection on maps
not_expr         ::= [ "not" | "!" ] comparison
comparison       ::= additive ( ( "==" | "!=" | "<" | "<=" | ">" | ">=" | "~" | "~i" ) additive )*
additive         ::= multiplicative ( ( "+" | "-" | "|" ) multiplicative )*
multiplicative   ::= unary ( ( "*" | "/" | "%" ) unary )*
unary            ::= unary_op unary | postfix
unary_op         ::= "$pa" | "$pp" | "$pb" | "$pn" | "$pe"    -- path ops
                   | "$uc" | "$lc" | "$st" | "$lt" | "$rt"    -- string ops
                   | "$in" | "$out"                            -- file read / write
                   | "-" | "+" | "&" | "@"                     -- negate / ref / global
                   | "?" "|" ...
postfix          ::= primary postfix_op*
postfix_op       ::= "." identifier            -- field / UFCS
                   | "::" identifier           -- namespace qualifier
                   | "[" index_expr "]"        -- index / slice / clamp (§2.3)
                   | "(" args ")"              -- call
                   | "++" | "--"
                   | "." ...
primary          ::= literal | identifier | builtin_const | array_literal | map_literal
                   | "(" expression ")" | string_literal | shell_subst | expr_string
```

Note: mapping/filtering operators `->` and `?>` bind loosely (near assignment) so that
pipelines read naturally.

### 2.1 Literals

```
array_literal    ::= "[" [ expression ( "," expression )* ] "]"
map_literal      ::= "map(" [ map_pair ( "," map_pair )* ] ")"
map_pair         ::= "." identifier expression
struct_literal   ::= type_name "(" [ expression ( "," expression )* ] ")"
                   | type_name "(" [ map_pair ( "," map_pair )* ] ")"
anon_struct      ::= "anon(" [ map_pair ( "," map_pair )* ] ")"
```

### 2.2 Shell substitution

```
shell_subst      ::= "${" <shell command text> "}"
                   | "`" <expression string> "`"        -- backtick expr string
cmd_assign       ::= identifier "=|" <shell command to EOL>
cmd_pipe         ::= "|" <shell command to EOL>
```

`=|` captures command output into the identifier; a leading `|` pipes (discards) output.

### 2.3 Indexing, slicing, and clamping

```
index_expr       ::= expression
                   | expression ":" expression          -- slice: both bounds
                   | ":" expression                     -- slice/clamp: upper bound
                   | expression ":"                     -- slice/clamp: lower bound
                   | ""                                 -- whole array (`a[]`)
```

On arrays this is indexing/slicing; on numeric values `[start:end]` is clamping.
An empty index `a[]` is the whole array, identical to `a` and `a[:]`. `^` is a
from-end bound usable inside slices: `a[:^]`, `a[1:^]`, `a[:^-1]` and single
index `a[^-1]` are valid (`a[^]` alone and arithmetic like `a[^2]` are not).

### 2.4 Expression strings

```
expr_string      ::= <double-quoted or backtick string used where a condition/callback is expected>
expr_sub         ::= "#"                                -- current element (filter/map/find/where)
                   | "$idx"                             -- current index/key
```

Used by `?>` (filter), `->` (map), and `find()`/`where()` conditions; `#` and `$idx`
substitute the current element and index respectively. `.field` and `.nested.field`
access map/struct fields inside the expression string.

## 3. Statements

```
program          ::= ( statement stmt_sep )* [ statement ]
statement        ::= assignment | var_decl | control_stmt | call_stmt
                   | shell_stmt | misc_stmt
stmt_sep         ::= newline | ";"
```

Statements are terminated by a newline **or** a semicolon (`;`). Block constructs are
multi-line: the opening keyword line, each body statement, and the closing keyword each
occupy their own line (indentation is conventional, not required). The following
productions show the canonical newline form; a `;` may replace any `stmt_sep`.

Two closers are also recognised directly after a statement with no separator:
`end` (closing `def`) and `endtry` (closing `try`). All other closers (`endif`,
`endfor`, `endwhile`, `endcase`, `endstruct`, `endwith`, `endtest`) must be preceded by
a `stmt_sep`.

### 3.1 Assignment

```
assignment       ::= target_list assign_op expression
target_list      ::= lvalue ( "," lvalue )*
lvalue           ::= [ "@" ] identifier            -- `@` marks global target inside a function
                   | lvalue "." identifier
                   | lvalue "[" expression "]"
assign_op        ::= "=" | "+=" | "-=" | "*=" | "/=" | "%="
```

Multiple targets unpack multiple return values: `a,b,c = f(...)`.

Implicit creation: assigning to an undeclared name creates the variable (dynamically
typed). Auto-vivification creates intermediate containers when assigning through an
access path.

### 3.2 `var` declarations

```
var_decl         ::= "var" name_list [ type_spec ] [ "=" expression ]
name_list        ::= identifier ( "," identifier )*
type_spec        ::= identifier                       -- scalar, struct, or namespaced type
                   | namespace "::" identifier
                   | array_type
array_type       ::= "[" [ "]" ] ( "[" [ "]" ] )* [ type_spec ]    -- fixed and/or dynamic dims
```

Validated forms (note: `var x = 5` is **not** valid — the type token is mandatory;
there is no type-inference form of `var`):

```
var z int
var x float32
var p Point
var c ea::struct_type
var cow,pig,sheep animal
var arr [1000] int
var grid [2][3]int
var matrix [][]int
var cube [][][]string
var result []int
```

Runtime usage message: `VAR varname1 [,...varnameX] [optional_size] type [=expression]`.
A bare `var xyz` (no type) fails at runtime with `unknown data type requested 'main::'`
but passes the syntax checker (`-zz`) — see tools/zzaudit/FINDINGS.md.

### 3.2.1 `const`, `static`, and global const

```
const_decl       ::= "const" name_list [ type_spec ] "=" expression
                    | "global" "const" name_list [ type_spec ] "=" expression
static_decl      ::= "static" name_list [ type_spec ] [ "=" expression ]
                    | "static" "const" name_list [ type_spec ] "=" expression
```

- `const` creates a read-only binding (shallow: container contents remain
  mutable). The initializer is required.
- `static` / `static const` are only valid at module top level and create
  persistent namespace-scoped bindings shared by all functions in that namespace
  (multiple files can share a namespace via `NAMESPACE`). Redeclaration in the
  same namespace is an error; mutable statics can be cleared with `UNSET`.
- `global const` creates a process-wide read-only binding in the main scope.
- Plain `var` and `const` at module top level remain transient locals of the
  module-load call, not visible to module functions.
- Static bindings are accessed as `mod::name` (writes require the qualified
  form for external modules); `USE +mod` enables bare reads.

### 3.3 Statement keywords

Keywords begin a statement when they appear at statement position:

```
var, global, const, static, setglob, init, in, pause, help, nop, hist, debug, require, exit, version,
quiet, loud, unset, input, prompt, log, print, println, logging, cls, at, define,
showdef, enddef, return, async, yield, emit, lib, module, namespace, use, while, endwhile,
for, foreach, endfor, continue, break, if, else, endif, case, is, contains, has,
or, endcase, with, endwith, struct, endstruct, showstruct, pane, doc, test, endtest,
assert, on, to, step, as, do, macro, enum, try, catch, then, throws, throw, endtry
```

`permit` and `trap` are library functions, not statement keywords (see
handbook sections 26.1, 27 and 30). Runtime-control helpers such as `timeout`,
`cancel`, `db_begin`, `db_commit`, and `db_rollback` are ordinary stdlib call
expressions rather than keywords/grammar productions. `uses` is lexed but
reserved and is not a valid statement; `enddef` is accepted as an alias for `end`
when closing a `def`/`define`.

### 3.4 `global` declarations

`global` declares a variable in the main function space, so it survives module
loading and is writable from any scope with the `@` prefix. Syntax mirrors
`var`:

```
global_decl      ::= "global" name_list [ size ] type [ "=" expression ]
```

```
global counter int = 0
global a, b float
global sizes [100]int

def bump()
    @counter = counter + 1     # @ required for writes from inside a function
end
```

Inside a function, reads use the bare name and writes require `@`; a bare
assignment creates a local that shadows the global.

## 4. Control flow

## 4. Control flow

### 4.1 Conditionals

```
if_stmt          ::= "if" expression stmt_sep
                     ( statement stmt_sep )*
                     ( "else" "if" expression stmt_sep ( statement stmt_sep )* )*
                     [ "else" stmt_sep ( statement stmt_sep )* ]
                     "endif" [ stmt_sep ]
on_do            ::= "on" expression "do" statement
 stmt_modifier    ::= ( "break" | "continue" | "return" [ expr_list ] ) "if" [ expression ]
```


`else if` chains attach without nested `endif`. `on … do` executes exactly one
statement when the condition is true. Statement-modifier conditionals apply to
`break`, `continue`, and `return` only. The condition is optional for
`return` (bare `return if` and `return 5 if` are legal); `break if` and
`continue if` require it.

### 4.2 Loops

```
for_to           ::= "for" assignment "to" expression [ "step" expression ] [ "do" ] stmt_sep
                     ( statement stmt_sep )* "endfor" [ stmt_sep ]
for_c            ::= "for" [ assignment ] "," [ expression ] "," [ update ] [ "do" ] stmt_sep
                     ( statement stmt_sep )* "endfor" [ stmt_sep ]
update           ::= expression (typically "i++" | "i--" | "i+=n")
foreach          ::= "foreach" identifier [ ":" type ] "in" expression [ "do" ] stmt_sep
                     ( statement stmt_sep )* "endfor" [ stmt_sep ]
while            ::= "while" [ expression ] stmt_sep
                     ( statement stmt_sep )* "endwhile" [ stmt_sep ]
break            ::= "break" [ loop_type ]          -- optional construct type
continue         ::= "continue" [ loop_type ]
loop_type        ::= identifier
```
```

A `while` condition is optional and defaults to `true` (`while` alone is an
infinite loop). The C-form `for` header terms are all optional, so `for ,,`
is legal.

An optional inline `do` may follow the loop header. The body is still a block
closed by `endfor`/`endwhile` — `do` is not a single-statement form:

```
foreach x in list do
    println x
endfor
```

`foreach` also accepts a type annotation, which binds the loop variable as a
struct: `foreach a : animal in farm`.

### 4.3 `case` (switch / pattern match)

```
case_stmt        ::= "case" [ expression ] [ "full" ] stmt_sep
                     ( case_clause stmt_sep ( statement stmt_sep )* )*
                     [ "or" stmt_sep ( statement stmt_sep )* ]
                     "endcase" [ stmt_sep ]
case_clause      ::= "is" expression            -- equality/pattern (enum member)
                   | "has" expression           -- condition on payload
                   | "contains" string_literal  -- regex match
```

`full` (used with enum values) requires exhaustive coverage of all enum members.

### 4.4 `with`

```
with_stmt        ::= "with" ( "enum" | "struct" ) identifier stmt_sep
                     ( statement stmt_sep )* "endwith" [ stmt_sep ]
```

`with enum <type>` opens an enum-matching block; the body is normally a `case` block
closed by `endcase` before the outer `endwith`. `with struct <type>` opens a struct-
scoped block.

## 5. Functions

```
def_stmt         ::= "def" identifier [ "(" [ param_list ] ")" ]
                     [ "->" return_types ] [ stmt_sep ]
                     ( statement [ stmt_sep ] )*    -- "end" may follow directly
                     ( "end" | "enddef" ) [ stmt_sep ]
param_list       ::= param ( "," param )*
param            ::= identifier [ ":" type ] [ "=" expression ]   -- typed, defaulted
return_types     ::= type ( "," type )*
return           ::= "return" [ expr_list ]
expr_list        ::= expression ( "," expression )*
                   | "[" expression ( "," expression )* "]"   -- packed multi-return
async_call       ::= "async" identifier call_expr [ identifier ]
call_expr        ::= [ namespace "::" ] identifier "(" [ args ] ")"   -- function call
```

The parentheses in a `def` header are optional: `def level_3_function` and
`define test_from_function` are both accepted. `enddef` is an alias for `end`.

Parameters may be typed and given defaults; the return type may be declared with
`->`, including multiple return types:

```
def with_defaults(a:int=10, b:string="default")
    return a
end

def multi(x:int) -> int, string, bool
    return x, "ok", true
end
```

Functions may return multiple comma-separated values; callers unpack them with
multi-target assignment. `return if condition` (and `return value if condition`,
or with the condition omitted) are statement-modifier forms.

Struct-associated functions are declared **inside** a `struct` block and take
no `self` parameter — `self` is bound implicitly and is invoked **without
parentheses**:

```
struct point
    x int
    y int
    def sum()          -- no self parameter
        return self.x + self.y
    end
endstruct

p = point(3,4)
n = p.sum             -- not p.sum()
```

Calling with `()` also works. Qualified calls (`point::sum(p)`) resolve against
the standard library first, so prefer the bare form.

Note: the function body begins on the **next line**. Any tokens after the `def`
header on the same line are discarded as freeform trailing content, so `def f() end`
(and `def f() print(1) end`) are accepted with an empty body.

## 6. Structs and enums

```
struct_stmt      ::= "struct" identifier stmt_sep
                     ( struct_field stmt_sep )* "endstruct" [ stmt_sep ]
struct_field     ::= identifier type_spec [ "=" expression ]     -- optional default
enum_stmt        ::= "enum" identifier "(" enum_member ( "," enum_member )* ")"
enum_member      ::= identifier [ "=" expression ]
```

Struct fields default to a declared default value or zero-like value. Enum members
auto-increment unless given an explicit `= value`. `ex` is the predefined exception
enum.

## 7. Modules, namespaces, and C interop

```
module_stmt      ::= "module" string_literal [ "as" identifier ] [ "auto" header_list ]
header_list      ::= string_literal ( string_literal )*
use_stmt         ::= "use" ("-" | "+" | "^") identifier
                   | "use" "push" | "use" "pop"
namespace_stmt   ::= "namespace" identifier          -- current namespace
lib_stmt         ::= "lib" lib_decl
lib_decl         ::= identifier "::" identifier "(" [ c_params ] ")" [ "->" c_type ]
c_params         ::= c_param ( "," c_param )*
c_param          ::= identifier ":" c_type | "..." identifier   -- variadic C
c_type           ::= "int" | "uint" | "float" | "double" | "string" | "pointer" | ...
qualified_ref    ::= identifier "::" identifier      -- namespaced value/type/function
std_bypass       ::= "std::" identifier              -- force stdlib resolution
```

`module` imports a script module; `as` gives an alias. `module "<lib>" as x auto
"<hdr.h>"` additionally parses the C header to discover `#define` constants,
enums, typedefs, struct layouts and function signatures.

`use` manages the namespace resolution chain (`+` adds, `^` moves to front, `-`
removes or resets, `push`/`pop` stack it). `lib` declares a C library symbol for
FFI, and `...name` marks a variadic C function:

```
lib c::printf(format:string, ...args) -> int
```

`std::` forces stdlib lookup, bypassing the USE chain.

**Performance note.** The USE chain is held as an immutable copy-on-write
snapshot and name resolution is cached per symbol kind with generation-based
invalidation, so bare-name lookups do not take a lock or rescan the chain on every
call. Short USE chains also use a direct lock-free path. Declaring `namespace
main` at the top of each module still bypasses the chain entirely, but is no
longer required purely to avoid resolution overhead; its cost is that every
function name across all modules must then be unique.

## 8. Errors and exceptions

```
try_stmt         ::= "try" [ "throws" category ] [ stmt_sep ]
                     ( statement [ stmt_sep ] )*          -- "endtry" may follow directly
                     ( catch_clause ( statement [ stmt_sep ] )* )*
                     [ "then" [ stmt_sep ] ( statement [ stmt_sep ] )* ]
                     "endtry" [ stmt_sep ]
catch_clause     ::= "catch" [ identifier ] [ catch_pred ] [ stmt_sep ]
catch_pred       ::= "is" expr_list              -- comma list = OR
                   | "in" expression
                   | "contains" string_literal
throw_stmt       ::= "throw" [ expression ] [ "with" expression ]
throws_stmt      ::= "throws" expression         -- default category for the block
try_op           ::= expression "??" [ expression ]
```

`then` is the cleanup section that runs regardless of exception. `error_*`
functions introspect error context inside a handler. Error trap registration is
the library call `trap("int"|"error", handler)`, not a statement (see handbook
section 27).

`catch err is "a", "b"` treats the list as alternatives. Predicates may be string
literals, enum members, integers, or variables holding any of those.

**A comma terminates the statement, so `with` is how you attach a message.**
`throw "cat" with "detail"` populates `err.message`. Written as
`throw "cat", "detail"` the comma ends the `throw` after `cat`, and `"detail"`
begins the next statement — so the category is `cat` and the message is empty.
This is the same terminator rule that splits assignment targets from a following
expression in `a, b = f()`.

A bare `throw` inside a `catch` block is a rethrow of the active exception.

**`??` is a throw operator, not a default-value operator.** It raises when the
left side is a failure value — `nil`, a shell result whose `okay` is false, an
`error`, `false`, `0`, or `""` — and the right side is the exception
**category**. A bare `??` with nothing on the right raises with no category.

```
r =| some_command
if r ?? "command_failed"      # raises "command_failed" when r is a failure
    handle(r)
endif
```

The right side must be a usable category: a string literal or an `exreg`
exception member (`ex.my_cat`). An integer literal raises *"Invalid expression in
try operator message"*. It never yields a fallback value, so where a default is
meant, guard explicitly instead.

Note: like `def`, the `try` body begins on the **next line**; any tokens after the
`try` header on the same line are discarded as freeform trailing content, so
`try endtry` is accepted with an empty body.

### 8.1 Exception strictness

What happens to an exception that matches no `catch` is set by the library call
`exception_strictness(mode)` — one of `strict` (default, terminate with
`ERR_EXCEPTION`), `permissive`, `warn` or `disabled`. The call is refused unless
`permit("exception_strictness", true)` has been issued first; without that permit
it returns `nil` and the mode is not applied. See handbook section 26.1.

## 9. Testing

```
test_stmt        ::= "test" string_literal [ "group" string_literal ]
                     [ "assert" ( "fail" | "continue" ) ] stmt_sep
                     ( statement stmt_sep )* "endtest" [ stmt_sep ]
assert           ::= "assert" expression [ "," string_literal ]
doc_stmt         ::= "doc" string_literal
```

Test blocks are ignored during normal script execution and run under `za -t`.

## 10. Misc statements

```
print_family     ::= ( "print" | "println" ) [ expression ( "," expression )* ]
                   | "printf" format_args
output_file      ::= expression "$out" string_literal    -- infix write
input_file       ::= "$in" string_literal                -- read file (unary)
require          ::= "require" ( identifier [ integer ] | semver )
                     -- feature/version check against the stdlib feature table,
                     -- or a Za language version check for a bare semver;
                     -- prints the reason and exits (ERR_REQUIRE) on failure
exit_stmt        ::= "exit" [ expression ]
unset            ::= "unset" identifier
pause            ::= "pause" expression
yield            ::= "yield" [ expression ]
emit             ::= "emit" [ expression ]
log_stmt         ::= "log" [ level ":" ] expression
 level            ::= "emerg" | "alert" | "crit" | "err" | "warn" | "notice" | "info" | "debug"
at_stmt          ::= "at" ...
```

Runtime capability control is the library call `permit(behaviour, bool)`, not a
statement (see handbook section 30).

`$out` is an infix operator: `content $out "/path"` writes to a file. `$in` reads a
file: `content = $in "/path"`. The two file tiers are distinct: `read_file`/`$in`
are for **text**, while binary reads, seeking and appending use the C-style
`fopen`/`fread`/`fseek`/`fwrite`/`fclose`/`feof`/`flock` family.

`pause` takes a number of milliseconds (or a string duration such as `"250ms"`).
`log` accepts an explicit level prefix, as in `log warn: "disk nearly full"`.

The `print`/`println` argument list is optional: bare `print` prints nothing
outside the REPL (a bare line in the REPL), and bare `println` prints just a
newline.

## 11. Operators (terminal inventory)

Arithmetic: `+ - * / % **`
Assignment: `= += -= *= /= %=`
Comparison: `== != < <= > >= ~ ~i`
Boolean: `and or not && || !`
Bitwise: `& | ^ << >>` (also set ops on maps)
Unary: `$pa $pp $pb $pn $pe $uc $lc $st $lt $rt $in $out - + & @`
Range: `..`
Increment: `++ --`
Mapping/filtering: `-> ?>`
Throw operator: `??`
String repetition: `*` (e.g. `"ab" * 3`)
Shell: `| |= =< =@ {…} ${…} &{…}`
Punctuation: `( ) [ ] { } , : :: . ;`
Global: `@`
Path: `$pa $pp $pb $pn $pe`

Numeric clamping reuses bracket indexing: `value[low:high]`, `value[low:]`,
`value[:high]`.

### 11.1 Shell forms

Seven distinct forms, differing in what they return and whether they block:

| form | blocks | result | `.out` | `.code`/`.okay` |
|---|---|---|---|---|
| `\| cmd` | yes | none (prints) | printed | in message only |
| `v =\| cmd` | yes | `{Out,Err,Code,Okay}` | yes | yes |
| `r ={cmd}` | yes | `{Out,Err,Code,Okay}` | yes | yes |
| `system("cmd")` | yes | `{Out,Err,Code,Okay}` | yes | yes |
| `v =< cmd` | yes | stdout string | = value | no |
| `${cmd}` | yes | stdout string | = value | no |
| `&{cmd}` | **no** | `{name, handle}` | via `await` | via `await` |

`=|`, `{…}` and `system()` are the forms that expose exit status. `=<` and
`${…}` yield stdout only, so a non-zero exit is invisible to them.

**Quoting differs by form.** The bare `|` expression takes a **quoted** string.
`=|` and `=<` take the command **unquoted**. `{…}`, `${…}` and `&{…}` are their
own brace tokens and take bare command text — internal spacing is irrelevant:

```
t = table(| "df -h", map(.parse_only true))    # | quoted
r =| df -h                                     # =| unquoted
r ={ df -h }                                   # brace token, bare text
| systemctl restart nginx                      # statement, unquoted
```

Shell calls execute in a long-lived bash coprocess, so `cd` and `export` persist
between calls. Pass `-S` (or call `coproc(false)`) to execute in the parent
process instead, which removes the shell environment — including `$HOME` — but
allows shell calls to run concurrently.

## 12. Statement-layer gaps in `-zz`

The static syntax checker (`za -zz`) performs lexical analysis, phrase/block nesting
validation, statement-shape validation for the common keywords (`if`, `while`,
`for`, `foreach`, `break`, `continue`, `return`, `on`, `with`, `async`, `throw`,
`struct`, `require`, `module`, `namespace`, `assert`, `exit`, `pause`), and static
module resolution. It does **not** compile expressions or type-check statement
bodies. Consequences (detailed in tools/zzaudit/FINDINGS.md):

- Expression-level errors are not caught.
- Bare-name C module declarations that resolve only at runtime are flagged even though
  valid (false positives).
- Statement bodies are never type-checked; only nesting, lexical structure and the
  checked keyword shapes matter.
