# /// script
# requires-python = ">=3.11"
# ///
"""Tacita against Hex end to end, on the same dictations in real time.

  run.py hex    --hex BIN --models DIR [--cpu] NAME
  run.py tacita --evaldaemon BIN [--gguf FILE] NAME

Hex: the release binary runs in an isolated home (its own X server, D-Bus,
runtime and data folder, as Hex's perf/ benches and Linux CI fixture do)
with HEX_AUDIO_FIXTURE standing in for the microphone. The fixture is every
dictation laid end to end the way experiments/evaldaemon feeds Tacita: 0.6 s
of the recording's own room tone, the recording, 0.3 s of room tone, then
digital silence. The microphone stays open (Hex's default), so the fixture
plays once from when Hex opens it; the driver sends `dictation start` as
each recording begins and `dictation stop --print` 0.3 s after it ends,
through the local API as the `hex` CLI does, and times the stop's reply.

Tacita: experiments/evaldaemon -speed 1 (the real daemon, the same
dictations, Stop 0.3 s after the audio, time from Stop to paste).

Both: CPU time and peak memory of the process tree (RSS, and amdgpu GTT and
VRAM from fdinfo), sampled every 0.25 s. Writes
experiments/results/hexbench/NAME.{jsonl.gz,txt}.
"""

import argparse
import array
import datetime
import gzip
import json
import os
import re
import shutil
import signal
import statistics
import subprocess
import sys
import threading
import time
import urllib.request
import wave
from pathlib import Path

RATE = 16000
LEAD, TRAIL = 0.6, 0.3  # evaldaemon: 6 lead blocks, -tail 0.3
GAP = 4.0  # silence after each Stop: longer than any reply on Vulkan (max 1.6 s), so Stops never slip
TICK = os.sysconf("SC_CLK_TCK")


def children(pid):
    kids = {}
    for d in os.listdir("/proc"):
        if d.isdigit():
            try:
                ppid = int(open(f"/proc/{d}/stat").read().rsplit(")", 1)[1].split()[1])
            except OSError:
                continue
            kids.setdefault(ppid, []).append(int(d))
    out, todo = [], [pid]
    while todo:
        p = todo.pop()
        out.append(p)
        todo += kids.get(p, [])
    return out


class Monitor(threading.Thread):
    """Samples a process tree: cumulative CPU per pid, summed RSS, GPU memory."""

    def __init__(self, pid):
        super().__init__(daemon=True)
        self.pid, self.stop = pid, threading.Event()
        self.cpu = {}  # pid -> last cumulative CPU seconds
        self.timeline = []  # (wall time, CPU seconds of the tree)
        self.rss = self.gtt = self.vram = 0

    def run(self):
        while not self.stop.is_set():
            rss = gtt = vram = 0
            clients = set()
            for p in children(self.pid):
                try:
                    f = open(f"/proc/{p}/stat").read().rsplit(")", 1)[1].split()
                    self.cpu[p] = (int(f[11]) + int(f[12])) / TICK
                    for line in open(f"/proc/{p}/status"):
                        if line.startswith("VmRSS:"):
                            rss += int(line.split()[1]) * 1024
                    for fd in os.listdir(f"/proc/{p}/fdinfo"):
                        info = open(f"/proc/{p}/fdinfo/{fd}").read()
                        m = re.search(r"drm-client-id:\s+(\d+)", info)
                        if not m or m.group(1) in clients:
                            continue
                        clients.add(m.group(1))
                        for key, val in re.findall(r"drm-memory-(gtt|vram):\s+(\d+) KiB", info):
                            if key == "gtt":
                                gtt += int(val) * 1024
                            else:
                                vram += int(val) * 1024
                except (OSError, ValueError, IndexError):
                    continue
            self.rss, self.gtt, self.vram = max(self.rss, rss), max(self.gtt, gtt), max(self.vram, vram)
            self.timeline.append((time.time(), sum(self.cpu.values())))
            time.sleep(0.25)

    def cpu_at(self, t):
        best = self.timeline[0][1]
        for at, c in self.timeline:
            if at > t:
                break
            best = c
        return best


