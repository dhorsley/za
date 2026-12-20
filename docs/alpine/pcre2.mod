# pcre2.mod - PCRE2 reg_* alternatives via Za FFI (libpcre2-8).
#
# Loads libpcre2-8.so.0 at runtime with MODULE/FFI; no link-time PCRE1/PCRE2.
# Requires a cgo-enabled Za build (FFI) and libpcre2-8 at runtime.
#
# Usage:
#   MODULE "./pcre2.mod" AS rx
#   USE +rx                      # makes pcre2_opts.utf etc. available bare
#
# Parity with Za's PCRE1 reg_* builtins:
#   reg_match(subject, pattern)            bool; empty pattern is true
#   reg_filter(subject, pattern)           [[start,end], ...] non-overlapping offsets
#   reg_replace(subject, pat, repl[, fl])  global *literal* replacement; fl = PCRE1 match flags
# Invalid patterns return false/[]/subject silently; see reg_last_error() (graceful, unlike the old abort).
#
# Extensions:
#   pcre2_opts (enum)                      caseless=8, dotall=32, multiline=1024, ucp=131072, utf=524288
#   reg_match_opt(subject, pattern, opts)  compile options, e.g. pcre2_opts.utf
#   reg_replace_tpl(subject, pat, repl[, opts])  global template replacement ($1, ${name})
#   reg_group(subject, pat, index[, opts])       captured group text, "" if unset
#   reg_group_named(subject, pat, name[, opts])  captured group by name
#   reg_last_error()                       message from the last compile/match/substitute/group error
#   reg_cache_size() / reg_cache_clear()   compiled-pattern cache inspection/clearing (capped at 128)
#
# State uses namespace-scoped static variables/constants. Individual static
# assignments are automatically locked, but multi-step cache operations and FFI
# pointers still need an outer named Za lock for concurrent calls; see
# docs/alpine/README.md.

MODULE "libpcre2-8.so.0" AS pcre2

LIB pcre2::pcre2_compile_8(pattern:string, length:uint64, options:uint, errorcode:pointer, erroroffset:pointer, ccontext:pointer) -> pointer
LIB pcre2::pcre2_match_8(code:pointer, subject:string, length:uint64, startoffset:uint64, options:uint, match_data:pointer, mcontext:pointer) -> int
LIB pcre2::pcre2_match_data_create_from_pattern_8(code:pointer, gcontext:pointer) -> pointer
LIB pcre2::pcre2_match_data_free_8(md:pointer) -> void
LIB pcre2::pcre2_code_free_8(code:pointer) -> void
LIB pcre2::pcre2_get_ovector_pointer_8(md:pointer) -> pointer
LIB pcre2::pcre2_substitute_8(code:pointer, subject:string, length:uint64, startoffset:uint64, options:uint, match_data:pointer, mcontext:pointer, replacement:string, rlength:uint64, outputbuffer:pointer, outlengthptr:pointer) -> int
LIB pcre2::pcre2_get_error_message_8(errorcode:int, buffer:pointer, bufflen:uint64) -> int
LIB pcre2::pcre2_substring_number_from_name_8(code:pointer, name:string) -> int
LIB pcre2::pcre2_jit_compile_8(code:pointer, options:uint) -> int

# Public PCRE2 compile option bits. Combine with + as needed:
# rx::reg_match_opt(sub, pat, pcre2_opts.utf + pcre2_opts.ucp)
enum pcre2_opts ( caseless=8, dotall=32, multiline=1024, ucp=131072, utf=524288 )

# Private substitute option bits: PCRE2_SUBSTITUTE_GLOBAL, _OVERFLOW_LENGTH, _LITERAL
static const pcre2_f_global = 256
static const pcre2_f_overflow = 4096
static const pcre2_f_literal = 32768

static pcre2_cache map = map()
static const pcre2_cache_max = 128
static pcre2_last_error string = ""

def reg_last_error()
    return pcre2_last_error
enddef

def reg_cache_size()
    return len(pcre2_cache)
enddef

