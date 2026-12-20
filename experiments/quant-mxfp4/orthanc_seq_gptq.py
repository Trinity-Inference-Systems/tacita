#!/usr/bin/env python3
"""
True Sequential Block-by-Block Re-Calibrated Hessian GPTQ (SeqGPTQ) for Parakeet-0.6B Conformer.
Exact forward causal order: pre_encode -> enc.blocks.0 -> ... -> enc.blocks.23 -> final binary pack.
"""
import os, shutil, subprocess, sys, time

HOME     = os.path.expanduser("~")
BASE     = f"{HOME}/tacita-phase0"
BENCH    = f"{BASE}/gpubench-v060-cuda"
GPTQ     = f"{BASE}/tacita-gptq"
F16_IN   = f"{BASE}/models-sweep/parakeet-unified-en-0.6b-F16-pw.gguf"
IM       = f"{BASE}/speech-giga300.timx"
STATIC_H = f"{BASE}/hessians-giga300"
CALIB    = f"{BASE}/giga-calib300.json"

def run_seq(mode_name: str, final_recipe_path: str, ud_q6: bool):
    t_all = time.time()
    work = f"{BASE}/seqwork-{mode_name}"
    hdir = f"{BASE}/hessians-seq-{mode_name}"
    os.makedirs(work, exist_ok=True)
    os.makedirs(hdir, exist_ok=True)
    os.makedirs(f"{BASE}/models-gptq", exist_ok=True)
    os.makedirs(f"{BASE}/gptq-logs", exist_ok=True)

    # Seed non-block Hessians (enc.pre_encode.*, pred.*, joint.*) from static F16 Hessians
    for fn in os.listdir(STATIC_H):
        if not fn.startswith("enc.blocks."):
            dst = os.path.join(hdir, fn)
            if not os.path.exists(dst):
                shutil.copy2(os.path.join(STATIC_H, fn), dst)

    # Step 0: quantize enc.pre_encode.* first so enc.blocks.0 sees exact quantized pre_encode outputs!
    cur_model = f"{work}/cur_f16.gguf"
    r_pre = f"{work}/recipe_pre.txt"
    if ud_q6:
        open(r_pre, "w").write("^enc\\.pre_encode\\. Q8_0\n")
    else:
        open(r_pre, "w").write("^enc\\.pre_encode\\. MXFP4\n")
    subprocess.run(
        [GPTQ, F16_IN, cur_model, "--recipe", r_pre, "--hessian-dir", hdir,
         "--imatrix", IM, "--damp", "0.01", "--dequant-f16"],
        check=True
    )

    print(f"=== SeqGPTQ {mode_name} (ud_q6={ud_q6}) starting 24 sequential Conformer blocks ===", flush=True)
    for b in range(24):
        tb = time.time()
        # 1. Collect exact Hessians ONLY for block b using cur_model on RTX 5090 (clean F16/Q6/Q8, ZERO W4A4!)
        env = os.environ.copy()
        env["TACITA_HESSIAN_DIR"] = hdir
        env["TACITA_HESSIAN_FILTER"] = f"enc.blocks.{b}."
        env["TACITA_HESSIAN_FLUSH_AT"] = "300"
        subprocess.run(
            [BENCH, "-engine", "tcpp", "-backend", "cuda", "-model", cur_model,
             "-mode", "oracle", "-norm", "-repeat", "1", CALIB],
            cwd=f"{BASE}/repo", env=env, capture_output=True, text=True, check=True
        )
        t_h = time.time() - tb

        # 2. Quantize ONLY block b (omitting catch-all rule keeps all other tensors bit-exact!)
        r_b = f"{work}/recipe_b{b}.txt"
        if ud_q6:
            lines = [
                f"^enc\\.blocks\\.{b}\\.(attn\\.linear_(out|pos)\\.weight$|conv\\.pointwise2\\.weight$) Q6_K",
            ]
            if b in (16, 19, 21, 22, 23):
                lines.append(f"^enc\\.blocks\\.{b}\\.ff[12]\\.linear2\\.weight$ Q6_K")
            lines.append(f"^enc\\.blocks\\.{b}\\. MXFP4")
            open(r_b, "w").write("\n".join(lines) + "\n")
        else:
            open(r_b, "w").write(f"^enc\\.blocks\\.{b}\\. MXFP4\n")

        next_model = f"{work}/next_f16.gguf"
        res_q = subprocess.run(
            [GPTQ, cur_model, next_model, "--recipe", r_b, "--hessian-dir", hdir,
             "--imatrix", IM, "--damp", "0.01", "--dequant-f16"],
            capture_output=True, text=True, check=True
        )
        os.replace(next_model, cur_model)
        done_line = [l for l in res_q.stdout.splitlines() if l.startswith("DONE ")]
        summary = done_line[-1] if done_line else ""
        print(f"  [block {b:2d}/23] hess={t_h:4.1f}s total={time.time()-tb:4.1f}s | {summary}", flush=True)

    # 3. Pack final true binary MXFP4 GGUF from original F16-pw using the complete sequentially-calibrated Hessians!
    out_gguf = f"{BASE}/models-gptq/parakeet-unified-en-0.6b-{mode_name}.gguf"
    log_path = f"{BASE}/gptq-logs/{mode_name}.log"
    print(f"=== Packing final binary {out_gguf} using sequentially-calibrated Hessians ===", flush=True)
    res_f = subprocess.run(
        [GPTQ, F16_IN, out_gguf, "--recipe", final_recipe_path, "--hessian-dir", hdir,
         "--imatrix", IM, "--damp", "0.01"],
        capture_output=True, text=True, check=True
    )
    open(log_path, "w").write(res_f.stdout + res_f.stderr)
    for line in res_f.stdout.splitlines()[-5:]:
        print(" ", line, flush=True)
    if os.path.exists(cur_model):
        os.remove(cur_model)
    print(f"=== FINISHED SeqGPTQ {mode_name} in {time.time()-t_all:.0f}s ===", flush=True)

if __name__ == "__main__":
    for arg in sys.argv[1:]:
        if arg == "MXFP4-SeqGPTQ-pw":
            run_seq("MXFP4-SeqGPTQ-pw", f"{BASE}/recipes/MXFP4-pw.txt", ud_q6=False)
        elif arg == "UD-MXFP4-Q6-SeqGPTQ":
            run_seq("UD-MXFP4-Q6-SeqGPTQ", f"{BASE}/recipes/UD-MXFP4-Q6.txt", ud_q6=True)
        else:
            raise SystemExit(f"Unknown mode: {arg}")
