#!/usr/bin/env python3
"""
Master Phase 0 Verifiable Scoring Script.
Runs Tacita's canonical experiments/eval/wer_normalized.py (paired bootstrap +
--gate 0.5,0.1 + per-meeting AMI block bootstrap) and experiments/eval/metrics.py
(plain, whisper, PC-WER, S/D/I, hallucination runs, empty-ref insertions) across
every model in data/mobile-phase0/results-orthanc/ against BOTH:
  - F16-pw (quantization fidelity loss)
  - Shipped desktop rqpw (never-worse-than-desktop ship gate)
"""
import glob, os, re, subprocess, sys

ROOT = "/home/waffle/foundry/dictatr"
RES  = f"{ROOT}/data/mobile-phase0/results-orthanc"
RQPW = f"{ROOT}/experiments/results/quant"

def run(cmd):
    p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
    return p.returncode, p.stdout + p.stderr

def parse_metrics(path):
    if not os.path.exists(path):
        return None
    _, out = run(["uv", "run", "--script", "experiments/eval/metrics.py", path])
    res = {}
    for line in out.splitlines():
        m = re.match(r"\s*(plain|whisper|pc)\s+([0-9.]+)%\s+words\s+(\d+)\s+sub/del/ins\s+(\S+)", line)
        if m:
            res[m.group(1)] = (float(m.group(2)), m.group(4))
        mh = re.search(r"hallucination:\s*(\d+)\s+words on empty references,\s*(\d+)\s+runs.*\((\d+)\s+words\)", line)
        if mh:
            res["empty_ins"] = int(mh.group(1))
            res["halluc_runs"] = int(mh.group(2))
            res["halluc_words"] = int(mh.group(3))
    return res

def parse_gate(base, cand, norm="whisper", block=None):
    if not (os.path.exists(base) and os.path.exists(cand)):
        return None
    cmd = ["uv", "run", "--script", "experiments/eval/wer_normalized.py",
           "--norm", norm, "--gate", "0.5,0.1"]
    if block:
        cmd += ["--block", block]
    cmd += [base, cand]
    rc, out = run(cmd)
    ci = ""
    delta = ""
    verdict = "PASS" if rc == 0 else "FAIL"
    for line in out.splitlines():
        if line.strip().startswith(norm):
            m = re.search(r"A-B\s+([+-][0-9.]+)\s+(\[95%[^\]]+\])", line)
            if m:
                ci = m.group(2)
        if "gate (" in line:
            m = re.search(r"B-A\s+([+-][0-9.]+)\s+points,\s+([+-][0-9.]+)%", line)
            if m:
                delta = f"{m.group(1)}pp ({m.group(2)}%)"
    return verdict, delta, ci

def model_size_mb(tag):
    qf = f"{RES}/quant-{tag}.txt"
    if os.path.exists(qf):
        txt = open(qf).read()
        m = re.search(r":\s*([0-9.]+)\s*MB\s*\(([0-9.]+)\s*bpw", txt)
        if m:
            return float(m.group(1)), float(m.group(2))
    return 0.0, 0.0

