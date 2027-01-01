#!/usr/bin/env python3
"""Fail if Traditional Chinese docs contain Simplified-only characters."""

from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[1]
# Simplified forms that are not used as the standard Traditional glyph.
SIMPLIFIED = set(
    "国这为与后发经对会说时过还没从个么样点无关门问间现电长东车见页风飞马鸟鱼龙华语图书产业务员动机场报纸网络软设开测试验证数据库进线异并环变连断启运编译构删创询详户码权认隐签监败态绪绘画输单标简体请误应响复获确护层级类组织统续纪记录显视觉览读写档夹径执备释"
)

SKIP_PARTS = {".git", "node_modules", ".next", "target"}


def iter_docs():
    for path in ROOT.rglob("*"):
        if any(part in SKIP_PARTS for part in path.parts):
            continue
        if path.suffix.lower() not in {".md", ".json"}:
            continue
        if "zh-TW" in path.name:
            yield path


def main() -> int:
    failed = False
    for path in iter_docs():
        text = path.read_text(encoding="utf-8")
        hits = sorted({ch for ch in text if ch in SIMPLIFIED})
        if hits:
            failed = True
            print(f"{path.relative_to(ROOT)}: {''.join(hits)}")
    if failed:
        return 1
    print("zh-TW scan clean")
    return 0


if __name__ == "__main__":
    sys.exit(main())
