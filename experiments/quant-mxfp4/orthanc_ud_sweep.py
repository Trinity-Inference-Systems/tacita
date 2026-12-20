#!/usr/bin/env python3
"""
Phase 0 Part C: Data-Driven Unsloth Dynamic Mixed-Precision Sweep (UD-*)
Designed strictly from our zero-leakage GigaSpeech speech-imatrix outlier map
and giga-val300 single-group sensitivity ablation.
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

SENSITIVE_RE = (
    r"(attn\.linear_(out|pos)\.weight$|"
    r"conv\.pointwise2\.weight$|"
    r"enc\.blocks\.(16|19|21|22|23)\.ff[12]\.linear2\.weight$)"
)

def make_ud(core_t, sens_t, bulk_t):
    return (
        f"^(pred|joint)\\. {core_t}\n"
        f"^enc\\.pre_encode\\. {core_t}\n"
        f"{SENSITIVE_RE} {sens_t}\n"
        f".* {bulk_t}\n"
    )

UD_MODELS = [
    ("UD-MXFP4-Q8",   True, make_ud("F16",  "Q8_0", "MXFP4")),
    ("UD-MXFP4-Q6",   True, make_ud("Q8_0", "Q6_K", "MXFP4")),
    ("UD-IQ4_XS-Q8",  True, make_ud("F16",  "Q8_0", "IQ4_XS")),
    ("UD-IQ4_NL-Q8",  True, make_ud("F16",  "Q8_0", "IQ4_NL")),
    ("UD-Q4_0-Q8",    True, make_ud("Q8_0", "Q8_0", "Q4_0")),
    ("UD-IQ3_S-Q6",   True, make_ud("Q8_0", "Q6_K", "IQ3_S")),
    ("UD-IQ3_XXS-Q6", True, make_ud("Q8_0", "Q6_K", "IQ3_XXS")),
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
    for tag, use_im, rtext in UD_MODELS:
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
