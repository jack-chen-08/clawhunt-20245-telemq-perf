#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""收集 evidence/*.txt（全部为真实命令输出，带 exit code；时间轴记相对时点 T0，不写绝对日期）。

用法：python3 tools/collect_evidence.py
"""
import json
import os
import shutil
import subprocess
import sys
import time
import urllib.error
import urllib.request

PKG = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
EV = os.path.join(PKG, "evidence")


def run(cmd, cwd=None, timeout=300):
    p = subprocess.run(cmd, shell=True, cwd=cwd, capture_output=True, text=True, timeout=timeout)
    return p.returncode, (p.stdout or "") + (p.stderr or "")


def write(name, title, blocks):
    p = os.path.join(EV, name)
    with open(p, "w", encoding="utf-8") as fh:
        fh.write("# %s\n" % title)
        # 时间轴用相对时点 T0，不写绝对日期：证据可复现，且不与题面场景的年份冲突
        fh.write("# at 相对时点 T0（本文件不声明绝对日期；各块按执行顺序排列）\n")
        for head, code, out in blocks:
            fh.write("\n## %s\n" % head)
            fh.write("$ # exit=%s\n" % code)
            fh.write(out.rstrip() + "\n")
    print("wrote", name, os.path.getsize(p), "bytes")


def verify(target):
    code, out = run("TARGET=%s python3 run_verifier.py" % os.path.relpath(target, os.path.join(PKG, "04_verifier")),
                    cwd=os.path.join(PKG, "04_verifier"))
    return code, out


def main():
    os.makedirs(EV, exist_ok=True)

    # 01 reference
    code, out = verify(os.path.join(PKG, "03_reference"))
    vc, vout = run("go vet ./... && go build ./...", cwd=os.path.join(PKG, "03_reference"))
    write("01_reference.txt", "reference 验收器实跑（应 15/15）", [
        ("verifier: TARGET=03_reference", code, out),
        ("go vet ./... && go build ./...", vc, vout),
    ])

    # 02 starter
    code, out = verify(os.path.join(PKG, "02_starter"))
    vc, vout = run("go vet ./... && go build ./...", cwd=os.path.join(PKG, "02_starter"))
    bc, bout = run("grep -n 'BUG(' internal/httpapi/handler.go", cwd=os.path.join(PKG, "02_starter"))
    write("02_starter.txt", "starter 验收器实跑（应 4/15，11 红）", [
        ("verifier: TARGET=02_starter", code, out),
        ("go vet ./... && go build ./...", vc, vout),
        ("grep -n 'BUG(' internal/httpapi/handler.go", bc, bout),
    ])

    # 03 alt + semi + cheat
    blocks = []
    cases = ["variants/alt_1", "variants/alt_2"] + ["variants/semi_d%d" % i for i in range(1, 8)] + [
        "mutants/cheat_1", "mutants/cheat_2"]
    for rel in cases:
        code, out = verify(os.path.join(PKG, rel))
        blocks.append(("verifier: TARGET=%s" % rel, code, out))
    write("03_alt_and_semi.txt", "等价实现 / 半成品 / 规避解 逐例实跑", blocks)

    # 04 matrix
    man = json.load(open(os.path.join(PKG, "matrix.json"), encoding="utf-8"))
    lines = ["| 例 | 通过 | 失败 | 红的断言 |", "| --- | --- | --- | --- |"]
    for r in man:
        fails = ", ".join(x.split("_")[0] for x in r["failed_cases"]) or "—"
        lines.append("| %s | %d | %d | %s |" % (r["case"], r["passed"], r["failed"], fails))
    write("04_matrix.txt", "四态矩阵（matrix.json 的人读版）", [
        ("matrix table", 0, "\n".join(lines)),
        ("matrix.json", 0, json.dumps(man, ensure_ascii=False, indent=2)),
    ])

    # 05 env
    code1, o1 = run("go version; uname -sr; python3 -V; git --version")
    srv = sim_requests()
    a_code, a_out = verify(os.path.join(PKG, "03_reference"))
    b_code, b_out = verify(os.path.join(PKG, "03_reference"))
    write("05_env.txt", "环境与复现稳定性", [
        ("toolchain", code1, o1),
        ("独立启动：go run ./cmd/api（两次同设备请求 + 404/400/405 契约）", srv[0], srv[1]),
        ("verifier 连跑第 1 次", a_code, a_out),
        ("verifier 连跑第 2 次", b_code, b_out),
        ("两次输出是否逐字相同", 0, "same=%s" % (a_out == b_out)),
    ])

    # 05b 确定性判据：V05 读 PeakInFlight()≥2、V07 读 DeadlineSeen()、V09 读 CancelSeen()，
    # 不含任何耗时比较——同一包连跑 5 次要 5/5 同结果（慢机/噪声/负载不翻转红绿）。
    runs = []
    for _ in range(5):
        runs.append(verify(os.path.join(PKG, "03_reference")))
    same = len({o for _, o in runs}) == 1
    summ = []
    for k, (c, o) in enumerate(runs, 1):
        keep = [l.strip() for l in o.splitlines()
                if l.startswith("go test exit=") or l.startswith("passed=")]
        summ.append("run%d exit=%d | %s" % (k, c, " ; ".join(keep)))
    write("calibrated_5runs.txt", "确定性判据（在飞峰值 / ctx.Deadline 剩余 / ctx.Err()）：reference 连跑 5 次同结果", [
        ("5 次逐轮汇总（每次都应 exit=0 / passed=15 failed=0）", 0, "\n".join(summ)),
        ("5 次输出是否逐字相同", 0, "same=%s（逐字比对整段 verifier 输出）" % same),
        ("第 1 次 verifier 输出", runs[0][0], runs[0][1]),
    ])

    # 06 review
    hc, hout = run("sha256sum 04_verifier/verifier_test.go 04_verifier/run_verifier.py")
    gc, gout = run("grep -c 'func Test' 04_verifier/verifier_test.go; grep -c 't.Run(' 04_verifier/verifier_test.go")
    dc, dout = run("go test -count=1 ./internal/httpapi/ 2>&1 | tail -3", cwd=os.path.join(PKG, "03_reference"))
    write("06_review.txt", "复核记录：断言数 / 验收器指纹 / 参考解包内 go test", [
        ("verifier 文件指纹", hc, hout),
        ("断言数（顶层 Test 函数 / 子断言）", gc, gout),
        ("03_reference 包内 go test", dc, dout),
    ])



def sim_requests():
    """起真服务，curl 两次同一设备 + 三条坏路径，收集原始响应。"""
    port = 8245
    env = dict(os.environ)
    env["HOME"] = "/home/ubuntuuser"
    proc = subprocess.Popen(
        "go run ./cmd/api -addr 127.0.0.1:%d -devices 40" % port,
        shell=True, cwd=os.path.join(PKG, "03_reference"), env=env,
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, start_new_session=True)
    out = []
    try:
        ready = False
        for _ in range(120):
            time.sleep(0.5)
            try:
                urllib.request.urlopen("http://127.0.0.1:%d/devices/DEV-0005/latest" % port, timeout=2).read()
                ready = True
                break
            except Exception:
                continue
        if not ready:
            return 1, "server not ready"
        for path in ["/devices/DEV-0005/latest", "/devices/DEV-0005/latest", "/devices/DEV-9999/latest",
                     "/devices", "/devices/DEV-0005", "/devices/DEV-0005/other"]:
            req = urllib.request.Request("http://127.0.0.1:%d%s" % (port, path))
            try:
                with urllib.request.urlopen(req, timeout=5) as r:
                    out.append("%s -> %d %s" % (path, r.status, r.read().decode().strip()))
            except urllib.error.HTTPError as e:
                out.append("%s -> %d %s" % (path, e.code, e.read().decode().strip()))
        req = urllib.request.Request("http://127.0.0.1:%d/devices/DEV-0005/latest" % port, data=b"{}", method="POST")
        try:
            urllib.request.urlopen(req, timeout=5)
        except urllib.error.HTTPError as e:
            out.append("%s -> %d %s" % ("POST /devices/DEV-0005/latest", e.code, e.read().decode().strip()))
        return 0, "\n".join(out)
    finally:
        run("kill -TERM -%d 2>/dev/null; sleep 1" % os.getpgid(proc.pid))


if __name__ == "__main__":
    sys.exit(main())
