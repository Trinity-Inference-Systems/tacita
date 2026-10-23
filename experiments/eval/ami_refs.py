# /// script
# requires-python = ">=3.11"
# dependencies = ["pyarrow"]
# ///
"""Write <meeting>.ref.json word references for meeting_wer.py from the
edinburghcstr/ami SDM test shards in data/meeting-bench/ami-text/sdm.

usage: uv run --script experiments/eval/ami_refs.py EN2002b [MEETING ...]
"""
import json
import sys
from pathlib import Path

import pyarrow.parquet as pq

src = Path("data/meeting-bench/ami-text/sdm")
out = Path("data/meeting-bench/meetings")
want = set(sys.argv[1:])
rows = []
for shard in sorted(src.glob("test-*.parquet")):
    table = pq.read_table(shard, columns=["meeting_id", "begin_time", "end_time", "text", "speaker_id"])
    rows += [r for r in table.to_pylist() if r["meeting_id"] in want]
for meeting in sorted(want):
    segs = sorted((r for r in rows if r["meeting_id"] == meeting), key=lambda r: r["begin_time"])
    ref = [{"start": r["begin_time"], "end": r["end_time"], "text": r["text"], "speaker": r["speaker_id"]} for r in segs]
    (out / f"{meeting}.ref.json").write_text(json.dumps(ref))
    print(meeting, len(ref), "segments,", sum(len(r["text"].split()) for r in ref), "words")
