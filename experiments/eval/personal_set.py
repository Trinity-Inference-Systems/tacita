# /// script
# requires-python = ">=3.11"
# ///
"""Manage the personal test set that dictatr saves with dictation.save_audio.

The set is a directory holding audio/<id>.wav and testset.jsonl, one JSON
object per line with id, wav (relative to the directory), created, seconds,
mode, final, alternate, pasted, reference and reviewed.

usage: uv run --script experiments/eval/personal_set.py [--dir DIR] COMMAND
  stats              counts, audio hours, reviewed items, how often the pasted
                     text differs from the recognizer's
  review [OUT.tsv]   write the items without a reviewed reference to a TSV
                     (default DIR/review.tsv): id, seconds, final, reference;
                     reference is prefilled with the pasted text, edit it to
                     what was actually said (leave "-" to drop the item)
  apply [IN.tsv]     read the edited TSV back into testset.jsonl and mark those
                     items reviewed ("-" marks reviewed with no reference,
                     which manifest skips); the old index is kept as .bak
  manifest OUT.json  asrlab manifest of reviewed items: absolute wav path and
                     reference

DIR defaults to $XDG_DATA_HOME/dictatr/testset (dictation.testset_dir).
"""
import csv
import json
import os
import sys
from pathlib import Path

SKIP = "-"


def default_dir():
    data = os.environ.get("XDG_DATA_HOME") or Path.home() / ".local/share"
    return Path(data) / "dictatr/testset"


def load(d):
    with open(d / "testset.jsonl") as f:
        return [json.loads(line) for line in f if line.strip()]


def flat(s):
    return " ".join((s or "").split())


def stats(d, items):
    reviewed = [x for x in items if x.get("reviewed")]
    usable = [x for x in reviewed if x.get("reference")]
    edited = sum(flat(x.get("pasted")) != flat(x.get("final")) for x in items)
    missing = sum(not (d / x["wav"]).exists() for x in items)
    modes = {}
    for x in items:
        modes[x.get("mode", "")] = modes.get(x.get("mode", ""), 0) + 1
    print(f"{d}: {len(items)} items, {sum(x.get('seconds', 0) for x in items) / 3600:.2f} h audio, "
          f"modes {modes}")
    print(f"  reviewed {len(reviewed)} ({len(usable)} with a reference, "
          f"{sum(x.get('seconds', 0) for x in usable) / 60:.1f} min), to review {len(items) - len(reviewed)}")
    print(f"  pasted differs from final in {edited}; missing wav files {missing}")


def review(d, items, out):
    todo = [x for x in items if not x.get("reviewed")]
    with open(out, "w", newline="") as f:
        w = csv.writer(f, delimiter="\t", lineterminator="\n")
        w.writerow(["id", "seconds", "final", "reference"])
        for x in todo:
            w.writerow([x["id"], f"{x.get('seconds', 0):.1f}", flat(x.get("final")),
                        flat(x.get("reference")) or flat(x.get("pasted"))])
    print(f"wrote {len(todo)} items to {out}; edit the reference column, then run apply")


def apply(d, items, src):
    with open(src, newline="") as f:
        edits = {r["id"]: r["reference"] for r in csv.DictReader(f, delimiter="\t")}
    n = 0
    for x in items:
        if x["id"] in edits:
            ref = flat(edits.pop(x["id"]))
            x["reference"] = "" if ref == SKIP else ref
            x["reviewed"] = True
            n += 1
    if edits:
        print(f"warning: {len(edits)} ids not in the set: {', '.join(sorted(edits)[:5])}")
    index = d / "testset.jsonl"
    index.replace(index.with_suffix(".jsonl.bak"))
    tmp = index.with_suffix(".tmp")
    with open(tmp, "w") as f:
        f.writelines(json.dumps(x, ensure_ascii=False) + "\n" for x in items)
    tmp.replace(index)
    print(f"marked {n} items reviewed in {index}")


def manifest(d, items, out):
    rows = [{"wav": str((d / x["wav"]).resolve()), "reference": x["reference"]}
            for x in items if x.get("reviewed") and x.get("reference")]
    with open(out, "w") as f:
        json.dump(rows, f, indent=1, ensure_ascii=False)
        f.write("\n")
    print(f"wrote {len(rows)} items to {out}")


args = sys.argv[1:]
d = default_dir()
if args[:1] == ["--dir"] and len(args) > 1:
    d, args = Path(args[1]), args[2:]
if not args or args[0] not in ("stats", "review", "apply", "manifest") or (args[0] == "manifest" and len(args) < 2):
    sys.exit(__doc__)
items = load(d)
cmd = args[0]
if cmd == "stats":
    stats(d, items)
elif cmd == "review":
    review(d, items, args[1] if len(args) > 1 else d / "review.tsv")
elif cmd == "apply":
    apply(d, items, args[1] if len(args) > 1 else d / "review.tsv")
else:
    manifest(d, items, args[1])
