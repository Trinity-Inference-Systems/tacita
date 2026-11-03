#!/usr/bin/env bash
# Reproduces experiments/results/capture: press and release offsets against
# audio.pre_roll and audio.release_tail, replayed through the real daemon.
# Run from the repository root. One condition runs at a time through
# data/bench-run (the shared job limiter); real-time runs take the machine
# to themselves (-x). Each summary's TOTAL line has the 1-minute load
# average before and after the run.
#   experiments/results/capture/run.sh [paced|unpaced|all]
set -euo pipefail
what=${1:-all}
out=experiments/results/capture
bin=/tmp/capture-evaldaemon
utt=data/dictation-bench/utt/manifest.json
lim=data/bench-run
[[ -x $lim ]] || lim=env # without the limiter, run directly

go build -p 4 -o "$bin" ./experiments/evaldaemon

# run [-x] NAME ARGS...: one condition; summary in NAME.txt, items in NAME.jsonl.gz.
run() {
	local x=()
	if [[ $1 == -x ]]; then
		x=(-x)
		shift
	fi
	[[ $lim == env ]] && x=()
	local name=$1
	shift
	# KEEP=1 skips conditions that already have results.
	[[ -n ${KEEP:-} && -s $out/$name.jsonl.gz ]] && return
	local tmp
	tmp=$(mktemp -d)
	"$lim" "${x[@]}" "$bin" -manifest "$utt" -gap 15 -log "$tmp/log" -out "$tmp/out.jsonl" "$@" >"$tmp/txt"
	{
		echo "# evaldaemon -manifest $utt -gap 15 $*"
		cat "$tmp/txt"
	} >"$out/$name.txt"
	gzip -9n <"$tmp/out.jsonl" >"$out/$name.jsonl.gz"
	rm -rf "$tmp"
}

# Real time, 20 utterances: accuracy and release-to-text latency.
paced() {
	for pr in 0.4 0.5; do
		for po in -0.1 -0.3; do
			run -x press-pr$pr-po$po -speed 1 -n 20 -pre-roll $pr -press-offset $po
		done
	done
	for rt in 0 0.1 0.2; do
		for ro in 0 -0.1 -0.2; do
			run -x release-rt$rt-ro$ro -speed 1 -n 20 -release-tail $rt -release-offset $ro
		done
	done
}

# A second real-time pass of no tail against 0.1 s, for the latency spread.
repeat() {
	for rt in 0 0.1; do
		for ro in 0 -0.1 -0.2; do
			run -x repeat-rt$rt-ro$ro -speed 1 -n 20 -release-tail $rt -release-offset $ro
		done
	done
}

# Unpaced (deterministic), 60 utterances: edge-word recall and WER only.
unpaced() {
	for pr in 0.4 0.5 0.6; do
		for po in 0 -0.1 -0.3 -0.5; do
			run fast-press-pr$pr-po$po -n 60 -pre-roll $pr -press-offset $po
		done
	done
	for rt in 0 0.1 0.2; do
		for ro in 0 -0.1 -0.2; do
			run fast-release-rt$rt-ro$ro -n 60 -release-tail $rt -release-offset $ro
		done
	done
}

case $what in
paced) paced ;;
repeat) repeat ;;
unpaced) unpaced ;;
all) unpaced && paced && repeat ;;
esac
