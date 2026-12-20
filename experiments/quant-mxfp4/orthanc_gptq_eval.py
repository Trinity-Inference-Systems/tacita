#!/usr/bin/env python3
import gzip, os, shutil, subprocess, sys, time

HOME  = os.path.expanduser('~')
BASE  = f'{HOME}/tacita-phase0'
BENCH = f'{BASE}/gpubench-v060-cuda'
MODS  = f'{BASE}/models-gptq'
OUT   = f'{BASE}/results-sweep'

THREADS = os.environ.get('TACITA_EVAL_THREADS', '8')

FLEURS    = 'data/dictation-bench/utt/manifest.json'
DICT      = 'data/dictation-bench/dict/manifest.json'
AMI       = 'data/english-bench/compare/ami-sub.json'
ATT20     = 'data/vad-bench/att20/manifest.json'
NONSPEECH = 'data/vad-bench/nonspeech/manifest.json'

SUITES = [
    ('oracle-fleurs-norm', ['-norm', '-mode', 'oracle', '-repeat', '1', FLEURS]),
    ('stream0-dict-norm',  ['-norm', '-mode', 'stream', '-speed', '0', '-repeat', '1', DICT]),
    ('oracle-ami-norm',    ['-norm', '-mode', 'oracle', '-repeat', '1', AMI]),
    ('oracle-fleurs-raw',  ['-mode', 'oracle', '-repeat', '1', FLEURS]),
    ('stream0-dict-raw',   ['-mode', 'stream', '-speed', '0', '-repeat', '1', DICT]),
    ('oracle-att20-norm',  ['-norm', '-mode', 'oracle', '-repeat', '1', ATT20]),
    ('oracle-nonspeech',   ['-norm', '-mode', 'oracle', '-repeat', '1', NONSPEECH]),
]

for src_tag in sys.argv[1:]:
    out_tag = src_tag + '-w4a8'
    mpath = f'{MODS}/parakeet-unified-en-0.6b-{src_tag}.gguf'
    sz = os.path.getsize(mpath) / (1024 * 1024)
    qf_dst = f'{OUT}/quant-{out_tag}.txt'
    if not os.path.exists(qf_dst):
        open(qf_dst, 'w').write(f'wrote {mpath}: {sz:.1f} MB ({sz*8/589.0:.2f} bpw)\n')
    t0 = time.time()
    print(f'==> CPU-W4A8({THREADS}t) {out_tag:26s} ({sz:6.1f} MB) running 7 suites...', flush=True)
    for sname, args in SUITES:
        out_gz  = f'{OUT}/{sname}-{out_tag}.jsonl.gz'
        out_txt = f'{OUT}/{sname}-{out_tag}.txt'
        if os.path.exists(out_gz) and os.path.exists(out_txt):
            continue
        tmp = f'{OUT}/{sname}-{out_tag}.jsonl'
        res = subprocess.run([BENCH, '-engine', 'tcpp', '-backend', 'cpu', '-threads', THREADS,
                              '-model', mpath, '-hyp', tmp] + args,
                             cwd=f'{BASE}/repo', capture_output=True, text=True, check=True)
        with open(tmp, 'rb') as fi, gzip.open(out_gz, 'wb') as fo:
            shutil.copyfileobj(fi, fo)
        os.remove(tmp)
        open(out_txt, 'w').write(res.stdout + res.stderr)
    parts = []
    for sname in ('oracle-fleurs-norm', 'stream0-dict-norm', 'oracle-ami-norm', 'oracle-att20-norm'):
        txt = open(f'{OUT}/{sname}-{out_tag}.txt').read()
        w = '?'
        for line in txt.splitlines():
            if 'plainWER=' in line:
                for tok in line.split():
                    if tok.startswith('plainWER='):
                        w = tok.split('=', 1)[1]
        parts.append(f'{sname.split("-")[1]}={w}')
    print(f'    DONE {out_tag:26s} ({sz:6.1f} MB, {time.time()-t0:.0f}s): ' + '  '.join(parts), flush=True)
