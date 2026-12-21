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
    )
fi
tmp=$(mktemp -d "${TMPDIR:-/tmp}/za-vm-equiv.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
failed=0
for f in "${files[@]}"; do
    name=$(basename "$f")
    "$ZA" "$f" >"$tmp/$name.vm" 2>&1; rc_vm=$?
    ZA_BYTECODE=0 "$ZA" "$f" >"$tmp/$name.interp" 2>&1; rc_int=$?
    # Drop ANSI escapes so colour/formatting differences do not create noise.
    sed -E 's/\x1B\[[0-9;?]*[ -\/]*[@-~]//g' "$tmp/$name.vm" >"$tmp/$name.vm.clean"
    sed -E 's/\x1B\[[0-9;?]*[ -\/]*[@-~]//g' "$tmp/$name.interp" >"$tmp/$name.interp.clean"
    if [ "$rc_vm" -ne "$rc_int" ] || ! diff -u "$tmp/$name.vm.clean" "$tmp/$name.interp.clean" >"$tmp/$name.diff"; then
        echo "FAIL vm/interpret parity: $name (vm rc=$rc_vm interp rc=$rc_int)"
        head -80 "$tmp/$name.diff"
        failed=1
    else
        echo "PASS vm/interpret parity: $name (rc=$rc_vm)"
    fi
done
exit "$failed"