def reg_cache_clear()
    n = len(pcre2_cache)
    foreach k in keys(pcre2_cache)
        pcre2::pcre2_code_free_8(pcre2_cache[k])
    endfor
    pcre2_cache = map()
    return n
enddef

def re_error(ec)
    buf = c_alloc(256)
    msg = "pcre2 error " + as_string(ec)
    if pcre2::pcre2_get_error_message_8(ec, buf, 256) >= 0
        msg = c_ptr_to_string(buf)
    endif
    c_free(buf)
    return msg
enddef

# Map PCRE1 match-time option bits (as accepted by the old reg_replace flags argument)
# onto their PCRE2 equivalents. Compile-only PCRE1 bits have no match-time effect.
def map_pcre1_flags(f)
    m = 0
    if (f & 16) != 0
        m = m + 2147483648       # PCRE_ANCHORED (0x10) -> PCRE2_ANCHORED (0x80000000)
    endif
    if (f & 128) != 0
        m = m + 1                # PCRE_NOTBOL (0x80) -> PCRE2_NOTBOL (0x1)
    endif
    if (f & 256) != 0
        m = m + 2                # PCRE_NOTEOL (0x100) -> PCRE2_NOTEOL (0x2)
    endif
    if (f & 1024) != 0
        m = m + 4                # PCRE_NOTEMPTY (0x400) -> PCRE2_NOTEMPTY (0x4)
    endif
    if (f & 8192) != 0
        m = m + 1073741824       # PCRE_NO_UTF8_CHECK (0x2000) -> PCRE2_NO_UTF_CHECK (0x40000000)
    endif
    if (f & 32768) != 0
        m = m + 16               # PCRE_PARTIAL_SOFT (0x8000) -> PCRE2_PARTIAL_SOFT (0x10)
    endif
    if (f & 134217728) != 0
        m = m + 32               # PCRE_PARTIAL_HARD (0x08000000) -> PCRE2_PARTIAL_HARD (0x20)
    endif
    if (f & 268435456) != 0
        m = m + 8                # PCRE_NOTEMPTY_ATSTART (0x10000000) -> PCRE2_NOTEMPTY_ATSTART (0x8)
    endif
    return m
enddef

def re_compile(pat, opts)
    pcre2_last_error = ""
    key = as_string(opts) + ":" + pat
    if pcre2_cache[key] != nil
        return pcre2_cache[key]
    endif
    if len(pcre2_cache) >= pcre2_cache_max
        reg_cache_clear()
    endif
    ec = c_alloc(4)
    eo = c_alloc(8)
    code = pcre2::pcre2_compile_8(pat, len(pat), opts, ec, eo, c_null())
    if c_ptr_is_null(code)
        pcre2_last_error = "regex compile failed: " + re_error(c_get_int32(ec, 0)) + " at offset " + as_string(c_get_uint64(eo, 0))
        c_free(ec)
        c_free(eo)
        return nil
    endif
    c_free(ec)
    c_free(eo)
    # Best-effort JIT; pcre2_match falls back to the interpreter when JIT is unavailable.
    pcre2::pcre2_jit_compile_8(code, 1)
    pcre2_cache[key] = code
    return code
enddef

def reg_match_opt(sub, pat, opts)
    pcre2_last_error = ""
    if pat == ""
        return true
    endif
    code = re_compile(pat, opts)
    if code == nil
        return false
    endif
    md = pcre2::pcre2_match_data_create_from_pattern_8(code, c_null())
    if c_ptr_is_null(md)
        pcre2_last_error = "regex match data allocation failed"
        return false
    endif
    rc = pcre2::pcre2_match_8(code, sub, len(sub), 0, 0, md, c_null())
    if rc < -1
        pcre2_last_error = "regex match failed: " + re_error(rc)
    endif
    pcre2::pcre2_match_data_free_8(md)
    return rc >= 0
enddef

def reg_match(sub, pat)
    return reg_match_opt(sub, pat, 0)
enddef

