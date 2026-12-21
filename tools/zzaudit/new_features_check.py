#!/usr/bin/env python3
"""Targeted syntax/runtime spot-check for newer language features.

This complements the generated corpus without changing its pinned seed/order.
Run with: ZA=/path/to/za python3 tools/zzaudit/new_features_check.py
"""
import os, subprocess, sys, tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
ZA = os.environ.get("ZA", os.path.expanduser("~/go/src/za/za"))
CASES = [
    # (expect_accept, program, description)
    (True, "global const G = 7\nprintln G\n", "global const"),
    (True, "def f()\n  const x = 1\n  return x\nend\nprintln f()\n", "local const"),
    (True, "a = 10\nb = 10.5\nc = 42n\nd = 3.14h\ne = 10.5n\nprintln a+c+d+e\n", "numeric suffixes"),
    (True, "for i=0, i<3, i++\n  x = i\nendfor\nprintln x\n", "c-like for"),
    (True, "x = 0\nwhile x < 3\n  x += 1\nendwhile\nprintln x\n", "while loop"),
    (False, "static var x = 1\n", "static var rejected"),
    (False, "static = 1\n", "static missing name"),
    (False, "const = 1\n", "const missing name"),
]

def main():
    failed = 0
    with tempfile.TemporaryDirectory(prefix="zzaudit-new-") as td:
        for i, (accept, prog, desc) in enumerate(CASES):
            path = os.path.join(td, f"case_{i}.za")
            with open(path, "w") as f:
                f.write(prog)
            p = subprocess.run([ZA, path], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=10)
            ok = p.returncode == 0 and "Error in " not in p.stdout
            if ok != accept:
                failed += 1
                print(f"FAIL [{desc}] accept={accept} rc={p.returncode}: {p.stdout[-300:]!r}")
            else:
                print(f"PASS [{desc}]")
    # Static declarations are module-top-only; check them with -zz syntax mode.
    with tempfile.TemporaryDirectory(prefix="zzaudit-static-") as td:
        for i, prog in enumerate([
            "static counter = 0\ncounter += 1\n",
            "static const answer = 42\n",
        ]):
            path = os.path.join(td, f"static_{i}.za")
            with open(path, "w") as f:
                f.write(prog)
            p = subprocess.run([ZA, "-zz", path], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=10)
            if p.returncode != 0 or '"success":true' not in p.stdout:
                failed += 1
                print(f"FAIL [static -zz case {i}]: {p.stdout[-300:]!r}")
            else:
                print(f"PASS [static -zz case {i}]")
    if failed:
        print(f"{failed} case(s) failed")
        return 1
    print("all new-feature audit cases passed")
    return 0

if __name__ == "__main__":
    sys.exit(main())
