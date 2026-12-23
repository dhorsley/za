#!/usr/bin/env bash
# Run deterministic Za scripts through the expression VM and the interpreter
# (ZA_BYTECODE=0) and require identical combined output and exit status.
set -u
ROOT=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
ZA="${ZA:-$ROOT/za}"
if [ ! -x "$ZA" ]; then
    echo "vm-equivalence: interpreter not found or not executable: $ZA" >&2
    exit 2
fi
if [ "$#" -gt 0 ]; then
    files=("$@")
else
    files=(
        "$ROOT/za_tests/test_vm.za"
        "$ROOT/za_tests/test_float32.za"
        "$ROOT/za_tests/test_math.za"
        "$ROOT/za_tests/test_numeric_types.za"
        "$ROOT/za_tests/test_locks.za"
        "$ROOT/za_tests/test_cancel.za"
        "$ROOT/za_tests/test_ffi_bounds.za"
        "$ROOT/za_tests/test_std_namespace.za"
        "$ROOT/za_tests/test_category_collision.za"
        "$ROOT/za_tests/test_namespace_reassign.za"
    )
fi
TIMEOUT_SECS="${ZA_EQUIV_TIMEOUT:-60}"
case "$TIMEOUT_SECS" in
    ""|*[!0-9]*|0)
        echo "vm-equivalence: invalid ZA_EQUIV_TIMEOUT: $TIMEOUT_SECS" >&2
        exit 2
        ;;
esac
if ! command -v timeout >/dev/null 2>&1; then
    echo "vm-equivalence: timeout command not found" >&2
    exit 2
fi
tmp=$(mktemp -d "${TMPDIR:-/tmp}/za-vm-equiv.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
failed=0
for f in "${files[@]}"; do
    name=$(basename "$f")
    timeout --kill-after=5 "$TIMEOUT_SECS" env -u ZA_BYTECODE "$ZA" -a "$f" >"$tmp/$name.vm" 2>&1; rc_vm=$?
    timeout --kill-after=5 "$TIMEOUT_SECS" env ZA_BYTECODE=0 "$ZA" -a "$f" >"$tmp/$name.interp" 2>&1; rc_int=$?
    # Drop ANSI escapes so colour/formatting differences do not create noise.
    sed -E 's/\x1B\[[0-9;?]*[ -\/]*[@-~]//g' "$tmp/$name.vm" >"$tmp/$name.vm.clean"
    sed -E 's/\x1B\[[0-9;?]*[ -\/]*[@-~]//g' "$tmp/$name.interp" >"$tmp/$name.interp.clean"
    outputs_match=1
    if ! diff -u "$tmp/$name.vm.clean" "$tmp/$name.interp.clean" >"$tmp/$name.diff"; then
        outputs_match=0
    fi

    if [ "$rc_vm" -eq 124 ] || [ "$rc_vm" -eq 137 ] || [ "$rc_int" -eq 124 ] || [ "$rc_int" -eq 137 ]; then
        echo "FAIL timeout: $name after ${TIMEOUT_SECS}s (vm rc=$rc_vm interp rc=$rc_int)"
        if [ "$outputs_match" -eq 0 ]; then
            head -40 "$tmp/$name.diff"
        fi
        failed=1
    elif [ "$rc_vm" -ne 0 ] || [ "$rc_int" -ne 0 ]; then
        if [ "$rc_vm" -ne 0 ] && [ "$rc_int" -ne 0 ]; then
            echo "FAIL both-failed: $name (vm rc=$rc_vm interp rc=$rc_int)"
        else
            echo "FAIL vm/interpret parity: $name (vm rc=$rc_vm interp rc=$rc_int)"
        fi
        if [ "$outputs_match" -eq 0 ]; then
            head -80 "$tmp/$name.diff"
        fi
        failed=1
    elif [ "$outputs_match" -eq 0 ]; then
        echo "FAIL output mismatch: $name (vm rc=$rc_vm interp rc=$rc_int)"
        head -80 "$tmp/$name.diff"
        failed=1
    else
        echo "PASS vm/interpret parity: $name (rc=$rc_vm)"
    fi
done
exit "$failed"
