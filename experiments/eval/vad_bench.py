# /// script
# requires-python = ">=3.11"
# dependencies = ["numpy", "scipy", "soundfile"]
# ///
"""Build data/vad-bench: the 24 dictations made quiet or whispered, and
captures without speech, for the VAD threshold comparison.

Run from the repository root after data/dictation-bench exists and ESC-50
is unpacked in data/vad-bench/source (see experiments/README.md).
"""
import json
from pathlib import Path

import numpy as np
import soundfile as sf
from scipy.linalg import solve_toeplitz
from scipy.signal import butter, lfilter, resample_poly, sosfilt

RATE = 16000
SRC = "data/dictation-bench/dict/manifest.json"
OUT = Path("data/vad-bench")
rng = np.random.default_rng(6)


def db(x):
    return 10 ** (x / 20)


def pink(n, rms):
    spec = np.fft.rfft(rng.standard_normal(n))
    f = np.fft.rfftfreq(n, 1 / RATE)
    spec[1:] /= np.sqrt(f[1:])
    spec[0] = 0
    x = np.fft.irfft(spec, n)
    return x * rms / np.sqrt(np.mean(x**2))


def whisper(x, order=18, frame=512, hop=256):
    """Replace the voice source with noise under the same LPC envelope,
    as a whisper does, keeping each frame's energy."""
    win = np.hanning(frame + 1)[:-1]
    out = np.zeros(len(x) + frame)
    pad = np.concatenate([x, np.zeros(frame)])
    for i in range(0, len(x), hop):
        seg = pad[i : i + frame]
        e = np.sqrt(np.mean(seg**2))
        if e < 1e-6:
            continue
        w = seg * win
        r = np.correlate(w, w, "full")[frame - 1 : frame + order]
        r[0] *= 1 + 1e-6
        a = solve_toeplitz(r[:order], r[1 : order + 1])
        y = lfilter([1.0], np.concatenate([[1.0], -a]), rng.standard_normal(frame))
        out[i : i + frame] += win * y * e / np.sqrt(np.mean(y**2))
    hp = butter(4, 250, "highpass", fs=RATE, output="sos")
    return sosfilt(hp, out[: len(x)])


def write(path, x, items, ref, kind):
    path.parent.mkdir(parents=True, exist_ok=True)
    x = np.clip(x, -1, 1).astype(np.float32)
    sf.write(path, x, RATE, subtype="FLOAT")
    items.append({"wav": str(path), "reference": ref, "seconds": round(len(x) / RATE, 3), "kind": kind,
                  "peak_dbfs": round(float(20 * np.log10(np.abs(x).max() + 1e-12)), 1)})


def speech_sets(src):
    sets = {"att20": (-20, False), "att30": (-30, False), "whisper": (0, True), "whisper20": (-20, True)}
    for name, (gain, whispered) in sets.items():
        items = []
        for it in src:
            x, rate = sf.read(it["wav"], dtype="float64")
            assert rate == RATE
            if whispered:
                x = whisper(x)
            # Restore the room floor that digital attenuation removes: the
            # dictations' own sits near -82 dBFS.
            x = x * db(gain) + pink(len(x), db(-80))
            write(OUT / name / Path(it["wav"]).name, x, items, it["reference"], name)
        json.dump(items, open(OUT / name / "manifest.json", "w"), indent=1)


def room_tone(n):
    """Real room tone: the quietest 0.3 s of FLEURS utterances (the
    dictations' inserted pauses are synthetic), crossfaded end to end."""
    utts = sorted(Path("data/dictation-bench/utt").glob("*.wav"))
    pieces = []
    for p in utts[::7]:
        x, _ = sf.read(p, dtype="float64")
        w = int(0.3 * RATE)
        if len(x) < 2 * w:
            continue
        e = np.convolve(x**2, np.ones(w), "valid")[::160]
        k = int(np.argmin(e)) * 160
        pieces.append(x[k : k + w])
        if sum(len(q) for q in pieces) > n + RATE:
            break
    fade = 480
    ramp = np.linspace(0, 1, fade)
    out = pieces[0]
    for q in pieces[1:]:
        out = np.concatenate([out[:-fade], out[-fade:] * ramp[::-1] + q[:fade] * ramp, q[fade:]])
    return out[:n]


def keys(n, peak, floor):
    """Typing: key down and up clicks, decaying resonant noise bursts in
    word-length runs."""
    x = pink(n, floor)
    bp = butter(2, [1500, 6000], "bandpass", fs=RATE, output="sos")
    t = int(0.3 * RATE)
    while t < n - RATE // 4:
        for _ in range(rng.integers(3, 8)):
            for off, amp in ((0, 1.0), (int(rng.uniform(0.06, 0.12) * RATE), 0.6)):
                m = int(0.02 * RATE)
                burst = sosfilt(bp, rng.standard_normal(m)) * np.exp(-np.arange(m) / (rng.uniform(0.002, 0.006) * RATE))
                burst *= amp * peak / np.abs(burst).max()
                s = t + off
                x[s : s + m] += burst[: max(0, min(m, n - s))]
            t += int(rng.uniform(0.12, 0.3) * RATE)
        t += int(rng.uniform(0.4, 0.9) * RATE)
    return x


