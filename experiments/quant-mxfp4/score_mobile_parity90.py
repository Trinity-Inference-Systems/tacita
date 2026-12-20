#!/usr/bin/env python3
"""
Canonical 4-backend mobile accuracy + clip-by-clip parity + hardware telemetry scorer.
Compares:
  1. orthanc x86_64 W4A8 CPU (reference)
  2. Pixel 8 Tensor G3 ARM64 NEON W4A8 CPU
  3. iPhone 17 Pro A19 Pro ARM64 CPU (W4A8, dotprod+i8mm+fp16)
  4. iPhone 17 Pro A19 Pro Apple Metal GPU (W4A16)
Across 90 parity clips (50 noisy AMI + 20 FLEURS + 10 quiet -20 dB FLEURS + 10 non-speech)
plus 5-point utterance latency curve (2.0s / 4.3s / 7.0s / 9.9s / 15.6s) and thread sweep.
"""
import collections, json, os, re, sys

# Import Tacita's canonical WER normalizer
sys.path.insert(0, os.path.abspath("experiments/eval"))
try:
    from metrics import whisper_norm, plain_norm, word_errors
except Exception:
    # Fallback to calling wer_normalized.py helper or standard Whisper normalization
    whisper_norm = None

CORPUS_META = json.load(open("data/mobile-phase0/mobile-corpus-95/manifest.json"))
REF_BY_KEY = {(m["suite"], m["clip"]): m.get("reference", "") for m in CORPUS_META}

def norm_simple(s: str) -> str:
    s = s.lower().strip()
    s = re.sub(r"[^a-z0-9'\s]", " ", s)
    return " ".join(s.split())

def levenshtein_words(ref_w, hyp_w):
    n, m = len(ref_w), len(hyp_w)
    if n == 0:
        return m
    if m == 0:
        return n
    prev = list(range(m + 1))
    for i in range(1, n + 1):
        cur = [i] + [0] * m
        rw = ref_w[i - 1]
        for j in range(1, m + 1):
            cost = 0 if rw == hyp_w[j - 1] else 1
            cur[j] = min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + cost)
        prev = cur
    return prev[m]

def score_suite(hyps_by_clip, suite_name):
    clips = [m["clip"] for m in CORPUS_META if m["suite"] == suite_name]
    if suite_name == "nonspeech":
        halluc = sum(1 for c in clips if norm_simple(hyps_by_clip.get(c, "")) != "")
        return {"n": len(clips), "halluc": halluc}
    errs, words, present = 0, 0, 0
    for c in clips:
        if c not in hyps_by_clip:
            continue
        present += 1
        r = norm_simple(REF_BY_KEY[(suite_name, c)]).split()
        h = norm_simple(hyps_by_clip[c]).split()
        errs += levenshtein_words(r, h)
        words += len(r)
    return {"n": present, "errs": errs, "words": words, "wer": (100.0 * errs / words) if words else 0.0}

def load_orthanc_ref(tag):
    out = {}
    for fn in (f"data/mobile-phase0/results-ref90/ref80-{tag}.jsonl",
               f"data/mobile-phase0/results-ref90/refns10-{tag}.jsonl"):
        if not os.path.exists(fn):
            continue
        for line in open(fn):
            d = json.loads(line)
            wav = d["wav"]
            suite = os.path.basename(os.path.dirname(wav))
            clip = os.path.basename(wav)
            out[(suite, clip)] = d.get("hyp", "")
    return out

def load_pixel8_hyps(tag):
    out = {}
    for fn in (f"data/mobile-phase0/results-pixel8-parity90/p8-parity80-{tag}.jsonl",
               f"data/mobile-phase0/results-pixel8-parity90/p8-parityns10-{tag}.jsonl"):
        if not os.path.exists(fn):
            continue
        for line in open(fn):
            d = json.loads(line)
            wav = d["wav"]
            suite = os.path.basename(os.path.dirname(wav))
            clip = os.path.basename(wav)
            out[(suite, clip)] = d.get("hyp", "")
    return out

def load_iphone_hyps(path):
    # group by (model, label) -> {(suite, clip): rec}
    grouped = collections.defaultdict(dict)
    if not os.path.exists(path):
        return grouped
    for line in open(path):
        line = line.strip()
        if not line:
            continue
        d = json.loads(line)
        grouped[(d["model"], d["label"])][(d["suite"], d["clip"])] = d
    return grouped

def diff_vs_ref(cand_map, ref_map, suite):
    clips = [m["clip"] for m in CORPUS_META if m["suite"] == suite]
    diffs, total = 0, 0
    for c in clips:
        if (suite, c) in cand_map and (suite, c) in ref_map:
            total += 1
            if norm_simple(cand_map[(suite, c)]) != norm_simple(ref_map[(suite, c)]):
                diffs += 1
    return diffs, total

