#!/usr/bin/env bash
# fp32 vs int8 A/B for Parakeet Unified English 0.6B on sherpa-onnx
# (diagnostic: is int8 quantization costing accuracy?). Downloads the
# official fp32 export next to the installed int8 one, links it under the
# int8 file names dictatr's loader expects, and runs gpubench (sherpa
# engine, 4 threads) on:
#   FLEURS 647 utterances, oracle, once each   (data/bench-run -x: timing)
#   24 dictations, transcript.Stream, speed 0  (data/bench-run: accuracy)
#   AMI headset subset, 1000 clips, oracle     (data/bench-run: accuracy)
# then scores every pair. Finished runs are skipped.
#
#   experiments/quant/run.sh            # from the repository root
#   VARIANTS="int8 fp32 rq rqconv rqpw" experiments/quant/run.sh   # with requant.py's outputs
set -euo pipefail
Q=$(realpath -m data/quant)
R=experiments/results/quant
S=$HOME/.local/share/dictatr/models/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming
FLEURS=data/dictation-bench/utt/manifest.json
DICT=data/dictation-bench/dict/manifest.json
AMI=data/english-bench/compare/ami-sub.json
BR=data/bench-run # at most 3 heavy jobs machine-wide; -x = machine to itself
mkdir -p "$R" "$Q/bin"

# Official fp32 export, the same release as the installed int8 one
# (csukuangfj2/...-int8-non-streaming @ 8c3a10fb).
F=$Q/unified-fp32
if [[ ! -e $F/encoder.weights ]]; then
    uvx --from huggingface_hub hf download csukuangfj2/sherpa-onnx-nemo-parakeet-unified-en-0.6b-non-streaming \
        encoder.onnx encoder.weights decoder.onnx joiner.onnx tokens.txt README.md \
        --revision e69c9fb5322532e9995b116b6f1e4b34ab0c4b13 --local-dir "$F"
fi
sha256sum -c - <<EOF
b96ad329f7190b672655c7c5020e191098705d4a736508012b89ad8ef820315a  $F/encoder.onnx
c054b2932ee13aa39ed84982a399822f3193311fb6fd8e1e204566722614bd87  $F/encoder.weights
41136a36f1673de81e1b5182f2aad09791815ec6cc9861ebaf2c56b1a374474f  $F/decoder.onnx
680ddf13ab1f8a75b8d9f831980124b826dbbf4640f92cdfd30b72d4d2e811a4  $F/joiner.onnx
6716910b7a0833997fec7a410494c995d70124001a0e9b66d6370d6aced577e0  $S/encoder.int8.onnx
a5e223392c90e75f8144cdb5eb95af7625db389e39edef2bd1a9c872b3298fe6  $S/decoder.int8.onnx
869f43f7d24595c55581ad3bf249a935fb8a71389fbdaa7504b9f46f93140f8a  $S/joiner.int8.onnx
EOF
for p in encoder decoder joiner; do ln -sf $p.onnx "$F/$p.int8.onnx"; done

go build -p 4 -o "$Q/bin/gpubench-sherpa" ./experiments/gpubench
declare -A MODEL=([int8]=$S [fp32]=$F [rq]=$Q/unified-rq [rqconv]=$Q/unified-rqconv [rqpw]=$Q/unified-rqpw)

# Per-channel QInt8 re-quantizations of the fp32 export: MatMul only (rq);
# MatMul plus Conv like the installed export (rqconv, a diagnostic for
# where rq's speed and memory differences come from); and MatMul only after
# rewriting the pointwise convolutions as MatMul (rqpw: their weights int8
# too, without ConvInteger).
has() { [[ " ${VARIANTS:-} " == *" $1 "* && ! -e $Q/unified-$1/tokens.txt ]]; }
if has rq; then $BR uv run --script experiments/quant/requant.py "$F" "$Q/unified-rq" QInt8; fi
if has rqconv; then $BR uv run --script experiments/quant/requant.py "$F" "$Q/unified-rqconv" QInt8 MatMul,Conv; fi
if has rqpw; then $BR uv run --script experiments/quant/requant.py --pointwise-matmul "$F" "$Q/unified-rqpw" QInt8; fi

run() { # name variant bench-run-flags gpubench-flags...
    local name=$1 v=$2 lock=$3
    shift 3
    [[ -e $R/$name.txt ]] && return
    echo "$name"
    {
        echo "# bench-run $lock gpubench-sherpa -engine sherpa -model ${MODEL[$v]} $*"
        # shellcheck disable=SC2086 # $lock is empty or -x
        # Timing runs (-x) first wait up to 10 min for the 1-minute load to
        # drop below MAXLOAD (default 3): not every process uses bench-run.
        $BR $lock sh -c '[ "$0" = -x ] && for i in $(seq 60); do
                awk -v m="${MAXLOAD:-3}" "{ exit !(\$1 > m) }" /proc/loadavg || break; sleep 10; done
            echo "# $(date -Is) start, load $(cut -d" " -f1-3 /proc/loadavg)"; "$@"; s=$?
            echo "# $(date -Is) done, load $(cut -d" " -f1-3 /proc/loadavg)"; exit $s' "${lock:-shared}" \
            "$Q/bin/gpubench-sherpa" -engine sherpa -model "${MODEL[$v]}" -hyp "$R/$name.jsonl" "$@"
    } >"$R/$name.tmp" 2>&1
    gzip -f "$R/$name.jsonl"
    mv "$R/$name.tmp" "$R/$name.txt"
}

