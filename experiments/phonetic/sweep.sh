#!/usr/bin/env bash
# Threshold sweep for the phonetic known-word matcher on archived hypotheses
# (no decoding). For each setting it prints the oracle-vocabulary fixes and
# breaks on the 24 dictations and FLEURS, and every change the control
# vocabulary makes on sets where its terms never occur.
#
#   experiments/phonetic/sweep.sh [THRESHOLDS] [DICT_THRESHOLDS] [BASE] > OUT.txt
#
# THRESHOLDS apply to spans with a word outside CMUdict (dictionary-word
# spans off); then DICT_THRESHOLDS ("-" for none) to dictionary-word spans,
# with BASE as the first threshold. VARIANTS=N (default 2, as in the product)
# gives known words outside CMUdict N G2P pronunciations. Work files go to
# data/phonetic/sweep. experiments/results/phonetic/sweep.txt is
#
#   experiments/phonetic/sweep.sh 0.08,0.10,0.11,0.125,0.15,0.175,0.20,0.25,0.30 0.05,0.10,0.15 0.10
#   VARIANTS=1 experiments/phonetic/sweep.sh 0.10,0.125,0.15,0.20,0.25 -
set -euo pipefail
cd "$(dirname "$0")/../.."
thresholds=${1:-0.10,0.125,0.15,0.175,0.20,0.225,0.25,0.30}
dicts=${2:-0.05,0.10,0.15}
[[ $dicts == - ]] && dicts=""
base=${3:-0.10}
variants=${VARIANTS:-2}
work=data/phonetic/sweep
mkdir -p "$work"
go build -o "$work/phoneval" ./experiments/phonetic/phoneval

dict=experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz
fleurs=experiments/results/gpu/oracle-fleurs-sherpa-unified-norm.jsonl.gz
ami=experiments/results/models/ami-ihm-unified.jsonl.gz
giga=experiments/results/models/gigaspeech-unified.jsonl.gz
eval="uv run --quiet --script experiments/phonetic/eval.py"

[[ -f data/phonetic/oracle-dict.json ]] || $eval vocab data/phonetic/oracle-dict.json $dict
[[ -f data/phonetic/oracle-fleurs.json ]] || $eval vocab data/phonetic/oracle-fleurs.json $fleurs

run() { # threshold dict
    local t=$1 d=$2 tag="t$1-d$2-v$variants"
    printf '== threshold %s, dictionary-word spans %s, G2P variants %s\n' "$t" "$d" "$variants"
    for set in dict fleurs; do
        local src=${!set}
        "$work/phoneval" -threshold "$t" -dict "$d" -variants "$variants" -words "data/phonetic/oracle-$set.json" \
            -out "$work/oracle-$set-$tag.jsonl" -changes "$work/oracle-$set-$tag.tsv" "$src" >/dev/null
        printf 'oracle %-6s ' "$set"
        $eval score --vocab "data/phonetic/oracle-$set.json" "$src" "$work/oracle-$set-$tag.jsonl" 2>/dev/null |
            awk '/^items/ {printf "%s ", $0} /all/ {printf "| %s ", $0} END {print ""}'
    done
    for set in dict fleurs ami giga; do
        local src=${!set}
        "$work/phoneval" -threshold "$t" -dict "$d" -variants "$variants" -words experiments/phonetic/control-words.json \
            -changes "$work/control-$set-$tag.tsv" "$src" |
            sed -n "s/.*items \([0-9]*\) changes \([0-9]*\).*/control $set: \2 changes in \1 items/p"
    done
    tail -q -n +2 "$work"/control-*-"$tag".tsv | cut -f2-4 | sort | uniq -c | sort -rn | sed 's/^/    /'
}

IFS=, read -ra ts <<<"$thresholds"
for t in "${ts[@]}"; do run "$t" 0; done
IFS=, read -ra ds <<<"$dicts"
for d in "${ds[@]}"; do run "$base" "$d"; done
