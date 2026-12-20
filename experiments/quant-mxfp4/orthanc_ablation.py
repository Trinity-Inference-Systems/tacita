#!/usr/bin/env python3
"""
Phase 0 Part A: Unsloth Dynamic 2.0-style Per-Tensor-Group Sensitivity Ablation
on disjoint GigaSpeech validation set [300:600] (zero test-set leakage).

Tests quantizing ONE tensor group at a time to MXFP4 (4-bit) and IQ3_XXS (3-bit)
while keeping all other tensors F16, measuring exact Whisper/Plain WER delta
and MB saved per group.
"""
import json, os, subprocess, sys, time

HOME = os.path.expanduser("~")
BASE = f"{HOME}/tacita-phase0"
F16  = f"{BASE}/models-orig/parakeet-unified-en-0.6b-F16.gguf"
IMAT = f"{BASE}/speech-giga300.timx"
QUANT = f"{BASE}/tacita-quantize"
BENCH = f"{BASE}/gpubench-v060-cuda"
VAL   = f"{BASE}/giga-val300.json"
OUT   = f"{BASE}/ablation"
os.makedirs(OUT, exist_ok=True)

GROUPS = [
    ("pre_encode",   r"^enc\.pre_encode\.out\.weight$"),
    ("blocks_0_1",   r"^enc\.blocks\.(0|1)\."),
    ("blocks_22_23", r"^enc\.blocks\.(22|23)\."),
    ("mid_ff1_w1",   r"^enc\.blocks\.([2-9]|1[0-9]|2[01])\.ff1\.linear1\.weight$"),
    ("mid_ff1_w2",   r"^enc\.blocks\.([2-9]|1[0-9]|2[01])\.ff1\.linear2\.weight$"),
    ("mid_ff2_w1",   r"^enc\.blocks\.([2-9]|1[0-9]|2[01])\.ff2\.linear1\.weight$"),
    ("mid_ff2_w2",   r"^enc\.blocks\.([2-9]|1[0-9]|2[01])\.ff2\.linear2\.weight$"),
    ("mid_attn_qkv", r"^enc\.blocks\.([2-9]|1[0-9]|2[01])\.attn\.linear_[qkv]\.weight$"),
    ("mid_attn_pos", r"^enc\.blocks\.([2-9]|1[0-9]|2[01])\.attn\.linear_pos\.weight$"),
    ("mid_attn_out", r"^enc\.blocks\.([2-9]|1[0-9]|2[01])\.attn\.linear_out\.weight$"),
    ("mid_conv_pw1", r"^enc\.blocks\.([2-9]|1[0-9]|2[01])\.conv\.pointwise1\.weight$"),
    ("mid_conv_pw2", r"^enc\.blocks\.([2-9]|1[0-9]|2[01])\.conv\.pointwise2\.weight$"),
    ("pred_joint",   r"^(pred|joint)\."),
]

def run_bench(tag, model_path):
    hyp = f"{OUT}/val300-{tag}.jsonl"
    txt = f"{OUT}/val300-{tag}.txt"
    if os.path.exists(hyp) and os.path.exists(txt):
        return open(txt).read()
    cmd = [BENCH, "-engine", "tcpp", "-backend", "cuda", "-threads", "4",
           "-model", model_path, "-norm", "-mode", "oracle", "-repeat", "1",
           "-hyp", hyp, VAL]
    res = subprocess.run(cmd, cwd=f"{BASE}/repo", capture_output=True, text=True, check=True)
    open(txt, "w").write(res.stdout + res.stderr)
    return res.stdout

def parse_wer(txt):
    for line in txt.splitlines():
        if line.startswith("oracle "):
            for tok in line.split():
                if tok.startswith("plainWER="):
                    return tok.split("=", 1)[1], line
    return "?", ""

def main():
    print("=== BASELINE F16 on disjoint GigaSpeech val300 ===", flush=True)
    base_txt = run_bench("F16", F16)
    base_wer, base_line = parse_wer(base_txt)
    print(f"F16: {base_line}", flush=True)

    # Probe with harsh IQ3_XXS (and Q4_0 for pred_joint since ne[0]=640) + MXFP4
    for probe in ["IQ3_XXS", "MXFP4"]:
        print(f"\n=== SINGLE-GROUP SENSITIVITY ABLATION (probe={probe}, imatrix=ON) ===", flush=True)
        for gname, regex in GROUPS:
            qtype = probe
            if gname == "pred_joint" and probe == "IQ3_XXS":
                qtype = "Q4_0"  # pred.lstm ne[0]=640 not divisible by 256
            tag = f"{gname}-{qtype}"
            rec_path = f"{OUT}/recipe-{tag}.txt"
            mod_path = f"{OUT}/ablate-{tag}.gguf"
            with open(rec_path, "w") as f:
                f.write(f"{regex} {qtype}\n.* F16\n")
            if not os.path.exists(f"{OUT}/val300-{tag}.txt"):
                subprocess.run([QUANT, F16, mod_path, "--recipe", rec_path, "--imatrix", IMAT, "--threads", "16"],
                               check=True, stdout=subprocess.DEVNULL)
                sz_mb = os.path.getsize(mod_path) / (1024 * 1024)
                txt = run_bench(tag, mod_path)
                os.remove(mod_path)  # save disk, keep hyp + txt
            else:
                sz_mb = 0.0
                txt = open(f"{OUT}/val300-{tag}.txt").read()
            wer, line = parse_wer(txt)
            print(f"  {tag:24s} -> {wer:8s}  ({line.split('latency')[0].strip()})", flush=True)

if __name__ == "__main__":
    main()
