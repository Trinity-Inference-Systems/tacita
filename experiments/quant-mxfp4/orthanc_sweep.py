#!/usr/bin/env python3
"""
Phase 0 Part B: Full Uniform + imatrix + Mixed-Precision Quantization Sweep
on orthanc RTX 5090 across the FULL held-out Tacita benchmark suite:
  1. FLEURS 647 (norm + raw)
  2. 24 Dictations stream0 with Silero VAD v5 + transcript.Stream MaxWindow=15s (norm + raw)
  3. AMI 1000 (norm)
  4. Quiet -20 dB att20 (norm)
  5. Non-speech / silence hallucination check (18 clips)
"""
import gzip, os, shutil, subprocess, sys, time

HOME = os.path.expanduser("~")
BASE = f"{HOME}/tacita-phase0"
F16  = f"{BASE}/models-orig/parakeet-unified-en-0.6b-F16.gguf"
IMAT = f"{BASE}/speech-giga300.timx"
QUANT = f"{BASE}/tacita-quantize"
BENCH = f"{BASE}/gpubench-v060-cuda"
MODS  = f"{BASE}/models-sweep"
OUT   = f"{BASE}/results-sweep"
REC   = f"{BASE}/recipes"
for d in (MODS, OUT, REC):
    os.makedirs(d, exist_ok=True)

FLEURS    = "data/dictation-bench/utt/manifest.json"
DICT      = "data/dictation-bench/dict/manifest.json"
AMI       = "data/english-bench/compare/ami-sub.json"
ATT20     = "data/vad-bench/att20/manifest.json"
NONSPEECH = "data/vad-bench/nonspeech/manifest.json"

# Standard uniform (-pw) sweep: pred/joint kept Q8_0 (only 9 MB total, dequantized to F32 at load anyway)
# PLUS raw vs imatrix comparison across Q8_0, Q6_K, Q5_K, Q5_0, Q4_K, Q4_0, MXFP4, IQ4_NL, IQ4_XS, Q3_K, IQ3_S, IQ3_XXS, Q2_K, IQ2_S
MODELS = [
    # (tag, use_imatrix, recipe_text)
    ("F16-pw",          False, ".* F16\n"),
    ("Q8_0-pw",         False, ".* Q8_0\n"),
    ("Q6_K-pw",         False, "^(pred|joint)\\. Q8_0\n.* Q6_K\n"),
    ("Q6_K-im-pw",      True,  "^(pred|joint)\\. Q8_0\n.* Q6_K\n"),
    ("Q5_K-pw",         False, "^(pred|joint)\\. Q8_0\n.* Q5_K\n"),
    ("Q5_K-im-pw",      True,  "^(pred|joint)\\. Q8_0\n.* Q5_K\n"),
    ("Q5_0-im-pw",      True,  "^(pred|joint)\\. Q8_0\n.* Q5_0\n"),
    ("Q4_K-pw",         False, "^(pred|joint)\\. Q8_0\n.* Q4_K\n"),
    ("Q4_K-im-pw",      True,  "^(pred|joint)\\. Q8_0\n.* Q4_K\n"),
    ("Q4_0-pw",         False, "^(pred|joint)\\. Q8_0\n.* Q4_0\n"),
    ("Q4_0-im-pw",      True,  "^(pred|joint)\\. Q8_0\n.* Q4_0\n"),
    ("MXFP4-pw",        False, "^(pred|joint)\\. Q8_0\n.* MXFP4\n"),
    ("MXFP4-im-pw",     True,  "^(pred|joint)\\. Q8_0\n.* MXFP4\n"),
    ("IQ4_NL-pw",       False, "^(pred|joint)\\. Q8_0\n.* IQ4_NL\n"),
    ("IQ4_NL-im-pw",    True,  "^(pred|joint)\\. Q8_0\n.* IQ4_NL\n"),
    ("IQ4_XS-pw",       False, "^(pred|joint)\\. Q8_0\n.* IQ4_XS\n"),
    ("IQ4_XS-im-pw",    True,  "^(pred|joint)\\. Q8_0\n.* IQ4_XS\n"),
    ("Q3_K-im-pw",      True,  "^(pred|joint)\\. Q8_0\n.* Q3_K\n"),
    ("IQ3_S-im-pw",     True,  "^(pred|joint)\\. Q8_0\n.* IQ3_S\n"),
    ("IQ3_XXS-im-pw",   True,  "^(pred|joint)\\. Q8_0\n.* IQ3_XXS\n"),
    ("Q2_K-im-pw",      True,  "^(pred|joint)\\. Q8_0\n.* Q2_K\n"),
    ("IQ2_S-im-pw",     True,  "^(pred|joint)\\. Q8_0\n.* IQ2_S\n"),
]

