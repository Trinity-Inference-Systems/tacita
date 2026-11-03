#!/usr/bin/env python3
"""Tables for experiments/results/capture from the evaldaemon outputs.

usage: python3 experiments/results/capture/summarize.py [PREFIX ...]

PREFIX selects runs by file name (default: fast-press fast-release press release).
For release runs the added latency is paired per item against the run with
no tail at the same release offset.
"""
import gzip
import json
import re
import sys
from pathlib import Path

here = Path(__file__).parent


def load(path):
    with gzip.open(path, "rt") as f:
        return [json.loads(line) for line in f]


def pct(xs, p):
    if not xs:
        return float("nan")
    s = sorted(xs)
    return s[min(len(s) - 1, len(s) * p // 100)]


def row(name, items):
    words = sum(r["words"] for r in items)
    errs = sum(r["errors"] for r in items)
    n2 = sum(r.get("edge_n", 0) for r in items)
    first = sum(r.get("first_hit", 0) for r in items)
    last = sum(r.get("last_hit", 0) for r in items)
    lost = sum(not r["pasted"] for r in items)
    lat = [r["latency"] for r in items if r["pasted"]]
    return (f"| {name} | {len(items)} | {100 * errs / words:.2f}% ({errs}/{words}) | "
            f"{100 * first / n2:.1f}% ({first}/{n2}) | {100 * last / n2:.1f}% ({last}/{n2}) | {lost} | "
            f"{pct(lat, 50):.2f} / {pct(lat, 90):.2f} |")


def main():
    prefixes = sys.argv[1:] or ["fast-press", "fast-release", "press", "release"]
    for prefix in prefixes:
        runs = {p.name[: -len(".jsonl.gz")]: load(p) for p in sorted(here.glob(f"{prefix}-*.jsonl.gz"))}
        if not runs:
            continue
        print(f"\n{prefix}\n")
        print("| Run | Items | WER | First two words | Last two words | Nothing pasted | Latency p50 / p90 (s) |")
        print("| --- | --- | --- | --- | --- | --- | --- |")
        for name, items in runs.items():
            print(row(name, items))
        if not any(re.search(r"-rt[\d.]+-ro", name) for name in runs):
            continue
        print("\nAdded release-to-text latency against no tail at the same release offset (paired per item):\n")
        print("| Run | Pairs | Added p50 (s) | Added p90 (s) |")
        print("| --- | --- | --- | --- |")
        pooled = {}
        for name, items in runs.items():
            m = re.match(rf"{prefix}-rt([\d.]+)-ro(.+)$", name)
            if not m or float(m.group(1)) == 0:
                continue
            base = runs.get(f"{prefix}-rt0-ro{m.group(2)}")
            if base is None:
                continue
            by = {r["wav"]: r for r in base}
            d = [r["latency"] - by[r["wav"]]["latency"] for r in items
                 if r["pasted"] and r["wav"] in by and by[r["wav"]]["pasted"]]
            pooled.setdefault(m.group(1), []).extend(d)
            print(f"| {name} | {len(d)} | {pct(d, 50):+.2f} | {pct(d, 90):+.2f} |")
        for tail, d in pooled.items():
            print(f"| tail {tail}, all offsets | {len(d)} | {pct(d, 50):+.2f} | {pct(d, 90):+.2f} |")


main()
