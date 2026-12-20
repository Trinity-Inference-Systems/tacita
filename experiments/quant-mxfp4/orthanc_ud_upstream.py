#!/usr/bin/env python3
"""
4 Upstream-Compatible Unsloth Dynamic Recipes (ZERO transcribe.cpp fork needed;
works out-of-the-box with prebuilt iOS TranscribeCpp.xcframework.zip v0.6.0!).
"""
import gzip, os, shutil, subprocess, time

HOME = os.path.expanduser("~")
BASE = f"{HOME}/tacita-phase0"
F16  = f"{BASE}/models-orig/parakeet-unified-en-0.6b-F16.gguf"
IMAT = f"{BASE}/speech-giga300.timx"
QUANT = f"{BASE}/tacita-quantize"
BENCH = f"{BASE}/gpubench-v060-cuda"
MODS  = f"{BASE}/models-sweep"
OUT   = f"{BASE}/results-sweep"
REC   = f"{BASE}/recipes"

FLEURS    = "data/dictation-bench/utt/manifest.json"
DICT      = "data/dictation-bench/dict/manifest.json"
AMI       = "data/english-bench/compare/ami-sub.json"
ATT20     = "data/vad-bench/att20/manifest.json"
NONSPEECH = "data/vad-bench/nonspeech/manifest.json"

SENS = (
    r"(attn\.linear_(out|pos)\.weight$|"
    r"conv\.pointwise2\.weight$|"
    r"enc\.blocks\.(16|19|21|22|23)\.ff[12]\.linear2\.weight$)"
)

MODELS = [
    ("UD-Q5_K-Q8",   True, f"^(pred|joint)\\. F16\n^enc\\.pre_encode\\. F16\n{SENS} Q8_0\n.* Q5_K\n"),
    ("UD-Q4_K-Q8",   True, f"^(pred|joint)\\. F16\n^enc\\.pre_encode\\. F16\n{SENS} Q8_0\n.* Q4_K\n"),
    ("UD-Q4_K-Q6",   True, f"^(pred|joint)\\. Q8_0\n^enc\\.pre_encode\\. Q8_0\n{SENS} Q6_K\n.* Q4_K\n"),
    # 100% ARM64 tinyBLAS_Q0_ARM speed mix: Q4_0 on FFN bulk (65%), Q8_0 on attn + conv + pred/joint/pre_encode (35%)!
    ("UD-Q4_0-fast", True, "^enc\\.blocks\\.[0-9]+\\.ff[12]\\.linear[12]\\.weight$ Q4_0\n.* Q8_0\n"),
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

for tag, use_im, rtext in MODELS:
    rpath = f"{REC}/{tag}.txt"
    mpath = f"{MODS}/parakeet-unified-en-0.6b-{tag}.gguf"
    open(rpath, "w").write(rtext)
    t0 = time.time()
    if not os.path.exists(mpath):
        qcmd = [QUANT, F16, mpath, "--recipe", rpath, "--imatrix", IMAT, "--threads", "16"]
        qres = subprocess.run(qcmd, capture_output=True, text=True, check=True)
        open(f"{OUT}/quant-{tag}.txt", "w").write(qres.stdout + qres.stderr)
    sz = os.path.getsize(mpath) / (1024 * 1024)
    print(f"==> {tag:16s} ({sz:6.1f} MB) running 7 suites...", flush=True)
    for sname, args in SUITES:
        out_gz  = f"{OUT}/{sname}-{tag}.jsonl.gz"
        out_txt = f"{OUT}/{sname}-{tag}.txt"
        if os.path.exists(out_gz) and os.path.exists(out_txt):
            continue
        tmp = f"{OUT}/{sname}-{tag}.jsonl"
        res = subprocess.run([BENCH, "-engine", "tcpp", "-backend", "cuda", "-threads", "4",
                              "-model", mpath, "-hyp", tmp] + args,
                             cwd=f"{BASE}/repo", capture_output=True, text=True, check=True)
        with open(tmp, "rb") as fi, gzip.open(out_gz, "wb") as fo:
            shutil.copyfileobj(fi, fo)
        os.remove(tmp)
        open(out_txt, "w").write(res.stdout + res.stderr)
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