def reg_filter(sub, pat)
    out = []
    code = re_compile(pat, 0)
    if code == nil
        return out
    endif
    md = pcre2::pcre2_match_data_create_from_pattern_8(code, c_null())
    if c_ptr_is_null(md)
        pcre2_last_error = "regex match data allocation failed"
        return out
    endif
    pos = 0
    while pos <= len(sub)
        rc = pcre2::pcre2_match_8(code, sub, len(sub), pos, 0, md, c_null())
        if rc < 0
            if rc < -1
                pcre2_last_error = "regex match failed: " + re_error(rc)
            endif
            break
        endif
        ov = c_ptr_to_int(pcre2::pcre2_get_ovector_pointer_8(md))
        s = as_int(c_get_int64_at_addr(ov, 0))
        e = as_int(c_get_int64_at_addr(ov, 8))
        append_to(ref out, [s, e])
        if e == s
            pos = e + 1
        else
            pos = e
        endif
    endwhile
    pcre2::pcre2_match_data_free_8(md)
    return out
enddef

# Global replacement using the substitute buffer; literal_mode selects PCRE2_SUBSTITUTE_LITERAL.
def re_replace_common(sub, pat, repl, opts, match_flags, literal_mode)
    code = re_compile(pat, opts)
    if code == nil
        return sub
    endif
    sopt = pcre2_f_global + pcre2_f_overflow + map_pcre1_flags(match_flags)
    if literal_mode
        sopt = sopt + pcre2_f_literal
    endif
    size = len(sub) * 2 + len(repl) * 2 + 64
    out = c_alloc(size)
    outlen = c_alloc(8)
    c_set_uint64(outlen, 0, size)
    rc = pcre2::pcre2_substitute_8(code, sub, len(sub), 0, sopt, c_null(), c_null(), repl, len(repl), out, outlen)
    if rc == -48
        need = as_int(c_get_uint64(outlen, 0))
        c_free(out)
        out = c_alloc(need)
        c_set_uint64(outlen, 0, need)
        rc = pcre2::pcre2_substitute_8(code, sub, len(sub), 0, sopt, c_null(), c_null(), repl, len(repl), out, outlen)
    endif
    result = sub
    if rc > 0
        result = c_ptr_to_string(out)
    else if rc < 0
        pcre2_last_error = "regex substitute failed: " + re_error(rc)
    endif
    c_free(out)
    c_free(outlen)
    return result
enddef

def reg_replace(sub, pat, repl, flags=0)
    return re_replace_common(sub, pat, repl, 0, flags, true)
enddef

def reg_replace_tpl(sub, pat, repl, opts=0)
    return re_replace_common(sub, pat, repl, opts, 0, false)
enddef

def reg_group(sub, pat, idx, opts=0)
    code = re_compile(pat, opts)
    if code == nil
        return ""
    endif
    md = pcre2::pcre2_match_data_create_from_pattern_8(code, c_null())
    if c_ptr_is_null(md)
        pcre2_last_error = "regex match data allocation failed"
        return ""
    endif
    rc = pcre2::pcre2_match_8(code, sub, len(sub), 0, 0, md, c_null())
    if rc < -1
        pcre2_last_error = "regex match failed: " + re_error(rc)
    endif
    result = ""
    if rc > idx and idx >= 0
        ov = c_ptr_to_int(pcre2::pcre2_get_ovector_pointer_8(md))
        s = as_int(c_get_int64_at_addr(ov, idx * 16))
        e = as_int(c_get_int64_at_addr(ov, idx * 16 + 8))
        if s >= 0 and e >= s
            result = substr(sub, s, e - s)
        endif
    endif
    pcre2::pcre2_match_data_free_8(md)
    return result
enddef

def reg_group_named(sub, pat, name, opts=0)
    code = re_compile(pat, opts)
    if code == nil
        return ""
    endif
    idx = pcre2::pcre2_substring_number_from_name_8(code, name)
    if idx < 0
        pcre2_last_error = "regex unknown group name: " + name
        return ""
    endif
    return reg_group(sub, pat, idx, opts)
enddef
