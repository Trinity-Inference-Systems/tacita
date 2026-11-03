"""Shared loaders and scorers for experiments/formatting (imported by the uv scripts there).

Every set is a list of {"wav", "ref", "hyp"} rows whose "ref" is the cased, punctuated
reference, so PC-WER is meaningful:
  fleurs  647 FLEURS utterances, one-pass Parakeet Unified int8 (sherpa-onnx), raw FLEURS text
  dict    24 read dictations, production stream (transcript.Stream), reference = raw FLEURS
          text of the dictation's source utterances joined with spaces
  ami     12,643 AMI headset clips, one pass Parakeet Unified int8, cased AMI reference
"""
import gzip
import json
import re

from kaldialign import edit_distance
from whisper_normalizer.english import EnglishTextNormalizer

FILES = {
    "fleurs": "experiments/results/gpu/oracle-fleurs-sherpa-unified.jsonl.gz",
    "dict": "experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz",
    "ami": "experiments/results/models/ami-ihm-unified.jsonl.gz",
}
whisper = EnglishTextNormalizer()


def plain(s):
    return " ".join(re.sub(r"[^\w' ]+", " ", s.lower().replace("-", " ")).split())


def pc(s):
    return " ".join(re.findall(r"[\w']+|[^\w\s]", s))


NORMS = {"pc": (pc, False), "plain": (plain, True), "whisper": (whisper, True)}


def read(path):
    with (gzip.open if path.endswith(".gz") else open)(path, "rt") as f:
        return [json.loads(line) for line in f]


def load(name):
    rows = read(FILES[name])
    if name == "ami":
        return [{"wav": r["wav"], "ref": r["ref"], "hyp": r["hyp"]} for r in rows]
    utt = json.load(open("data/dictation-bench/utt/manifest.json"))
    by_wav = {m["wav"]: m for m in utt}
    if name == "fleurs":
        return [{"wav": r["wav"], "ref": by_wav[r["wav"]]["raw"], "hyp": r["hyp"]} for r in rows]
    src = {m["wav"]: m["sources"] for m in json.load(open("data/dictation-bench/dict/manifest.json"))}
    out = []
    for r in rows:
        parts = [by_wav["data/dictation-bench/utt/" + s] for s in src[r["wav"]]]
        if " ".join(p["norm"] for p in parts) != r["ref"]:
            raise SystemExit(f"{r['wav']}: joined source text does not match the dictation reference")
        out.append({"wav": r["wav"], "ref": " ".join(p["raw"] for p in parts), "hyp": r["hyp"]})
    return out


def errors(ref, hyp, norm):
    f, merge = NORMS[norm]
    d = edit_distance(tuple(f(ref).split()), tuple(f(hyp).split()), merge_compounds=merge)
    return d["sub"] + d["del"] + d["ins"], d["ref_len"]


def wer(rows, norm, key="hyp"):
    e = n = 0
    for r in rows:
        a, b = errors(r["ref"], r[key], norm)
        e, n = e + a, n + b
    return 100 * e / max(n, 1), e, n


def write(path, rows, key):
    data = "".join(json.dumps({"wav": r["wav"], "ref": r["ref"], "hyp": r[key]}) + "\n" for r in rows)
    with open(path, "wb") as raw, gzip.GzipFile(filename="", fileobj=raw, mode="wb", mtime=0) as f:
        f.write(data.encode())
