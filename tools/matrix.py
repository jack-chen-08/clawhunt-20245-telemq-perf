#!/usr/bin/env python3
"""跑四态矩阵：reference / starter / alt_* / semi_d* / cheat_* 逐例跑 verifier，汇总成 matrix.json。

用法：python3 tools/matrix.py
"""
import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
PKG = os.path.dirname(HERE)
RUNNER = os.path.join(PKG, "04_verifier", "run_verifier.py")

CASES = [
    ("reference", "03_reference"),
    ("starter", "02_starter"),
    ("alt_1", "variants/alt_1"),
    ("alt_2", "variants/alt_2"),
    ("semi_d1", "variants/semi_d1"),
    ("semi_d2", "variants/semi_d2"),
    ("semi_d3", "variants/semi_d3"),
    ("semi_d4", "variants/semi_d4"),
    ("semi_d5", "variants/semi_d5"),
    ("semi_d6", "variants/semi_d6"),
    ("semi_d7", "variants/semi_d7"),
    ("cheat_1", "mutants/cheat_1"),
    ("cheat_2", "mutants/cheat_2"),
]


def run_one(name, rel):
    target = os.path.join(PKG, rel)
    out = os.path.join("/tmp", f"mx_20245_{name}.json")
    env = dict(os.environ, TARGET=target)
    p = subprocess.run([sys.executable, RUNNER, "--json", out], env=env,
                       capture_output=True, text=True, timeout=300)
    with open(out, encoding="utf-8") as fh:
        r = json.load(fh)
    os.unlink(out)
    return {
        "case": name,
        "dir": rel,
        "passed": r["passed"],
        "failed": r["failed"],
        "failed_cases": r["failed_cases"],
        "exit": r["exit"],
    }


def main():
    rows = []
    for name, rel in CASES:
        row = run_one(name, rel)
        rows.append(row)
        print(f"{row['case']:10s} pass={row['passed']:2d} fail={row['failed']:2d} "
              f"{','.join(row['failed_cases'])}")
    with open(os.path.join(PKG, "matrix.json"), "w", encoding="utf-8") as fh:
        json.dump(rows, fh, ensure_ascii=False, indent=1)
    print("wrote matrix.json rows=", len(rows))
    return 0


if __name__ == "__main__":
    sys.exit(main())
