#!/usr/bin/env python3
"""把 verifier_test.go 注入目标工程（临时拷贝）→ go test -json → 报通过/失败条数与失败用例。

用法：
  TARGET=<工程目录> python3 run_verifier.py [--json 结果.json]
"""
import argparse
import json
import os
import shutil
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
KIT = os.path.dirname(HERE)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--json", dest="json_out", default="")
    args = ap.parse_args()

    target = os.path.abspath(os.environ.get("TARGET", os.path.join(KIT, "02_starter")))
    tmp = tempfile.mkdtemp(prefix="verif45_")
    dest = os.path.join(tmp, "app")
    shutil.copytree(target, dest)
    shutil.copy(os.path.join(HERE, "verifier_test.go"),
                os.path.join(dest, "internal/httpapi/verifier_test.go"))

    p = subprocess.run(["go", "test", "-json", "-count=1", "-timeout", "180s",
                        "./internal/httpapi/"],
                       cwd=dest, capture_output=True, text=True,
                       env=dict(os.environ, GOFLAGS="-mod=mod"))
    passed, failed, failed_cases = 0, 0, []
    outputs, build_fail = {}, []
    for line in p.stdout.splitlines():
        try:
            ev = json.loads(line)
        except Exception:
            continue
        t = ev.get("Test", "")
        act = ev.get("Action", "")
        if act == "output":
            outputs.setdefault(t, []).append(ev.get("Output", ""))
        if act == "fail" and t and "/" not in t:
            failed += 1
            failed_cases.append(t)
        if act == "pass" and t and "/" not in t:
            passed += 1
        if act == "build-fail":
            build_fail.append(ev.get("Output", "build-fail"))

    print(f"target={target}")
    print(f"go test exit={p.returncode}")
    print(f"passed={passed} failed={failed}")
    if build_fail or (p.returncode != 0 and passed + failed == 0):
        print("---- build/run fail ----")
        print(p.stdout[-4000:])
        print(p.stderr[-4000:])
    for c in failed_cases:
        msg = "".join(outputs.get(c, []))
        tail = [l for l in msg.splitlines() if "期望" in l or "预算" in l or "FAIL" in l]
        print(f"  FAIL {c}: {tail[-1].strip() if tail else (msg.strip().splitlines()[-1] if msg.strip() else '')}")

    result = {
        "target": target,
        "passed": passed,
        "failed": failed,
        "exit": 0 if (p.returncode == 0 and passed > 0 and failed == 0) else 1,
        "failed_cases": failed_cases,
    }
    if args.json_out:
        with open(args.json_out, "w", encoding="utf-8") as fh:
            json.dump(result, fh, ensure_ascii=False, indent=1)
    shutil.rmtree(tmp, ignore_errors=True)
    sys.exit(result["exit"])


if __name__ == "__main__":
    main()