def breaths(n, level, floor, click=0.0):
    """Two breaths: band-passed noise under a smooth swell."""
    x = pink(n, floor)
    bp = butter(2, [300, 2500], "bandpass", fs=RATE, output="sos")
    for start in (0.8, 3.4):
        m = int(rng.uniform(0.5, 0.9) * RATE)
        b = sosfilt(bp, rng.standard_normal(m))
        b *= np.sin(np.linspace(0, np.pi, m)) ** 2
        b *= level / np.sqrt(np.mean(b**2))
        s = int(start * RATE)
        x[s : s + m] += b
    if click:
        x += keys(n, click, 0) * (np.arange(n) > 5 * RATE)
    return x


def nonspeech():
    n = 6 * RATE
    items = []
    out = OUT / "nonspeech"
    write(out / "silence-a.wav", np.zeros(n), items, "", "digital silence")
    write(out / "silence-b.wav", np.zeros(2 * n), items, "", "digital silence")
    tone = room_tone(n)
    for gain in (0, 30):
        write(out / f"room-{gain:+d}dB.wav", tone * db(gain), items, "", f"FLEURS room tone {gain:+d} dB")
    for level in (-70, -60, -50, -40):
        write(out / f"pink{level}.wav", pink(n, db(level)), items, "", f"pink noise {level} dBFS RMS")
    for peak in (-30, -20, -12, -6):
        write(out / f"keys{peak}.wav", keys(n, db(peak), db(-60)), items, "", f"typing, click peak {peak} dBFS")
    for level in (-40, -30, -20):
        write(out / f"breath{level}.wav", breaths(n, db(level), db(-60)), items, "", f"breaths {level} dBFS RMS")
    write(out / "breath-keys.wav", breaths(n, db(-30), db(-60), db(-12)), items, "", "breaths then typing")
    t = np.arange(n) / RATE
    hum = sum(db(-40 - 6 * k) * np.sin(2 * np.pi * 50 * (k + 1) * t) for k in range(4))
    write(out / "hum.wav", hum + pink(n, db(-55)), items, "", "mains hum -40 dBFS + pink -55")
    brown = np.cumsum(rng.standard_normal(n))
    brown = sosfilt(butter(2, 20, "highpass", fs=RATE, output="sos"), brown)
    write(out / "fan.wav", brown * db(-40) / np.sqrt(np.mean(brown**2)), items, "", "fan rumble -40 dBFS RMS")
    json.dump(items, open(out / "manifest.json", "w"), indent=1)


ESC = Path("data/vad-bench/source/ESC-50-master")
ESC_CLASSES = ["breathing", "coughing", "sneezing", "laughing", "snoring", "keyboard_typing", "mouse_click",
               "drinking_sipping", "door_wood_knock", "clock_tick", "footsteps", "clapping"]


def esc50(per=4):
    """Recorded sounds a dictation microphone hears: the first clips of
    each class in ESC-50 (CC BY-NC 3.0), at their recorded level."""
    items = []
    out = OUT / "esc50"
    taken = {c: 0 for c in ESC_CLASSES}
    for line in sorted(open(ESC / "meta/esc50.csv").read().splitlines()[1:]):
        name, _, _, cls = line.split(",")[:4]
        if cls not in taken or taken[cls] >= per:
            continue
        taken[cls] += 1
        x, rate = sf.read(ESC / "audio" / name, dtype="float64")
        x = resample_poly(x, RATE, rate)
        write(out / f"{cls}-{taken[cls]}.wav", x, items, "", cls)
    json.dump(items, open(out / "manifest.json", "w"), indent=1)


def single_sets():
    """The 96 single utterances 20 and 30 dB quieter, and 20 dB quieter
    with one full-scale 2 ms click (a desk tap), for the level
    normalization comparison."""
    src = json.load(open("data/dictation-bench/single/manifest.json"))
    for name, gain, click in (("single-att20", -20, False), ("single-att30", -30, False), ("single-click", -20, True)):
        items = []
        for it in src:
            x, _ = sf.read(it["wav"], dtype="float64")
            x = x * db(gain) + pink(len(x), db(-80))
            if click:
                at = int(rng.integers(0, len(x) - 32))
                x[at : at + 32] += db(-1) * np.hanning(32) * np.sign(rng.standard_normal(32))
            write(OUT / name / Path(it["wav"]).name, x, items, it["reference"], name)
        json.dump(items, open(OUT / name / "manifest.json", "w"), indent=1)


src = json.load(open(SRC))
speech_sets(src)
nonspeech()
esc50()
single_sets()
for m in sorted(OUT.glob("*/manifest.json")):
    m = json.load(open(m))
    print(m[0]["wav"].rsplit("/", 1)[0], len(m), "items, peak", min(i["peak_dbfs"] for i in m), "to",
          max(i["peak_dbfs"] for i in m), "dBFS")
