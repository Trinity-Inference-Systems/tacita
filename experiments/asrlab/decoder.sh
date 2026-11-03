#!/usr/bin/env bash
# Greedy-decoder experiments of experiments/results/decoder: blank penalty
# 0 / 0.25 / 0.5 / 0.75 on the 24 dictations (production stream, each
# decode awaited), the 647 FLEURS sentences and 1,000 AMI headset
# utterances (one pass each), and the oracle hypotheses with token
# log-probabilities that confidence.py scores. Accuracy only: each run
# takes one data/bench-run slot. Finished runs are skipped, so the script
# can be restarted.
#
#   go build -o /tmp/asrlab ./experiments/asrlab && experiments/asrlab/decoder.sh
set -euo pipefail
A=${ASRLAB:-/tmp/asrlab}
R=experiments/results/decoder
DICT=data/dictation-bench/dict/manifest.json
FLEURS=data/dictation-bench/utt/manifest.json
AMI=data/english-bench/compare/ami-sub.json
mkdir -p "$R"

run() { # name asrlab-flags...
    local name=$1
    shift
    [[ -e $R/$name.txt ]] && return
    echo "$name"
    {
        echo "# $(date -Is) load $(cut -d' ' -f1-3 /proc/loadavg)"
        echo "# NORM=prod SPEED=0 asrlab $*"
        NORM=prod SPEED=0 data/bench-run "$A" -hyp "$R/$name.jsonl" "$@"
        echo "# done, load $(cut -d' ' -f1-3 /proc/loadavg)"
    } >"$R/$name.tmp" 2>&1
    gzip -f "$R/$name.jsonl"
    mv "$R/$name.tmp" "$R/$name.txt"
}

for p in 0 0.25 0.5 0.75; do
    run "blank$p-dict-stream" -mode stream -blank "$p" "$DICT" 0,0,0,0,0
    run "blank$p-fleurs-oracle" -mode oracle -count 0 -blank "$p" "$FLEURS"
    run "blank$p-ami-oracle" -mode oracle -count 0 -blank "$p" "$AMI"
done
# Whole-dictation decodes for confidence.py (FLEURS reuses blank0).
run dict-oracle -mode oracle -count 0 "$DICT"

W="uv run --script experiments/eval/wer_normalized.py"
if [[ ! -e $R/blank-scores.txt ]]; then
    {
        for set in dict-stream fleurs-oracle; do
            for p in 0.25 0.5 0.75; do
                $W "$R/blank0-$set.jsonl.gz" "$R/blank$p-$set.jsonl.gz"
            done
        done
        # AMI utterances cluster by meeting: resample whole meetings.
        for p in 0.25 0.5 0.75; do
            $W --block 'AMI_([^_]+)_' "$R/blank0-ami-oracle.jsonl.gz" "$R/blank$p-ami-oracle.jsonl.gz"
        done
    } >"$R/blank-scores.tmp"
    mv "$R/blank-scores.tmp" "$R/blank-scores.txt"
fi
if [[ ! -e $R/confidence.txt ]]; then
    uv run --script experiments/asrlab/confidence.py "$R/dict-oracle.jsonl.gz" "$R/blank0-fleurs-oracle.jsonl.gz" >"$R/confidence.tmp"
    mv "$R/confidence.tmp" "$R/confidence.txt"
fi