VARIANTS=${VARIANTS:-int8 fp32}
for v in $VARIANTS; do
    # Raw input; FLEURS doubles as an exclusive timing run.
    run "oracle-fleurs-$v" "$v" -x -mode oracle -repeat 1 "$FLEURS"
    run "stream0-dict-$v" "$v" "" -mode stream -speed 0 -repeat 1 "$DICT"
    run "oracle-ami-$v" "$v" "" -mode oracle -repeat 1 "$AMI"
    # As the daemon decodes: each window level-normalized (audio.Normalized).
    run "oracle-fleurs-$v-norm" "$v" "" -norm -mode oracle -repeat 1 "$FLEURS"
    run "stream0-dict-$v-norm" "$v" "" -norm -mode stream -speed 0 -repeat 1 "$DICT"
    run "oracle-ami-$v-norm" "$v" "" -norm -mode oracle -repeat 1 "$AMI"
done
# Timing on a quiet machine: the first 200 FLEURS utterances, 3 passes
# (each item's latency is its median), variants back to back.
for v in $VARIANTS; do
    run "timing-fleurs200-$v" "$v" -x -norm -mode oracle -count 200 -repeat 3 "$FLEURS"
done
# The candidate on the daemon's dictation path as experiments/results/speed
# measures it (same flags, so its int8 baselines compare): real time, with
# the live preview recognizer fed every block; and FLEURS oracle; each with
# ONNX Runtime's defaults and with spinning and the memory pattern off.
LIVE=$HOME/.local/share/dictatr/models/sherpa-onnx-x-asr-480ms-streaming-zipformer-transducer-zh-en-int8-2026-06-05
if [[ " $VARIANTS " == *" rqpw "* ]]; then
    for o in spin1 spin0; do
        f=()
        [[ $o == spin0 ]] && f=(-spin=false -mempattern=false)
        run "speed-fleurs-rqpw-$o" rqpw -x "${f[@]}" -norm -mode oracle -repeat 1 "$FLEURS"
        run "speed-stream1-dict-rqpw-$o" rqpw -x "${f[@]}" -norm -mode stream -speed 1 -repeat 1 -live "$LIVE" "$DICT"
    done
fi

# Paired intervals: every variant against the installed int8 (A), and the
# re-quantization against fp32. AMI also clustered by meeting.
score() { # output [wer_normalized options]
    local out=$1
    shift
    pairs=()
    for set in oracle-fleurs stream0-dict oracle-ami oracle-fleurs-%-norm stream0-dict-%-norm oracle-ami-%-norm; do
        [[ $set == *%* ]] || set=$set-%
        for v in $VARIANTS; do
            [[ $v == int8 ]] || pairs+=("$R/${set/\%/int8}.jsonl.gz" "$R/${set/\%/$v}.jsonl.gz")
        done
        [[ " $VARIANTS " == *" rq "* ]] && pairs+=("$R/${set/\%/fp32}.jsonl.gz" "$R/${set/\%/rq}.jsonl.gz")
    done
    uv run --script experiments/eval/wer_normalized.py "$@" "${pairs[@]}" >"$R/$out"
}
score scores.txt
score scores-ami-block.txt --block 'AMI_([A-Za-z0-9]+)_'
for f in "$R"/oracle-*.jsonl.gz "$R"/stream0-*.jsonl.gz; do
    echo "== $(basename "$f" .jsonl.gz)"
    uv run --script experiments/eval/metrics.py "$f"
done >"$R/metrics.txt"

# Ship gate for the candidate: the normalized (production) sets, rqpw (B)
# against the installed int8 (A).
if [[ " $VARIANTS " == *" rqpw "* ]]; then
    for n in whisper plain; do
        for s in oracle-fleurs stream0-dict oracle-ami; do
            b=()
            [[ $s == oracle-ami ]] && b=(--block 'AMI_([A-Za-z0-9]+)_')
            uv run --script experiments/eval/wer_normalized.py "${b[@]}" --norm $n --gate 0.5,0.1 \
                "$R/$s-int8-norm.jsonl.gz" "$R/$s-rqpw-norm.jsonl.gz" | grep -i gate && e=0 || e=$?
            echo "$n $s exit $e"
        done
    done >"$R/gate-rqpw.txt"
fi