def main():
    tags = sorted(set(
        os.path.basename(p).replace("oracle-fleurs-norm-", "").replace(".jsonl.gz", "")
        for p in glob.glob(f"{RES}/oracle-fleurs-norm-*.jsonl.gz")
    ))
    print(f"Found {len(tags)} completed models in {RES}\n")

    f16_fleurs = f"{RES}/oracle-fleurs-norm-F16-pw.jsonl.gz"
    f16_dict   = f"{RES}/stream0-dict-norm-F16-pw.jsonl.gz"
    f16_ami    = f"{RES}/oracle-ami-norm-F16-pw.jsonl.gz"
    rq_fleurs  = f"{RQPW}/oracle-fleurs-rqpw-norm.jsonl.gz"
    rq_dict    = f"{RQPW}/stream0-dict-rqpw-norm.jsonl.gz"
    rq_ami     = f"{RQPW}/oracle-ami-rqpw-norm.jsonl.gz"

    hdr = (f"{'Model':16s} | {'MB':>6s} {'bpw':>4s} | "
           f"{'FL-W':>5s} {'FL-P':>5s} {'FL-PC':>5s} | "
           f"{'DI-W':>5s} {'DI-P':>5s} | "
           f"{'AMI-W':>5s} {'AMI-P':>5s} | "
           f"{'AT20':>5s} {'NS':>2s} | "
           f"{'vs-rqpw (FL/DI/AMI)':19s} | {'vs-F16 (FL/DI/AMI)':18s}")
    print(hdr)
    print("-" * len(hdr))

    rows = []
    for tag in tags:
        mb, bpw = model_size_mb(tag)
        fl = parse_metrics(f"{RES}/oracle-fleurs-norm-{tag}.jsonl.gz")
        di = parse_metrics(f"{RES}/stream0-dict-norm-{tag}.jsonl.gz")
        am = parse_metrics(f"{RES}/oracle-ami-norm-{tag}.jsonl.gz")
        at = parse_metrics(f"{RES}/oracle-att20-norm-{tag}.jsonl.gz")
        ns = parse_metrics(f"{RES}/oracle-nonspeech-{tag}.jsonl.gz")
        if not (fl and di and am):
            continue

        g_rq_fl = parse_gate(rq_fleurs, f"{RES}/oracle-fleurs-norm-{tag}.jsonl.gz")
        g_rq_di = parse_gate(rq_dict,   f"{RES}/stream0-dict-norm-{tag}.jsonl.gz")
        g_rq_am = parse_gate(rq_ami,    f"{RES}/oracle-ami-norm-{tag}.jsonl.gz", block=r"AMI_([A-Za-z0-9]+)_")

        g_f16_fl = parse_gate(f16_fleurs, f"{RES}/oracle-fleurs-norm-{tag}.jsonl.gz")
        g_f16_di = parse_gate(f16_dict,   f"{RES}/stream0-dict-norm-{tag}.jsonl.gz")
        g_f16_am = parse_gate(f16_ami,    f"{RES}/oracle-ami-norm-{tag}.jsonl.gz", block=r"AMI_([A-Za-z0-9]+)_")

        rq_str  = "/".join(x[0] if x else "?" for x in (g_rq_fl, g_rq_di, g_rq_am))
        f16_str = "/".join(x[0] if x else "?" for x in (g_f16_fl, g_f16_di, g_f16_am))
        rows.append((mb, tag, bpw, fl, di, am, at, ns, rq_str, f16_str, g_rq_fl, g_rq_di, g_rq_am, g_f16_fl, g_f16_di, g_f16_am))

    rows.sort(key=lambda r: -r[0])
    for mb, tag, bpw, fl, di, am, at, ns, rq_str, f16_str, *_ in rows:
        at_w = f"{at['whisper'][0]:5.2f}" if at else "  ?  "
        ns_i = f"{ns['empty_ins']:2d}" if ns else " ?"
        print(f"{tag:16s} | {mb:6.1f} {bpw:4.2f} | "
              f"{fl['whisper'][0]:5.2f} {fl['plain'][0]:5.2f} {fl['pc'][0]:5.2f} | "
              f"{di['whisper'][0]:5.2f} {di['plain'][0]:5.2f} | "
              f"{am['whisper'][0]:5.2f} {am['plain'][0]:5.2f} | "
              f"{at_w} {ns_i} | "
              f"{rq_str:19s} | {f16_str:18s}")

    print("\n=== RAW (UNNORMALIZED) DIAGNOSTICS ===")
    for _, tag, *_ in rows:
        flr = parse_metrics(f"{RES}/oracle-fleurs-raw-{tag}.jsonl.gz")
        dir_ = parse_metrics(f"{RES}/stream0-dict-raw-{tag}.jsonl.gz")
        if flr and dir_:
            print(f"  {tag:16s}  FLEURS-raw W={flr['whisper'][0]:5.2f}% P={flr['plain'][0]:5.2f}% (halluc={flr['halluc_runs']})  "
                  f"DICT-raw W={dir_['whisper'][0]:5.2f}% P={dir_['plain'][0]:5.2f}% (halluc={dir_['halluc_runs']})")

    print("\n=== DETAILED PAIRED BOOTSTRAP CIs vs SHIPPED DESKTOP rqpw ===")
    for _, tag, _, _, _, _, _, _, rq_str, _, g_fl, g_di, g_am, *_ in rows:
        print(f"  {tag:16s} [{rq_str}]")
        if g_fl: print(f"    FLEURS: {g_fl[0]} {g_fl[1]}  CI(A-B)={g_fl[2]}")
        if g_di: print(f"    DICT:   {g_di[0]} {g_di[1]}  CI(A-B)={g_di[2]}")
        if g_am: print(f"    AMI:    {g_am[0]} {g_am[1]}  CI(A-B)={g_am[2]}")

if __name__ == "__main__":
    main()