def read_wav(path):
    with wave.open(str(path)) as w:
        assert w.getframerate() == RATE and w.getnchannels() == 1 and w.getsampwidth() == 2, path
        a = array.array("h")
        a.frombytes(w.readframes(w.getnframes()))
    return a


def loadavg():
    return " ".join(open("/proc/loadavg").read().split()[:3])


def run_hex(args, items, out):
    home = Path("data/hexbench/run") / args.name
    shutil.rmtree(home, ignore_errors=True)
    data = home / "hex-data"
    (data / "models").mkdir(parents=True)
    (home / "home").mkdir()
    (home / "run").mkdir(mode=0o700)
    for m in ("parakeet-unified-en-0.6b-Q8_0.gguf", "silero-vad-v6.2-F32.gguf"):
        os.link(Path(args.models) / m, data / "models" / m)
    # perf/'s hex-dictation profile, keeping Hex's default shortcuts: the
    # bench's F19/F18 have no key in Xvfb's keymap, and this X server is Hex's
    # own. The indicator is hidden: on Xvfb it renders on llvmpipe, about two
    # cores while recording, and evaldaemon runs Tacita without its overlay too.
    (data / "settings.json").write_text(json.dumps({
        "enable_on_launch": True, "release_microphone_while_idle": False, "sound_effects": False,
        "show_dock_icon": False, "paste_last_hotkey": None, "history_retention": "forever",
        "indicator_position": "hidden",
        "migrations": ["scrawl-capture-settings", "scrawl-routing-settings", "annotate-on-by-default",
                       "anomaly-hex-identity"]}))

    # The fixture and its schedule: (wav or None for warm-up, press s, stop s).
    pcm = array.array("h", bytes(int(3 * RATE) * 2))
    sched = []

    def add(rec, item):
        lead, trail = rec[:1600], rec[-1600:]
        for _ in range(round(LEAD * 10)):
            pcm.extend(lead)
        press = len(pcm) / RATE
        pcm.extend(rec)
        for _ in range(round(TRAIL * 10)):
            pcm.extend(trail)
        sched.append((item, press, len(pcm) / RATE))
        pcm.extend(array.array("h", bytes(int(GAP * RATE) * 2)))

    # One warm-up dictation, as Hex's own dictation bench does in setup.
    add(read_wav(args.warmup), None)
    for it in items:
        add(read_wav(it["wav"]), it)
    pcm.extend(array.array("h", bytes(15 * RATE * 2)))
    fixture = home / "fixture.wav"
    with wave.open(str(fixture), "wb") as w:
        w.setnchannels(1), w.setsampwidth(2), w.setframerate(RATE)
        w.writeframes(pcm.tobytes())

    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("HEX_", "WGPU_", "RUNE_", "WAYLAND_", "DBUS_", "XDG_", "GGML_"))
           and k not in ("DISPLAY", "XAUTHORITY", "HF_HOME", "RUST_LOG")}
    env.update(HOME=str((home / "home").resolve()), XDG_RUNTIME_DIR=str((home / "run").resolve()),
               HEX_APPLICATION_SUPPORT_DIR=str(data.resolve()), HEX_DISABLE_UPDATES="1",
               HF_HUB_CACHE=str((home / "home/hf").resolve()), HEX_AUDIO_FIXTURE=str(fixture.resolve()),
               GDK_BACKEND="x11", NO_COLOR="1")
    if args.cpu:
        env["GGML_VK_VISIBLE_DEVICES"] = ""  # as Hex's Linux CI fixture forces the CPU
    applog = open(home / "app.out", "w")
    proc = subprocess.Popen(["xvfb-run", "-a", "dbus-run-session", "--", str(Path(args.hex).resolve()), "app",
                             "--hidden"], env=env, stdout=applog, stderr=subprocess.STDOUT, start_new_session=True)
    try:
        log = data / "logs" / "process.log"
        deadline = time.time() + 120
        t0 = None
        while t0 is None:
            if time.time() > deadline or proc.poll() is not None:
                raise SystemExit(f"Hex never opened its fixture; see {home}/app.out")
            time.sleep(0.02)
            if log.exists():
                m = re.findall(r"^(\S+Z).*HEX_AUDIO_FIXTURE replaces the microphone", log.read_text(), re.M)
                if m:
                    t0 = datetime.datetime.fromisoformat(m[-1]).timestamp()
        api = json.loads((data / "local-api.json").read_text())
        mon = Monitor(api["pid"])
        mon.start()
        backend = re.search(r'loaded local transcription model backend="(\w+)" device="([^"]*)"', log.read_text())

        def control(**cmd):
            req = urllib.request.Request(f"http://127.0.0.1:{api['port']}/control",
                                         data=json.dumps({"version": 4, **cmd}).encode(),
                                         headers={"authorization": f"Bearer {api['token']}",
                                                  "content-type": "application/json"})
            return json.load(urllib.request.urlopen(req, timeout=120))

        def until(t):
            d = t0 + t - time.time()
            if d > 0:
                time.sleep(d)
            return time.time() - (t0 + t)  # how late

        results, load0, span = [], loadavg(), []
        for item, press, stop in sched:
            late = until(press)
            r = control(command="dictation", action="start")
            if r.get("status") != "done":
                raise SystemExit(f"start answered {r}")
            late = max(late, until(stop))
            sent = time.perf_counter()
            sent_wall = time.time()
            r = control(command="dictation", action="stop", print=True)
            lat = time.perf_counter() - sent
            if item is None:
                print(f"warm-up: {lat:.2f}s {r.get('status')}", flush=True)
                continue
            span.append((t0 + press, sent_wall + lat))
            hyp = r.get("text", "") if r.get("status") == "transcript" else ""
            res = {"wav": item["wav"], "ref": item["reference"], "seconds": item["seconds"], "hyp": hyp,
                   "latency": lat, "status": r.get("status"), "late": late}
            results.append(res)
            print(f"{Path(item['wav']).name} latency={lat:.2f}s late={late * 1000:.0f}ms status={r.get('status')}",
                  flush=True)
        time.sleep(0.5)
        mon.stop.set()
        mon.join()
        # Each dictation's source (stream, offline, fallback) as Hex logs it.
        srcs = re.findall(r'source="?(\w+)', log.read_text())
        info = {"engine": f"Hex 3.5.2 {backend.group(1)} ({backend.group(2)})" if backend else "Hex 3.5.2",
                "sources": {s: srcs[1:].count(s) for s in set(srcs[1:])}}
        return results, mon, span, load0, info
    finally:
        os.killpg(proc.pid, signal.SIGTERM)
        try:
            proc.wait(10)
        except subprocess.TimeoutExpired:
            os.killpg(proc.pid, signal.SIGKILL)
        # D-Bus-activated helpers (portals, gvfsd, at-spi) outlive the
        # session bus; they carry this home's runtime directory.
        mark = f"XDG_RUNTIME_DIR={(home / 'run').resolve()}".encode()
        for p in filter(str.isdigit, os.listdir("/proc")):
            try:
                if mark in open(f"/proc/{p}/environ", "rb").read().split(b"\0"):
                    os.kill(int(p), signal.SIGTERM)
            except OSError:
                pass
        for m in ("doc", "gvfs"):
            subprocess.run(["fusermount3", "-uz", str((home / "run" / m).resolve())], check=False,
                           stderr=subprocess.DEVNULL)


