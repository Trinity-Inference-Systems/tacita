# /// script
# requires-python = ">=3.11,<3.14"
# dependencies = ["sherpa-onnx==1.13.8", "wetext==0.2.1", "soundfile==0.13.1", "numpy"]
# ///
"""Does wetext's English ITN load as a sherpa-onnx rule FST, and does it give the same text
as applying it to the recognizer's output afterwards?

Decodes the FLEURS utterances whose raw reference contains a digit with the installed
Parakeet Unified int8 model (greedy, as dictatr), once plain and once with
rule_fsts="<wetext en/itn tagger.fst>,<verbalizer.fst>", and compares the ITN output with
wetext.Normalizer(lang="en", operator="itn") applied to the plain output.
Writes one JSON line per utterance (wav, ref = raw reference, hyp = plain, itn = rule_fsts
output, post = wetext on the plain output), prints how many rule_fsts outputs are empty or
equal wetext's, then shows at text level why: the tagger -> verbalizer chain without wetext's
token reordering in between.

Run from the repository root through the machine's decode queue:
  data/bench-run uv run --script experiments/formatting/sherpa_rule_fsts.py OUT.jsonl
"""
import json
import os
import re
import sys
import time
from importlib import resources

import sherpa_onnx
import soundfile as sf
from wetext import Normalizer

MODEL = os.path.expanduser(
    "~/.local/share/dictatr/models/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming")
FSTS = resources.files("wetext") / "fsts" / "en" / "itn"


def recognizer(rule_fsts):
    return sherpa_onnx.OfflineRecognizer.from_transducer(
        encoder=f"{MODEL}/encoder.int8.onnx", decoder=f"{MODEL}/decoder.int8.onnx",
        joiner=f"{MODEL}/joiner.int8.onnx", tokens=f"{MODEL}/tokens.txt",
        model_type="nemo_transducer", decoding_method="greedy_search", num_threads=4,
        rule_fsts=rule_fsts)


def decode(rec, path):
    audio, rate = sf.read(path, dtype="float32", always_2d=True)
    s = rec.create_stream()
    s.accept_waveform(rate, audio[:, 0])
    rec.decode_stream(s)
    return s.result.text.strip()


def diagnose():
    """Why the chain fails: kaldifst (the FST runtime sherpa-onnx uses for rule_fsts) on the
    tagger, then the verbalizer, with and without wetext's TokenParser.reorder in between."""
    import kaldifst
    from wetext.token_parser import TokenParser
    tag = kaldifst.TextNormalizer(str(FSTS / "tagger.fst"))
    verb = kaldifst.TextNormalizer(str(FSTS / "verbalizer.fst"))
    for s in ["roughly ten thousand years ago.", "in eighteen eighty nine"]:
        t = tag(s)
        r = TokenParser("en", "itn").reorder(t.strip())
        print(f"{s!r}\n  tagger: {t!r}\n  verbalizer(tagger): {verb(t)!r}\n"
              f"  reorder: {r!r}\n  verbalizer(reorder): {verb(r)!r}", file=sys.stderr)


def main():
    out = sys.argv[1]
    items = [m for m in json.load(open("data/dictation-bench/utt/manifest.json")) if re.search(r"\d", m["raw"])]
    t = time.time()
    plain = recognizer("")
    itn = recognizer(f"{FSTS / 'tagger.fst'},{FSTS / 'verbalizer.fst'}")
    print(f"loaded both recognizers in {time.time() - t:.1f}s", file=sys.stderr)
    norm = Normalizer(lang="en", operator="itn")
    same = empty = 0
    with open(out, "w") as f:
        for m in items:
            hyp = decode(plain, m["wav"])
            row = {"wav": m["wav"], "ref": m["raw"], "hyp": hyp, "itn": decode(itn, m["wav"]),
                   "post": norm.normalize(hyp)}
            same += row["itn"] == row["post"]
            empty += row["itn"] == ""
            f.write(json.dumps(row) + "\n")
    print(f"{len(items)} utterances; rule_fsts output empty: {empty}; "
          f"== wetext on plain output: {same}", file=sys.stderr)
    diagnose()


main()
