#!/usr/bin/env bash
# Boundary experiments of experiments/results/boundary: silence padding,
# cut placement and seam dedupe in transcript.Stream, each against the
# shipped code, on the 24 dictations (stream, SPEED=0, with a repeat of the
# shipped stream as a run-to-run control), 1000 short AMI headset clips
# (oracle and stream) and the first 200 FLEURS utterances (stream). Needs
# the variant flags: apply experiments/results/boundary/boundary.patch to a
# worktree and build asrlab there. Runs one decode job at a time through
# data/bench-run (the machine-wide job slots), most informative first.
# Finished runs are skipped, so the script can be restarted.
#
#   go build -o bin/asrlab ./experiments/asrlab   # in the patched tree
#   ASRLAB=/path/to/bin/asrlab experiments/boundary/run.sh
set -euo pipefail
A=${ASRLAB:?build asrlab from the patched tree and set ASRLAB}
R=${OUT:-experiments/results/boundary}
mkdir -p "$R"
declare -A SET=([dict]=data/dictation-bench/dict/manifest.json [fleurs]=data/dictation-bench/utt/manifest.json
    [ami]=data/english-bench/compare/ami-sub.json)

run() { # name mode manifest count [asrlab flags...]
    local name=$1 mode=$2 manifest=$3 count=$4
    shift 4
    [[ -e $R/$name.txt ]] && return
    local args=(-mode "$mode" -count "$count" -hyp "$R/$name.jsonl" "$@" "$manifest")
    [[ $mode == stream ]] && args+=(0,0,0,0,0)
    {
        echo "# $(date -Is) load $(cut -d' ' -f1-3 /proc/loadavg)"
        echo "# NORM=prod SPEED=0 asrlab ${args[*]}"
        NORM=prod SPEED=0 data/bench-run "$A" "${args[@]}"
        echo "# done, load $(cut -d' ' -f1-3 /proc/loadavg)"
    } >"$R/$name.tmp" 2>&1
    gzip -f "$R/$name.jsonl"
    mv "$R/$name.tmp" "$R/$name.txt"
}

declare -A VAR=([base]="" [repeat]="" [pad02]="-pad 0.2" [pad05]="-pad 0.5" [padto15]="-padto 1.5"
    [pad02n]="-pad 0.2 -padnoise" [padto15n]="-padto 1.5 -padnoise"
    [cut1]="-cut 1" [cut2]="-cut 2" [snap]="-snapctx" [dedupe03]="-dedupe 0.3")
for v in base repeat dedupe03 pad02 cut1 padto15 snap pad02n; do
    # shellcheck disable=SC2086
    run "stream-dict-$v" stream "${SET[dict]}" 0 ${VAR[$v]}
done
# Short clips: padding is the only variant that can act on one window.
for v in base pad02 padto15 pad05 pad02n padto15n; do
    # shellcheck disable=SC2086
    run "oracle-ami-$v" oracle "${SET[ami]}" 0 ${VAR[$v]}
done
for v in base pad02 pad02n; do
    # shellcheck disable=SC2086
    run "stream-ami-$v" stream "${SET[ami]}" 0 ${VAR[$v]}
done
for v in base cut1 pad02n; do
    # shellcheck disable=SC2086
    run "stream-fleurs-$v" stream "${SET[fleurs]}" 200 ${VAR[$v]}
done
run stream-dict-cut2 stream "${SET[dict]}" 0 -cut 2

W="uv run --script experiments/eval/wer_normalized.py"
{
    for set in dict fleurs ami; do
        for kind in stream oracle; do
            [[ -e $R/$kind-$set-base.jsonl.gz ]] || continue
            for v in repeat pad02 pad05 padto15 pad02n padto15n cut1 cut2 snap dedupe03; do
                [[ -e $R/$kind-$set-$v.jsonl.gz ]] || continue
                block=()
                [[ $set == dict ]] && block=(--block 'dict-(\d+)')
                [[ $set == ami ]] && block=(--block 'AMI_(\w+?)_')
                $W "${block[@]}" --gate 0.5,0.1 "$R/$kind-$set-base.jsonl.gz" "$R/$kind-$set-$v.jsonl.gz" || true
            done
        done
    done
} >"$R/scores.tmp"
mv "$R/scores.tmp" "$R/scores.txt"
uv run --script experiments/eval/metrics.py "$R"/*.jsonl.gz >"$R/metrics.txt"
uv run --script experiments/boundary/seams.py "$R"/stream-dict-*.jsonl.gz "$R"/stream-fleurs-*.jsonl.gz >"$R/seams.txt"