def run_tacita(args, items, out):
    tmp = Path("data/hexbench/run") / args.name
    shutil.rmtree(tmp, ignore_errors=True)
    tmp.mkdir(parents=True)
    env = dict(os.environ)
    env.pop("EVAL_GGUF", None)
    if args.gguf:
        env["EVAL_GGUF"] = str(Path(args.gguf).resolve())
    cmd = [args.evaldaemon, "-speed", "1", "-tail", str(TRAIL), "-out", str(tmp / "out.jsonl"),
           "-log", str(tmp / "daemon.log")]
    if args.n:
        cmd += ["-n", str(args.n)]
    load0 = loadavg()
    stdout = open(tmp / "stdout.txt", "w")
    proc = subprocess.Popen(cmd, env=env, stdout=stdout, stderr=subprocess.STDOUT)
    mon = Monitor(proc.pid)
    mon.start()
    proc.wait()
    mon.stop.set()
    mon.join()
    if proc.returncode:
        raise SystemExit(f"evaldaemon failed; see {tmp}/stdout.txt")
    results = [json.loads(l) for l in open(tmp / "out.jsonl")]
    # The span the dictations ran in: the first press (the daemon log's first
    # "===" line) to the process's end.
    day = datetime.date.today()
    first = next(l for l in open(tmp / "daemon.log") if " === " in l)
    t = datetime.datetime.combine(day, datetime.time.fromisoformat(first.split()[0])).timestamp()
    span = [(t, mon.timeline[-1][0])]
    engine = "Tacita " + ("Vulkan (transcribe.cpp)" if args.gguf else "sherpa-onnx CPU")
    return results, mon, span, load0, {"engine": engine, "version": subprocess.run(
        ["git", "describe", "--always", "--dirty"], capture_output=True, text=True).stdout.strip()}


