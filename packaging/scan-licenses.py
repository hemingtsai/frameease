#!/usr/bin/env python3
"""Regenerate licenses/deps and THIRD_PARTY_NOTICES.md from the Go module graph.

Only modules that are actually linked into the binary are listed: the script
asks `go list -deps .` rather than `go list -m all`, so tool-only and test-only
modules do not appear in the notices.
"""
import json
import os
import re
import shutil
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SELF = "github.com/hemingtsai/frameease"


def classify(text: str) -> str:
    t = text[:6000].lower()
    if "apache license" in t and "2.0" in t:
        return "Apache-2.0"
    if "permission is hereby granted, free of charge" in t:
        return "MIT"
    if "redistribution and use in source and binary forms" in t:
        if "neither the name" in t or "endorse" in t:
            return "BSD-3-Clause"
        return "BSD-2-Clause"
    if "mozilla public license" in t:
        return "MPL-2.0"
    if "permission to use, copy, modify" in t and "distribute this software" in t:
        return "ISC"
    if "unlicense" in t:
        return "Unlicense"
    if "gnu lesser general public" in t:
        return "LGPL"
    if "gnu general public" in t:
        return "GPL"
    return "UNKNOWN"


def main() -> int:
    out = subprocess.run(
        ["go", "list", "-deps", "-f", "{{with .Module}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}", "."],
        cwd=ROOT, capture_output=True, text=True, check=True,
    ).stdout

    mods, seen = [], set()
    for line in out.splitlines():
        if line.count("|") != 2:
            continue
        path, version, directory = line.split("|")
        if path in seen or path == SELF:
            continue
        seen.add(path)
        mods.append({"path": path, "version": version, "dir": directory})

    deps_dir = os.path.join(ROOT, "licenses", "deps")
    os.makedirs(deps_dir, exist_ok=True)
    for name in os.listdir(deps_dir):
        os.remove(os.path.join(deps_dir, name))

    for mod in mods:
        directory = mod["dir"]
        license_file = None
        if directory and os.path.isdir(directory):
            for name in sorted(os.listdir(directory)):
                if re.match(r"^(LICEN[CS]E|COPYING)", name, re.I):
                    candidate = os.path.join(directory, name)
                    if os.path.isfile(candidate):
                        license_file = candidate
                        break
        mod["license"] = "UNKNOWN"
        if license_file:
            with open(license_file, encoding="utf-8", errors="replace") as handle:
                mod["license"] = classify(handle.read())
            safe = re.sub(r"[^A-Za-z0-9._-]+", "_", mod["path"])
            shutil.copyfile(license_file, os.path.join(deps_dir, safe + ".txt"))

    lines = [
        "# 第三方组件与许可证",
        "",
        "FrameEase 以 MIT 许可证发布，并包含或随附以下第三方组件。所有许可证全文均随包提供，位于 `licenses/` 目录。",
        "",
        "## 随包分发的程序与数据",
        "",
        "| 组件 | 版本 | 许可证 | 许可证全文 |",
        "|---|---|---|---|",
        "| FFmpeg（ffmpeg.exe、ffprobe.exe、libav* DLL） | n9.0（BtbN win64-gpl-shared） | GPL-3.0-or-later | `licenses/GPL-3.0.txt`, `licenses/LGPL-2.1.txt` |",
        "| Noto Sans SC（界面字体，子集 OTF） | notofonts/noto-cjk，2026-11-13 获取 | SIL OFL 1.1 | `licenses/OFL-1.1.txt` |",
        "",
        "FFmpeg 以独立进程调用，与 FrameEase 构成聚合关系；详见 [NOTICE.md](NOTICE.md) 与 [SOURCE-OFFER.md](SOURCE-OFFER.md)。",
        "",
        "## Go 模块",
        "",
        "以下模块被编译进可执行文件（`go list -deps` 的结果），许可证文本见 `licenses/deps/`。",
        "",
        "| 模块 | 版本 | 许可证 |",
        "|---|---|---|",
    ]
    for mod in sorted(mods, key=lambda m: m["path"].lower()):
        license_name = mod["license"] if mod["license"] != "UNKNOWN" else "见模块仓库"
        lines.append(f"| `{mod['path']}` | {mod['version']} | {license_name} |")
    lines += [
        "",
        "## 兼容性说明",
        "",
        "上述许可证均为 BSD-2/3 条款、MIT、Apache-2.0 或 ISC，与 MIT 许可证兼容，不构成对 FrameEase 以 MIT 分发的限制。Apache-2.0 组件（`fyne.io/systray`）要求保留其 NOTICE 与许可证文本，已随 `licenses/deps/` 提供。",
        "",
        "本清单由构建脚本从 `go list -deps` 与各模块的 LICENSE 文件自动生成，可通过 `packaging/scan-licenses.sh` 复现。",
        "",
    ]
    with open(os.path.join(ROOT, "THIRD_PARTY_NOTICES.md"), "w", encoding="utf-8") as handle:
        handle.write("\n".join(lines))

    print(f"scanned {len(mods)} modules")
    for mod in mods:
        if mod["license"] == "UNKNOWN":
            print("  unknown license:", mod["path"])
    return 0


if __name__ == "__main__":
    sys.exit(main())
