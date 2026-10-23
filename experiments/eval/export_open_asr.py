# /// script
# requires-python = ">=3.11"
# dependencies = ["pyarrow", "numpy", "soundfile"]
# ///
"""Export one Open ASR Leaderboard test set (hf-audio/open-asr-leaderboard)
to 16 kHz WAVs plus a manifest that asrlab's oracle mode reads. With a
sample size, a seeded random sample of the utterances is exported instead
(the shards are sorted by length, so a prefix would not be representative).

usage: uv run --script experiments/eval/export_open_asr.py ami
       uv run --script experiments/eval/export_open_asr.py gigaspeech_cleaned 1500
"""
import io
import json
import random
import sys
from pathlib import Path

import pyarrow.parquet as pq
import soundfile as sf

name = sys.argv[1]
sample = int(sys.argv[2]) if len(sys.argv) > 2 else 0
src = Path("data/english-bench/open-asr") / name
out = Path("data/english-bench/open-asr") / f"{name}-wav"
out.mkdir(parents=True, exist_ok=True)
shards = sorted(src.glob("*.parquet"))
ids = [i for s in shards for i in pq.read_table(s, columns=["id"]).column("id").to_pylist()]
keep = set(random.Random(0).sample(ids, sample)) if sample else set(ids)
manifest = []
for shard in shards:
    for batch in pq.ParquetFile(shard).iter_batches(batch_size=256):
        for r in batch.to_pylist():
            if r["id"] not in keep:
                continue
            a, rate = sf.read(io.BytesIO(r["audio"]["bytes"]), dtype="float32")
            if a.ndim > 1:
                a = a.mean(axis=1)
            assert rate == 16000, rate
            wav = out / f"{r['id']}.wav"
            sf.write(wav, a, 16000, subtype="PCM_16")
            manifest.append({"wav": str(wav), "reference": r["text"], "seconds": round(len(a) / 16000, 3)})
manifest.sort(key=lambda m: m["wav"])
(out / "manifest.json").write_text(json.dumps(manifest))
print(len(manifest), "utterances,", round(sum(m["seconds"] for m in manifest) / 3600, 2), "hours")
