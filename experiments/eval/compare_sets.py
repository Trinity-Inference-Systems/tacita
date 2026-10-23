"""Build the subset manifests compare_models.sh decodes:

- fleurs-sub.json: every third FLEURS utterance (for slow models).
- ami-sub.json: 1000 AMI close-talk utterances drawn with seed 0 (for slow models).
- meetings-sdm.json: the six far-field AMI meetings with word references
  joined in time order, for the production transcript stream.

usage: python3 experiments/eval/compare_sets.py
"""
import json
import random
from pathlib import Path

out = Path("data/english-bench/compare")
out.mkdir(parents=True, exist_ok=True)

fleurs = json.load(open("data/dictation-bench/utt/manifest.json"))
json.dump(fleurs[::3], open(out / "fleurs-sub.json", "w"))

ami = json.load(open("data/english-bench/open-asr/ami-wav/manifest.json"))
random.seed(0)
json.dump(sorted(random.sample(ami, 1000), key=lambda m: m["wav"]), open(out / "ami-sub.json", "w"))

meetings = []
for m in json.load(open("data/meeting-bench/meetings/manifest.json")):
    name = Path(m["wav"]).name.split(".")[0]
    ref = json.load(open(f"data/meeting-bench/meetings/{name}.ref.json"))
    meetings.append({"wav": m["wav"], "reference": " ".join(r["text"] for r in ref)})
json.dump(meetings, open(out / "meetings-sdm.json", "w"))