def main():
    iph = load_iphone_hyps("data/mobile-phase0/results-iphone17pro/iphone_full_hyps.jsonl")
    model_tags = [
        ("01-Q8_0.gguf",         "01-Q8_0",         "Q8_0"),
        ("02-Q6_K.gguf",         "02-Q6_K",         None),
        ("03-Q5_K.gguf",         "03-Q5_K",         None),
        ("04-Q4_K.gguf",         "04-Q4_K",         "Q4_K"),
        ("05-Q4_0.gguf",         "05-Q4_0",         None),
        ("06-UD-Q4_0-Q8.gguf",   "06-UD-Q4_0-Q8",   "UD-Q4_0-Q8"),
        ("07-MXFP4-pw.gguf",     "07-MXFP4-pw",     "MXFP4-pw"),
        ("08-UD-MXFP4-Q6.gguf",  "08-UD-MXFP4-Q6",  "UD-MXFP4-Q6"),
        ("09-UD-MXFP4-Q8.gguf",  "09-UD-MXFP4-Q8",  "UD-MXFP4-Q8"),
        ("10-IQ4_XS-im.gguf",    "10-IQ4_XS-im",    "IQ4_XS"),
        ("11-IQ4_NL-im.gguf",    "11-IQ4_NL-im",    None),
        ("12-UD-IQ4_XS-Q8.gguf", "12-UD-IQ4_XS-Q8", None),
        ("13-UD-IQ3_S-Q6.gguf",  "13-UD-IQ3_S-Q6",  None),
    ]

    print("=== 4-BACKEND ACCURACY & CLIP-BY-CLIP PARITY AUDIT (AMI50 + FLEURS20 + ATT20_10 + NONSPEECH10) ===")
    print(f"{'MODEL':18s} | {'BACKEND':14s} | {'AMI50':>6s} {'FL20':>6s} {'ATT20':>6s} {'NS':>2s} | {'DIFF vs x86 (AMI/FL/ATT)':>24s} | {'RTF':>6s} {'p50s':>5s} {'physMB':>6s}")
    print("-" * 115)

    for mfile, ref_tag, p8_tag in model_tags:
        ref = load_orthanc_ref(ref_tag)
        if ref:
            s_ami = score_suite({c: t for (s, c), t in ref.items() if s == "ami50"}, "ami50")
            s_fl  = score_suite({c: t for (s, c), t in ref.items() if s == "fleurs20"}, "fleurs20")
            s_att = score_suite({c: t for (s, c), t in ref.items() if s == "att20"}, "att20")
            s_ns  = score_suite({c: t for (s, c), t in ref.items() if s == "nonspeech"}, "nonspeech")
            print(f"{ref_tag:18s} | {'orthanc-x86':14s} | {s_ami['wer']:5.2f}% {s_fl['wer']:5.2f}% {s_att['wer']:5.2f}% {s_ns['halluc']:2d} | {'(reference)':>24s} | {'-':>6s} {'-':>5s} {'-':>6s}")

        for label, short_bk in (("FULL-Metal-W4A16", "iP17-Metal16"), ("FULL-CPU-W4A8-4t", "iP17-CPU4t")):
            recs = iph.get((mfile, label))
            if not recs:
                continue
            tmap = {k: v["text"] for k, v in recs.items()}
            s_ami = score_suite({c: t for (s, c), t in tmap.items() if s == "ami50"}, "ami50")
            s_fl  = score_suite({c: t for (s, c), t in tmap.items() if s == "fleurs20"}, "fleurs20")
            s_att = score_suite({c: t for (s, c), t in tmap.items() if s == "att20"}, "att20")
            s_ns  = score_suite({c: t for (s, c), t in tmap.items() if s == "nonspeech"}, "nonspeech")
            da, ta = diff_vs_ref(tmap, ref, "ami50")
            df, tf = diff_vs_ref(tmap, ref, "fleurs20")
            dq, tq = diff_vs_ref(tmap, ref, "att20")
            tot_a = sum(v["audio_s"] for v in recs.values())
            tot_l = sum(v["lat_s"] for v in recs.values())
            fl_lats = sorted(v["lat_s"] for (s, _), v in recs.items() if s == "fleurs20")
            p50 = fl_lats[len(fl_lats)//2] if fl_lats else 0.0
            peak_p = max(v["phys_mb"] for v in recs.values())
            dstr = f"{da:2d}/{ta}  {df:2d}/{tf}  {dq:2d}/{tq}"
            print(f"{ref_tag:18s} | {short_bk:14s} | {s_ami['wer']:5.2f}% {s_fl['wer']:5.2f}% {s_att['wer']:5.2f}% {s_ns['halluc']:2d} | {dstr:>24s} | {tot_l/tot_a:6.4f} {p50:5.3f} {peak_p:6.1f}")

        if p8_tag:
            p8 = load_pixel8_hyps(p8_tag)
            if p8:
                s_ami = score_suite({c: t for (s, c), t in p8.items() if s == "ami50"}, "ami50")
                s_fl  = score_suite({c: t for (s, c), t in p8.items() if s == "fleurs20"}, "fleurs20")
                s_att = score_suite({c: t for (s, c), t in p8.items() if s == "att20"}, "att20")
                s_ns  = score_suite({c: t for (s, c), t in p8.items() if s == "nonspeech"}, "nonspeech")
                da, ta = diff_vs_ref(p8, ref, "ami50")
                df, tf = diff_vs_ref(p8, ref, "fleurs20")
                dq, tq = diff_vs_ref(p8, ref, "att20")
                dstr = f"{da:2d}/{ta}  {df:2d}/{tf}  {dq:2d}/{tq}"
                print(f"{ref_tag:18s} | {'Pixel8-NEON4t':14s} | {s_ami['wer']:5.2f}% {s_fl['wer']:5.2f}% {s_att['wer']:5.2f}% {s_ns['halluc']:2d} | {dstr:>24s} | {'-':>6s} {'-':>5s} {'-':>6s}")

    # Utterance latency curve table on iPhone 17 Pro
    print("\n=== IPHONE 17 PRO STOP-TO-TEXT UTTERANCE LATENCY CURVE (ms) ===")
    curve_clips = ["00_2.0s.wav", "01_4.3s.wav", "02_7.0s.wav", "03_9.9s.wav", "04_15.6s.wav"]
    print(f"{'MODEL':18s} | {'BACKEND':14s} | {'2.0s':>7s} {'4.3s':>7s} {'7.0s':>7s} {'9.9s':>7s} {'15.6s':>7s} | {'FL20 RTF':>8s} {'enc/dec ms':>11s}")
    print("-" * 100)
    for mfile, ref_tag, _ in model_tags:
        for label, short_bk in (("FULL-Metal-W4A16", "iP17-Metal16"), ("FULL-CPU-W4A8-4t", "iP17-CPU4t")):
            recs = iph.get((mfile, label))
            if not recs:
                continue
            vals = []
            for c in curve_clips:
                r = recs.get(("curve", c))
                vals.append(f"{r['lat_s']*1000:5.0f}ms" if r else "   -   ")
            fl = [v for (s, _), v in recs.items() if s == "fleurs20"]
            fl_rtf = sum(v["lat_s"] for v in fl) / max(sum(v["audio_s"] for v in fl), 0.001) if fl else 0
            enc = sum(v["encode_ms"] for v in fl) / max(len(fl), 1)
            dec = sum(v["decode_ms"] for v in fl) / max(len(fl), 1)
            print(f"{ref_tag:18s} | {short_bk:14s} | " + " ".join(vals) + f" | {fl_rtf:8.4f} {enc:4.0f}/{dec:<4.0f}ms")

    # Thermal anchor drift check
    print("\n=== THERMAL ANCHOR CHECK (01-Q8_0 START vs END) ===")
    for s_lbl, e_lbl, name in (("FULL-Metal-W4A16", "ANCHOR-END-Metal-W4A16", "Metal-W4A16"),
                               ("FULL-CPU-W4A8-4t", "ANCHOR-END-CPU-W4A8-4t", "CPU-W4A8-4t")):
        sr = iph.get(("01-Q8_0.gguf", s_lbl), {})
        er = iph.get(("01-Q8_0.gguf", e_lbl), {})
        if sr and er:
            s_fl = [v for (s, _), v in sr.items() if s == "fleurs20"]
            e_fl = [v for (s, _), v in er.items() if s == "fleurs20"]
            if s_fl and e_fl:
                s_rtf = sum(v["lat_s"] for v in s_fl) / sum(v["audio_s"] for v in s_fl)
                e_rtf = sum(v["lat_s"] for v in e_fl) / sum(v["audio_s"] for v in e_fl)
                drift = 100.0 * (e_rtf - s_rtf) / s_rtf
                print(f"  {name:14s}: start_rtf={s_rtf:.4f} -> end_rtf={e_rtf:.4f} (drift={drift:+.2f}%)")

    # Thread sweep table
    t_iph = load_iphone_hyps("data/mobile-phase0/results-iphone17pro/iphone_threads_hyps.jsonl")
    if t_iph:
        print("\n=== IPHONE 17 PRO A19 PRO CPU THREAD SWEEP (fleurs20, 188.6s) ===")
        for (mfile, label), recs in sorted(t_iph.items()):
            tot_a = sum(v["audio_s"] for v in recs.values())
            tot_l = sum(v["lat_s"] for v in recs.values())
            lats = sorted(v["lat_s"] for v in recs.values())
            print(f"  {mfile:22s} {label:16s}: rtf={tot_l/tot_a:.4f} p50={lats[len(lats)//2]:.3f}s p90={lats[int(len(lats)*0.9)]:.3f}s")

if __name__ == "__main__":
    main()
