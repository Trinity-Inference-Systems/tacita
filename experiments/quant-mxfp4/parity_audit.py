import json, re, subprocess, os
HOME = os.path.expanduser("~")
BENCH = f"{HOME}/tacita-phase0/gpubench-v060-cuda"
REPO = f"{HOME}/tacita-phase0/repo"
FMTS = ["Q8_0","Q6_K","Q5_K","Q5_0","Q4_K","Q4_0","MXFP4","IQ4_NL","IQ4_XS","Q3_K","IQ3_S","IQ3_XXS"]

def run_one(bk, th, mod, hyp):
    p = subprocess.run([BENCH, "-engine", "tcpp", "-backend", bk, "-threads", str(th),
                        "-model", mod, "-norm", "-mode", "oracle", "-repeat", "1",
                        "-hyp", hyp, "/tmp/ami150.json"],
                       cwd=REPO, capture_output=True, text=True, check=True)
    m = re.search(r"plainWER=([0-9.]+%\s*\([^)]+\))", p.stdout)
    return m.group(1) if m else "?"

print("=== FULL CUDA (sm_120a) vs x86_64 CPU PARITY AUDIT (150 AMI clips) ===", flush=True)
for fmt in FMTS:
    mod = f"{HOME}/tacita-phase0/models-pixel8/p-{fmt}.gguf"
    wc = run_one("cuda", 4,  mod, f"/tmp/par-cuda-{fmt}.jsonl")
    wx = run_one("cpu",  16, mod, f"/tmp/par-cpu-{fmt}.jsonl")
    c = [json.loads(l)["hyp"] for l in open(f"/tmp/par-cuda-{fmt}.jsonl")]
    x = [json.loads(l)["hyp"] for l in open(f"/tmp/par-cpu-{fmt}.jsonl")]
    diffs = sum(a != b for a, b in zip(c, x))
    flag = "  <-- DIVERGENT!" if diffs > 10 else ""
    print(f"  {fmt:8s}  CUDA={wc:18s}  CPU={wx:18s}  diffs={diffs:3d}/150{flag}", flush=True)
