# Za on Alpine (musl) with FFI and PCRE2

This directory documents the Alpine/musl FFI build of Za, the runtime packages
it needs, and an example PCRE2 module that replaces the PCRE1-backed `reg_*`
builtins using Za's FFI (`MODULE "libpcre2-8.so.0"`). The `alpineffi` build is
the full-feature Alpine build: it enables FFI and sqlite3 (via cgo) and uses
the PCRE2 module for regex support.

## Why a separate Alpine FFI build?

Za's existing Alpine target is a pure-Go, fully static, `CGO_ENABLED=0` build:

```sh
./build alpine [strip] [upx]      # -> za.alpine, no cgo, no FFI, no reg_* PCRE
```

FFI requires cgo and a C compiler; therefore it cannot be enabled in that
static build. The `alpineffi` target is a second, cgo-enabled musl build:

```sh
./build alpineffi [strip] [upx]   # -> za.alpine.ffi
```

The build auto-detects the C compiler: `gcc` on an Alpine host, otherwise it
looks for `musl-gcc`, `x86_64-linux-musl-gcc` or
`x86_64-alpine-linux-musl-gcc` on `PATH`. Set `CC=...` only to override that
choice. If no musl compiler is found the build stops with a clear error rather
than silently producing a glibc binary.

The FFI code does not link libffi at build time — it is loaded at runtime with
`dlopen`/`dlsym` (no `ffi.h` is included). No PCRE1 headers or libraries are
needed either: the target keeps the `netgo` build tag, which excludes
`lib-pcre.go` (the PCRE1-backed `reg_*` builtins), and does not pass `-lpcre`.
`CGO_ENABLED=1` plus no `noffi` tag keeps the FFI files
(`//go:build !noffi && cgo`) compiled in.

### Build prerequisites

- Go matching `go.mod` (currently Go 1.26).
- A musl-targeting C compiler, auto-detected as described above. `musl-gcc`
  is the executable name; package names vary by distribution:
  - Debian/Ubuntu: package `musl-tools` provides `musl-gcc`
  - Arch: package `musl` provides `musl-gcc` and `x86_64-linux-musl-gcc`
  - Alpine: package `build-base` provides `gcc` (auto-detected)
  - cross-toolchains providing `x86_64-linux-musl-gcc` also work
  - use `CC=...` if your compiler has a different name/wrapper (for example
    a wrapper around `zig cc -target x86_64-linux-musl`).

If no musl compiler is found the build stops with a clear error, so a glibc
binary cannot silently be produced under an Alpine name. The result is a
dynamically linked musl binary (`/lib/ld-musl-x86_64.so.1`), not a glibc
binary and not statically linked with musl. `za.alpine` remains the static
no-FFI artifact.

## Runtime requirements (Dockerfile)

A runtime image needs only:

```dockerfile
RUN apk add --no-cache libffi pcre2
```

- `libffi` (`libffi.so.8`) — loaded by Za when a C library is imported via
  `MODULE`. If it is missing, Za still starts; the FFI import fails with the
  clear "C FFI requires libffi but it was not found" message (which already
  lists `apk add libffi` as the Alpine fix). Bundles made with `za -xx` can
  embed `libffi.so.8` next to the extracted script instead.
- `pcre2` (`libpcre2-8.so.0`) — loaded by `pcre2.mod` in this directory. It is
  a normal runtime shared-library dependency and is not embedded by `-xx`.

No compiler, headers, or development packages belong in the runtime image.
The Dockerfile in this directory is a runtime-only test image: it expects a
pre-built `za` binary (copied to `./za` in this directory before
`docker build`) and runs `test_pcre2.za` as its entry point:

```sh
cd docs/alpine
cp /path/to/za.alpine.ffi ./za
docker build -t za-alpine-ffi .
docker run --rm za-alpine-ffi
```

The image copies `za` to `/usr/local/bin/za`, copies `pcre2.mod` and
`test_pcre2.za` to `/opt/za/`, and uses:

```dockerfile
ENTRYPOINT ["/usr/local/bin/za", "-a", "/opt/za/test_pcre2.za"]
```

`-a` stops on the first failed assertion. Expected output is clean, ending
with `ALL PCRE2 FFI TESTS PASSED`:

```text
PCRE2 FFI tests
  parity: reg_match ok
  parity: reg_filter ok
  parity: reg_replace ok
  extensions: options and UTF ok
  extensions: groups and template replace ok
  graceful errors ok
  cache size, clear and limit ok
  features: sqlite3 ok
ALL PCRE2 FFI TESTS PASSED
```

