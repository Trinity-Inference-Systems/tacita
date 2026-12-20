#!/usr/bin/env python3
import gzip, os, shutil, subprocess, sys, time

HOME  = os.path.expanduser("~")
BASE  = f"{HOME}/tacita-phase0"
BENCH = f"{BASE}/gpubench-v060-cuda"
GPTQ  = f"{BASE}/tacita-gptq"
OUT   = f"{BASE}/results-sweep"
WORK  = f"{BASE}/w4a16-eval-tmp"
os.makedirs(WORK, exist_ok=True)

r_all_f16 = f"{WORK}/all_f16.txt"
open(r_all_f16, "w").write(".* F16\n")

FLEURS    = "data/dictation-bench/utt/manifest.json"
DICT      = "data/dictation-bench/dict/manifest.json"
AMI       = "data/english-bench/compare/ami-sub.json"
ATT20     = "data/vad-bench/att20/manifest.json"
NONSPEECH = "data/vad-bench/nonspeech/manifest.json"

SUITES = [
    ("oracle-fleurs-norm", ["-norm", "-mode", "oracle", "-repeat", "1", FLEURS]),
    ("stream0-dict-norm",  ["-norm", "-mode", "stream", "-speed", "0", "-repeat", "1", DICT]),
    ("oracle-ami-norm",    ["-norm", "-mode", "oracle", "-repeat", "1", AMI]),
    ("oracle-fleurs-raw",  ["-mode", "oracle", "-repeat", "1", FLEURS]),
    ("stream0-dict-raw",   ["-mode", "stream", "-speed", "0", "-repeat", "1", DICT]),
    ("oracle-att20-norm",  ["-norm", "-mode", "oracle", "-repeat", "1", ATT20]),
    ("oracle-nonspeech",   ["-norm", "-mode", "oracle", "-repeat", "1", NONSPEECH]),
]

CANDS = [
    ("MXFP4-pw-w4a16",             f"{BASE}/models-sweep/parakeet-unified-en-0.6b-MXFP4-pw.gguf"),
    ("UD-MXFP4-Q6-w4a16",          f"{BASE}/models-sweep/parakeet-unified-en-0.6b-UD-MXFP4-Q6.gguf"),
    ("MXFP4-GPTQ-pw-w4a16",        f"{BASE}/models-gptq/parakeet-unified-en-0.6b-MXFP4-GPTQ-pw.gguf"),
    ("UD-MXFP4-Q6-GPTQ-w4a16",     f"{BASE}/models-gptq/parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ.gguf"),
    ("UD-MXFP4-Q6-GPTQ-d10-w4a16", f"{BASE}/models-gptq/parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ-d10.gguf"),
    ("UD-MXFP4-Q6-SeqGPTQ-w4a16",  f"{BASE}/models-gptq/parakeet-unified-en-0.6b-UD-MXFP4-Q6-SeqGPTQ.gguf"),
]

for out_tag, src_gguf in CANDS:
    if not os.path.exists(src_gguf):
        print(f"SKIP missing {src_gguf}", flush=True)
        continue
    sz = os.path.getsize(src_gguf) / (1024 * 1024)
    qf_dst = f"{OUT}/quant-{out_tag}.txt"
    if not os.path.exists(qf_dst):
        open(qf_dst, "w").write(f"wrote {src_gguf}: {sz:.1f} MB ({sz*8/589.0:.2f} bpw)\n")
    tmp_f16 = f"{WORK}/{out_tag}.gguf"
    print(f"==> True W4A16 (dequant F16 on RTX 5090) {out_tag:28s} ({sz:6.1f} MB)...", flush=True)
    subprocess.run([GPTQ, src_gguf, tmp_f16, "--recipe", r_all_f16, "--hessian-dir", "/nonexistent"],
                   capture_output=True, text=True, check=True)
    t0 = time.time()
    for sname, args in SUITES:
        out_gz  = f"{OUT}/{sname}-{out_tag}.jsonl.gz"
        out_txt = f"{OUT}/{sname}-{out_tag}.txt"
        if os.path.exists(out_gz) and os.path.exists(out_txt):
            continue
        tmp = f"{OUT}/{sname}-{out_tag}.jsonl"
        res = subprocess.run([BENCH, "-engine", "tcpp", "-backend", "cuda",
                              "-model", tmp_f16, "-hyp", tmp] + args,
                             cwd=f"{BASE}/repo", capture_output=True, text=True, check=True)
        with open(tmp, "rb") as fi, gzip.open(out_gz, "wb") as fo:
            shutil.copyfileobj(fi, fo)
        os.remove(tmp)
        open(out_txt, "w").write(res.stdout + res.stderr)
    os.remove(tmp_f16)
    parts = []
    for sname in ("oracle-fleurs-norm", "stream0-dict-norm", "oracle-ami-norm", "oracle-att20-norm"):
        txt = open(f"{OUT}/{sname}-{out_tag}.txt").read()
        w = "?"
        for line in txt.splitlines():
            if "plainWER=" in line:
                for tok in line.split():
                    if tok.startswith("plainWER="):
                        w = tok.split("=", 1)[1]
        short = sname.split("-")[1]
        parts.append(f"{short}={w}")
    print(f"    DONE {out_tag:28s} ({sz:6.1f} MB, {time.time()-t0:.0f}s): " + "  ".join(parts), flush=True)