SUITES = [
    ("oracle-fleurs-norm", ["-norm", "-mode", "oracle", "-repeat", "1", FLEURS]),
    ("stream0-dict-norm",  ["-norm", "-mode", "stream", "-speed", "0", "-repeat", "1", DICT]),
    ("oracle-ami-norm",    ["-norm", "-mode", "oracle", "-repeat", "1", AMI]),
    ("oracle-fleurs-raw",  ["-mode", "oracle", "-repeat", "1", FLEURS]),
    ("stream0-dict-raw",   ["-mode", "stream", "-speed", "0", "-repeat", "1", DICT]),
    ("oracle-att20-norm",  ["-norm", "-mode", "oracle", "-repeat", "1", ATT20]),
    ("oracle-nonspeech",   ["-norm", "-mode", "oracle", "-repeat", "1", NONSPEECH]),
]

def run_one(tag, mod_path, sname, args):
    out_gz  = f"{OUT}/{sname}-{tag}.jsonl.gz"
    out_txt = f"{OUT}/{sname}-{tag}.txt"
    if os.path.exists(out_gz) and os.path.exists(out_txt):
        return
    tmp_jsonl = f"{OUT}/{sname}-{tag}.jsonl"
    cmd = [BENCH, "-engine", "tcpp", "-backend", "cuda", "-threads", "4",
           "-model", mod_path, "-hyp", tmp_jsonl] + args
    res = subprocess.run(cmd, cwd=f"{BASE}/repo", capture_output=True, text=True, check=True)
    with open(tmp_jsonl, "rb") as f_in, gzip.open(out_gz, "wb") as f_out:
        shutil.copyfileobj(f_in, f_out)
    os.remove(tmp_jsonl)
    open(out_txt, "w").write(res.stdout + res.stderr)

def main():
    selected = set(sys.argv[1:]) if len(sys.argv) > 1 else None
    for tag, use_im, rtext in MODELS:
        if selected and tag not in selected:
            continue
        rpath = f"{REC}/{tag}.txt"
        mpath = f"{MODS}/parakeet-unified-en-0.6b-{tag}.gguf"
        open(rpath, "w").write(rtext)
        t0 = time.time()
        if not os.path.exists(mpath):
            qcmd = [QUANT, F16, mpath, "--recipe", rpath, "--threads", "16"]
            if use_im:
                qcmd += ["--imatrix", IMAT]
            qres = subprocess.run(qcmd, capture_output=True, text=True, check=True)
            open(f"{OUT}/quant-{tag}.txt", "w").write(qres.stdout + qres.stderr)
        sz = os.path.getsize(mpath) / (1024 * 1024)
        print(f"==> {tag:16s} ({sz:6.1f} MB) running 7 suites...", flush=True)
        for sname, args in SUITES:
            run_one(tag, mpath, sname, args)
        # Print quick summary line
        parts = []
        for sname in ("oracle-fleurs-norm", "stream0-dict-norm", "oracle-ami-norm", "oracle-att20-norm"):
            txt = open(f"{OUT}/{sname}-{tag}.txt").read()
            w = "?"
            for line in txt.splitlines():
                if "plainWER=" in line:
                    for tok in line.split():
                        if tok.startswith("plainWER="):
                            w = tok.split("=", 1)[1]
            parts.append(f"{sname.split('-')[1]}={w}")
        print(f"    DONE {tag:16s} ({sz:6.1f} MB, {time.time()-t0:.0f}s): " + "  ".join(parts), flush=True)

if __name__ == "__main__":
    main()