The graceful-error tests do not print errors; they assert `reg_last_error()`.
The sqlite3 test checks that the cgo-enabled `alpineffi` build has working
SQLite support as well as FFI/PCRE2.

### Install without Docker

For a stripped Alpine build with cgo/FFI, sqlite3 and PCRE2-via-FFI:

```sh
# Build prerequisites: Go, a musl-targeting C compiler (gcc on Alpine,
# musl-gcc elsewhere), optional upx.
./build alpineffi strip
```

This produces `za.alpine.ffi` (and installs the stripped binary to `/usr/bin`
unless `-path DIR` is given). On the Alpine runtime host:

```sh
apk add --no-cache libffi pcre2
# Copy za.alpine.ffi and docs/alpine/pcre2.mod next to your script.
cp za.alpine.ffi /usr/local/bin/za
cp docs/alpine/pcre2.mod /opt/za/pcre2.mod
```

The script then imports the example module from its own directory:

```za
MODULE "./pcre2.mod" AS rx
USE +rx

if rx::reg_match("abc 123-def", `(\d+)-(\w+)`)
    println rx::reg_group("abc 123-def", `(\d+)-(\w+)`, 1)   # 123
endif
```

sqlite3 needs no extra Alpine package because `go-sqlite3` bundles SQLite; the
C compiler is only required at build time. `./build alpine` is the separate
static (`CGO_ENABLED=0`) build and does not include sqlite3 or FFI.

### Build and run the test image

`run-test.sh` builds the Alpine FFI binary, copies it into the Docker context,
builds the runtime image and runs the test script:

```sh
# Auto-detects gcc on Alpine, musl-gcc/x86_64-linux-musl-gcc elsewhere
docs/alpine/run-test.sh

# Override the detected compiler if needed
CC=musl-gcc docs/alpine/run-test.sh

# Build only, then report the binary path
docs/alpine/run-test.sh --no-docker

# Skip the build and test an existing Alpine FFI binary
ZA_BINARY=/path/to/za.alpine.ffi docs/alpine/run-test.sh
```

The build step runs `./build alpineffi strip -path <temp-dir>` (the target
auto-detects the musl compiler as described above) so nothing is installed to
`/usr/bin`; the binary is also left at `za.alpine.ffi` in the repo root. The resulting `za.alpine.ffi` is copied as `za` into a temporary Docker
build context alongside this directory's `Dockerfile`, `pcre2.mod` and
`test_pcre2.za`, then the runtime image is built and run. `DOCKER` and
`ZA_ALPINE_IMAGE` override the Docker command and image tag.

## PCRE2 via FFI: `pcre2.mod`

Import from a script in the same directory:

```za
MODULE "./pcre2.mod" AS rx
USE +rx                      # enables pcre2_opts.* shorthand

if rx::reg_match("abc 123-def", `(\d+)-(\w+)`)
    println rx::reg_group("abc 123-def", `(\d+)-(\w+)`, 1)   # 123
endif
```

The module loads `libpcre2-8.so.0` through FFI. libpcre2-8 exports
width-suffixed symbols (`pcre2_compile_8`, `pcre2_match_8`, ...), which the
`LIB` declarations use explicitly. Compile/matching use explicit byte lengths
(`len(s)`), and a module-level `pcre2_cache` map caches compiled patterns (up
to 128 entries); `match_data` is created and freed per call. JIT is attempted
best-effort and falls back to the interpreter when unavailable.

