# /// script
# requires-python = ">=3.11"
# dependencies = ["numpy", "soundfile"]
# ///
"""Cut 2-minute excerpts from the AMI meetings to mimic collaborative drafts."""
import json
from pathlib import Path

import soundfile as sf

src = json.load(open("data/meeting-bench/meetings/manifest.json"))
out = Path("data/meeting-bench/excerpts")
out.mkdir(parents=True, exist_ok=True)
items = []
for m in src:
    a, rate = sf.read(m["wav"], dtype="float32")
    for start in (300, 900):
        end = start + 120
        segs = [{"start": max(s["start"], start) - start, "end": min(s["end"], end) - start, "speaker": s["speaker"]}
                for s in m["segments"] if s["end"] > start and s["start"] < end]
        speakers = {s["speaker"] for s in segs}
        if len(speakers) < 2:
            continue
        wav = out / f"{Path(m['wav']).stem}-{start}.wav"
        sf.write(wav, a[start * rate:end * rate], rate, subtype="PCM_16")
        items.append({"wav": str(wav), "segments": segs, "seconds": 120.0})
        print(wav, len(speakers), "speakers")
json.dump(items, open(out / "manifest.json", "w"))
