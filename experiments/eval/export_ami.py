# /// script
# requires-python = ">=3.11"
# dependencies = ["pyarrow", "numpy", "soundfile"]
# ///
"""Export AMI SDM test meetings (diarizers-community/ami) to WAV + reference segments."""
import io
import json
from pathlib import Path

import numpy as np
import pyarrow.parquet as pq
import soundfile as sf

src = Path("data/meeting-bench/ami/sdm/test-00000-of-00003.parquet")
out = Path("data/meeting-bench/meetings")
out.mkdir(parents=True, exist_ok=True)
f = pq.ParquetFile(src)
manifest = []
for batch in f.iter_batches(batch_size=1):
    r = {k: batch.column(k)[0].as_py() for k in batch.column_names}
    a, rate = sf.read(io.BytesIO(r["audio"]["bytes"]), dtype="float32")
    if a.ndim > 1:
        a = a.mean(axis=1)
    assert rate == 16000, rate
    name = Path(r["audio"]["path"]).stem
    wav = out / f"{name}.wav"
    sf.write(wav, a, 16000, subtype="PCM_16")
    segs = [{"start": s, "end": e, "speaker": spk}
            for s, e, spk in zip(r["timestamps_start"], r["timestamps_end"], r["speakers"])]
    manifest.append({"wav": str(wav), "segments": segs, "seconds": len(a) / 16000})
    print(name, round(len(a) / 16000), "s", len(segs), "segments")
(out / "manifest.json").write_text(json.dumps(manifest))