Module state uses persistent module `static` declarations (`static` /
`static const`), so importing the module does not collide with other scripts'
`@` globals. Individual static assignments are automatically synchronized by
the runtime; multi-step cache operations still need a named lock; see
[Caching and concurrency](#caching-and-concurrency).

### Parity with the PCRE1 `reg_*` builtins

The `reg_match`, `reg_filter` and `reg_replace` wrappers reproduce the old
builtin behaviour:

- `reg_match(subject, pattern)` — boolean; an empty pattern returns `true`;
  inline modifiers (`(?i)`, `(?m)`, `(?s)`, ...) work as before. Default is
  byte semantics (`reg_match("é", "^.$")` is false), exactly like the old
  PCRE1 build.
- `reg_filter(subject, pattern)` — returns `[[start,end], ...]` arrays of
  non-overlapping match offsets. Empty matches advance by one byte, matching
  go-pcre `FindAllIndex` (for example `reg_filter("aaa", "a*")` gives
  `[[0,3],[3,3]]`).
- `reg_replace(subject, pattern, replacement[, flags])` — global **literal**
  replacement. The old builtin did not expand `$1`/`$2` in the replacement,
  and neither does this wrapper (`PCRE2_SUBSTITUTE_LITERAL`). The optional
  fourth argument is the old PCRE1 match-time flag set, mapped to PCRE2
  match options (`PCRE_NOTBOL` 0x80 -> `PCRE2_NOTBOL` 0x1, etc.).
- Invalid patterns return `false` / `[]` / the original subject silently; the
  reason is available from `reg_last_error()` (for example
  `regex compile failed: missing closing parenthesis at offset 9`). Runtime
  match errors other than no-match (for example invalid UTF-8 subject with
  `pcre2_opts.utf`) are also recorded there. A successful compile or an empty
  `reg_match` clears the previous error. The old builtins aborted the
  expression on a bad pattern; graceful failure is an intentional divergence.

### Extensions beyond the old builtins

- `pcre2_opts` enum — PCRE2 compile options: `caseless=8`, `dotall=32`,
  `multiline=1024`, `ucp=131072`, `utf=524288`. With `USE +rx`, use them as
  `pcre2_opts.utf`, combining with `+` as needed
  (`pcre2_opts.utf + pcre2_opts.ucp`).
- `reg_match_opt(subject, pattern, opts)` — match using compile options, e.g.
  `rx::reg_match_opt("é", "^.$", pcre2_opts.utf)` is `true`. UTF mode is
  opt-in.
- `reg_replace_tpl(subject, pattern, replacement[, opts])` — template
  replacement with numbered and named backreferences (`$1`, `$3/$2/$1`,
  `${day}/${month}/${year}`).
- `reg_group(subject, pattern, index[, opts])` — captured group text for the
  first match (`""` when unset/out of range).
- `reg_group_named(subject, pattern, name[, opts])` — captured group by name
  using `pcre2_substring_number_from_name_8`; an unknown name returns `""` and
  sets `reg_last_error()`.
- `reg_last_error()` — last compile, match, substitute or group-name error
  message; `""` when the last operation succeeded.
- `reg_cache_size()` — number of compiled patterns currently cached.
- `reg_cache_clear()` — free and remove all cached compiled patterns; returns
  the number removed.

### Caching and concurrency

`pcre2.mod` stores its state in namespace-scoped `static` variables/constants.
Automatic runtime locking makes individual assignments atomic, but the cache
check/compile/store sequence and FFI pointers still need a wider critical
section. The compiled-pattern cache is capped at 128 entries: compiling a new
pattern when the cache is full clears the cache (freeing the old
`pcre2_code` pointers) before adding the new entry. Do not call
`reg_cache_clear()` while another task is using the module.

When calls to `pcre2.mod` can run concurrently, guard whole calls (and any
`reg_last_error()` read) with the same named Za mutex:

```za
if lock("pcre2", 5000)
    ok = rx::reg_match("abc 123-def", `(\d+)-(\w+)`)
    if not ok
        err = rx::reg_last_error()
    endif
    unlock("pcre2")
endif
```

- `lock(name [, timeout_ms])` acquires the named mutex (creating it) and
  returns `false` on timeout.
- `trylock(name)` is a single non-blocking attempt returning `true` if
  acquired.
- `unlock(name)` releases it; only the holder may unlock.

Za locks are **non-reentrant**: use an explicit timeout, do not nest calls
that re-acquire the same lock, and never hold the lock across an `await` of a
task that needs the same lock.

Common PCRE scenarios are exercised in `test_pcre2.za`: anchors, inline
modifiers, lookahead/lookbehind, escaped literals, word boundaries,
alternation, non-greedy quantifiers, multiline/global offsets, UTF/Unicode
properties, named groups, template replacement, long-input replacement
overflow, empty matches, no-match, and invalid-pattern handling.

## Files

- `run-test.sh` — builds `za.alpine.ffi`, copies it into the Docker context, builds/runs the test image.
- `Dockerfile` — runtime-only Alpine test image; takes the pre-built `za`
  binary in this directory and runs the test script.
- `pcre2.mod` — PCRE2 FFI module and parity wrappers.
- `test_pcre2.za` — parity and extended regression/example script.
