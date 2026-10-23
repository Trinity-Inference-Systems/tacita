# /// script
# requires-python = ">=3.11"
# dependencies = ["pyarrow", "numpy", "soundfile"]
# ///
"""Extract FLEURS en_us test utterances to 16 kHz mono WAVs plus a manifest."""
import io
import json
import sys
from pathlib import Path

import numpy as np
import pyarrow.parquet as pq
import soundfile as sf

src = Path("data/english-bench/source/parquet-data/en_us/test-00000-of-00001.parquet")
out = Path(sys.argv[1] if len(sys.argv) > 1 else "data/dictation-bench/utt")
out.mkdir(parents=True, exist_ok=True)
rows = pq.read_table(src).to_pylist()
manifest = []
for i, r in enumerate(rows):
    a, rate = sf.read(io.BytesIO(r["audio"]["bytes"]), dtype="float32")
    if a.ndim > 1:
        a = a.mean(axis=1)
    assert rate == 16000, rate
    path = out / f"fleurs-{i:04d}.wav"
    sf.write(path, a, 16000, subtype="PCM_16")
    manifest.append({"wav": str(path), "id": r["id"], "gender": r["gender"],
                     "raw": r["raw_transcription"], "norm": r["transcription"],
                     "seconds": round(len(a) / 16000, 3)})
(out / "manifest.json").write_text(json.dumps(manifest, indent=1))
print(len(manifest), "utterances,", round(sum(m["seconds"] for m in manifest) / 3600, 2), "hours")
