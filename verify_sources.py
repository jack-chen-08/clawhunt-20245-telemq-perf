#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""源码逐字节核对：按 source-manifest.json 逐文件比 sha256 与字节数。

用法：python3 verify_sources.py            # 在交付包根执行
退出码：0 全部对齐；1 有不符 / 缺失 / 多出；2 清单本身无效。
只读：不改任何文件、不联网。
"""
import hashlib
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
MANIFEST = os.path.join(HERE, "source-manifest.json")
SKIP_DIRS = {".git", "__pycache__"}
# 不参与清单的四个文件：清单自身、本脚本、本脚本的输出、全量哈希表
SKIP_FILES = {
    "source-manifest.json",
    "verify_sources.py",
    "evidence/07_sources.txt",
    "evidence/SHA256SUMS.txt",
}


def sha256_of(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def walk(root):
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames[:] = sorted(d for d in dirnames if d not in SKIP_DIRS)
        for fn in sorted(filenames):
            full = os.path.join(dirpath, fn)
            yield os.path.relpath(full, root).replace(os.sep, "/")


def main():
    try:
        with open(MANIFEST, "r", encoding="utf-8") as fh:
            manifest = json.load(fh)
    except Exception as exc:
        print("invalid source-manifest.json: %s" % exc)
        return 2
    entries = manifest.get("files")
    if not isinstance(entries, list) or not entries:
        print("invalid source-manifest.json: files 为空")
        return 2

    bad = 0
    checked = 0
    total_bytes = 0
    for e in entries:
        rel = e.get("path", "")
        full = os.path.join(HERE, rel)
        if not os.path.isfile(full):
            print("MISSING  %s" % rel)
            bad += 1
            continue
        checked += 1
        size = os.path.getsize(full)
        total_bytes += size
        if size != e.get("bytes"):
            print("BYTES    %s  清单=%s 实测=%d" % (rel, e.get("bytes"), size))
            bad += 1
        if sha256_of(full) != e.get("sha256"):
            print("SHA      %s  不符" % rel)
            bad += 1

    listed = {e.get("path", "") for e in entries}
    extra = [p for p in walk(HERE) if p not in listed and p not in SKIP_FILES]
    for p in extra:
        print("EXTRA    %s" % p)
        bad += 1

    print("checked=%d bad=%d extra=%d bytes=%d manifest_count=%d manifest_bytes=%s"
          % (checked, bad, len(extra), total_bytes, len(entries), manifest.get("total_bytes")))
    if manifest.get("count") != len(entries) or manifest.get("total_bytes") != total_bytes:
        print("MANIFEST 字段与清单不一致")
        return 1
    print("RESULT: %s" % ("OK" if bad == 0 else "MISMATCH"))
    return 0 if bad == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