def pct(xs, p):  # evaldaemon's convention
    xs = sorted(xs)
    return xs[min(len(xs) - 1, len(xs) * p // 100)]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("app", choices=["hex", "tacita"])
    ap.add_argument("name")
    ap.add_argument("--manifest", default="data/dictation-bench/dict/manifest.json")
    ap.add_argument("-n", type=int, default=0)
    ap.add_argument("--hex", default="data/hexbench/bin/hex-3.5.2-linux-x64")
    ap.add_argument("--models", default="data/hexbench/models")
    ap.add_argument("--warmup", default="data/dictation-bench/utt/fleurs-0000.wav")
    ap.add_argument("--cpu", action="store_true")
    ap.add_argument("--evaldaemon", default="data/vulkan/bin/evaldaemon-vk")
    ap.add_argument("--gguf", default="")
    args = ap.parse_args()
    items = json.load(open(args.manifest))
    if args.n:
        items = items[: args.n]
    out = Path("experiments/results/hexbench")
    out.mkdir(parents=True, exist_ok=True)
    started = datetime.datetime.now().isoformat(timespec="seconds")
    results, mon, span, load0, info = (run_hex if args.app == "hex" else run_tacita)(args, items, out)
    with gzip.open(out / f"{args.name}.jsonl.gz", "wt") as f:
        for r in results:
            f.write(json.dumps(r) + "\n")
    audio = sum(r["seconds"] for r in results)
    lats = [r["latency"] for r in results if r.get("hyp")]
    cpu = mon.cpu_at(span[-1][1]) - mon.cpu_at(span[0][0])
    wall = span[-1][1] - span[0][0]
    lines = [
        f"# {started} {' '.join(sys.argv[1:])}",
        f"engine: {json.dumps(info)}",
        f"dictations: {len(results)} ({audio:.1f} s of audio), text for {len(lats)}",
        f"stop to text: p50 {pct(lats, 50):.3f} s, p90 {pct(lats, 90):.3f} s, max {max(lats):.3f} s, mean {statistics.mean(lats):.3f} s",
        f"cpu: {cpu:.1f} s over {wall:.0f} s from the first press to the last text, {cpu / audio:.3f} CPU-s per audio-s",
        f"peak memory: RSS {mon.rss / 2**30:.2f} GiB, GTT {mon.gtt / 2**30:.2f} GiB, VRAM {mon.vram / 2**30:.2f} GiB",
        f"load before {load0}, after {loadavg()}",
    ]
    if args.app == "hex":
        lines.append(f"max lateness of a press or stop: {max(r['late'] for r in results) * 1000:.0f} ms")
    (out / f"{args.name}.txt").write_text("\n".join(lines) + "\n")
    print("\n".join(lines))


if __name__ == "__main__":
    main()
