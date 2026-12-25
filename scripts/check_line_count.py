#!/usr/bin/env python3
"""Fail if any backend source file exceeds 500 lines."""

from __future__ import annotations

import os
import sys

LIMIT = 500
SKIP_DIRS = {".git", "bin", "dist", "coverage", "vendor"}
EXTS = {".go", ".sql", ".sh"}


def main() -> int:
    offenders = []
    for dirpath, dirnames, filenames in os.walk("."):
        dirnames[:] = [d for d in dirnames if d not in SKIP_DIRS and not d.startswith(".")]
        for name in filenames:
            _, ext = os.path.splitext(name)
            if ext not in EXTS:
                continue
            path = os.path.join(dirpath, name)
            with open(path, "r", encoding="utf-8", errors="ignore") as handle:
                lines = sum(1 for _ in handle)
            if lines > LIMIT:
                offenders.append((lines, path))
    if offenders:
        print(f"Files over {LIMIT} lines:")
        for lines, path in sorted(offenders, reverse=True):
            print(f"  {lines:5d} {path}")
        return 1
    print(f"All backend source files are within {LIMIT} lines.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
