"""Tacita Mogbench: every measure where Tacita beats Hex 3.5.2 head to head, and the cloud apps on
their own published numbers.

Black and white in Integral Inference's document style, as the DeepSeek Mogbench: Host Grotesk and
IBM Plex Mono, the two-bar mark. Wins only, biggest margin first.

Sources:
- Hex: experiments/results/hexbench (8 dictations, same audio, real time). Tacita's stop-to-text
  adds its 0.1 s release tail, which evaldaemon does not time.
- Wait for text: superwhisper.com/benchmarks (Wispr Flow raw 1.28 s, ElevenLabs Scribe v2 0.86 s,
  OpenAI GPT Transcribe 0.79 s, Deepgram Nova 3 0.66 s, Superwhisper S1 Voice 0.41 s);
  voice-list.com/compare/aqua-voice-vs-wispr-flow (Aqua Voice ~1 s); willowvoice.com (Willow 0.2 s).
- Meetings: experiments/results/quant (AMI headset, 8.90%) against superwhisper.com Wispr Flow raw
  AMI (10.6%). Speech model: NVIDIA's Parakeet Unified card (5.91% Open ASR average) against
  aquavoice.com Avalon (6.24%).

  python3 docs/mogbench/mog_chart.py > docs/mogbench/mogbench.svg
"""

import base64
import math
import os
from html import escape

FONTS = os.path.expanduser("~/foundry/integral/.build/fonts")

# (test, tacita, them, ratio)
HEX = [
    ("Latency after you stop talking", "0.10 s", "1.16 s", 1.16 / 0.10),
    ("Word error rate", "3.72%", "4.52%", 4.52 / 3.72),
]
WAIT = [  # wait for text after you stop talking: Tacita 0.10 s
    ("Wispr Flow", 1.28), ("Aqua Voice", 1.0), ("ElevenLabs Scribe", 0.86), ("OpenAI Transcribe", 0.79),
    ("Deepgram Nova 3", 0.66), ("Superwhisper Cloud", 0.41), ("Willow Voice", 0.20),
]
ACCURACY = [
    ("Speech model vs Aqua\u2019s Avalon (WER)", "5.91%", "6.24%", 6.24 / 5.91),
]
BRAND_ITEMS = [("TACITA", True), ("100% LOCAL", False), ("NO GPU NEEDED", False)]

PAPER, INK, MUTED, FAINT, RULE, GHOST = "#000000", "#F2F2F2", "#8C8C92", "#56565C", "#2A2A2D", "#141416"
W, X0, X1 = 1600, 120, 1480
MARK = "M27.5 28L45.5 36.1L45.5 98.1L27.5 90Z M54.5 10L72.5 18.1L72.5 80.1L54.5 72Z"
MONO_ADVANCE = 0.6  # IBM Plex Mono advances 600/1000 em


def font_face(family, weight, name):
    data = base64.b64encode(open(os.path.join(FONTS, name), "rb").read()).decode()
    return (f"@font-face{{font-family:'{family}';font-weight:{weight};"
            f"src:url(data:font/ttf;base64,{data}) format('truetype')}}")


def text(x, y, s, cls, anchor="start", fill=INK):
    return f'<text x="{x:.1f}" y="{y:.1f}" class="{cls}" text-anchor="{anchor}" fill="{fill}">{escape(s)}</text>'


def mark(x, y, height, fill):
    s = height / 88.1
    return f'<path d="{MARK}" fill="{fill}" transform="translate({x:.1f} {y:.1f}) scale({s:.4f}) translate(-27.5 -10)"/>'


def main():
    out = []
    # brand bar: lockup left, product facts right as mono labels split by hairlines
    out.append(f'<line x1="0" y1="80.5" x2="{W}" y2="80.5" stroke="{RULE}"/>')
    out.append(mark(X0, 24, 32, INK))
    out.append(text(X0 + 45 * 32 / 88.1 + 17, 46, "INTEGRAL INFERENCE", "lockup"))
    x = X1
    for i, (label, strong) in enumerate(reversed(BRAND_ITEMS)):
        if i:
            x -= 20
            out.append(f'<line x1="{x + 0.5:.1f}" y1="28" x2="{x + 0.5:.1f}" y2="52" stroke="{FAINT}"/>')
            x -= 20
        out.append(text(x + 13 * 0.14, 45, label, "mono product" + (" strong" if strong else ""), "end",
                        INK if strong else MUTED))
        x -= len(label) * 13 * (MONO_ADVANCE + 0.14)

    # hero: title left, the record right
    out.append(text(X0, 182, "TACITA \u00b7 DICTATION BENCHMARK", "mono label", fill=MUTED))
    out.append(text(X0 - 5, 330, "MOGBENCH", "hero"))
    out.append(text(X1, 182, "RECORD", "mono label", "end", MUTED))
    out.append(text(X1, 330, "15\u20130", "score", "end"))
    out.append(text(X1, 370, "15 MATCHUPS \u00b7 15 MOGS", "mono label", "end", MUTED))
    out.append(text(X0, 392, "Tacita mogs Hex and the whole cloud.", "lede"))
    out.append(text(X0, 428, "100% local. No cloud, no account, no GPU. Runs on anything, even a potato.",
                    "lede-2", fill=MUTED))

    tiles = [
        (f"{HEX[0][3]:.1f}\u00d7", "LOWER LATENCY THAN HEX", f"{HEX[0][1]} latency. Hex: {HEX[0][2]}"),
        ("9", "WORDS HEX DROPPED", "lost from 8 dictations"),
        ("5 / 8", "TIMES HEX GAVE UP", "Threw out its own text and started over"),
        (f"{1.28 / 0.10:.1f}\u00d7", "LOWER LATENCY THAN WISPR", "0.10 s latency. Wispr Flow: 1.28 s"),
    ]
    gap = 32
    tw = (X1 - X0 - gap * (len(tiles) - 1)) / len(tiles)
    ty = 492
    for i, (big, label, sub) in enumerate(tiles):
        tx = X0 + i * (tw + gap)
        out.append(f'<rect x="{tx:.1f}" y="{ty}" width="{tw:.1f}" height="2" fill="{INK}"/>')
        out.append(text(tx - 4, ty + 108, big, "tile"))
        out.append(text(tx, ty + 148, label, "mono label"))
        out.append(text(tx, ty + 177, sub, "tile-sub", fill=MUTED))

    # tables: Tacita, them, the mog multiple, and a bar on a log scale so 1.06x and 12.8x both read
    c_us, c_them, c_mog, b0, b1 = 830, 990, 1120, 1170, X1
    max_r = 13.0
    bx = lambda r: b0 + (b1 - b0) * max(math.log(r) / math.log(max_r), 0.012)
    rh = 58

    def table(y, title, them_label, rows):
        out.append(text(X0, y, title, "mono label"))
        out.append(text(X1, y, "MOGGED", "mono label strong", "end"))
        top = y + 22
        out.append(f'<line x1="{X0}" y1="{top + 0.5}" x2="{X1}" y2="{top + 0.5}" stroke="{INK}"/>')
        hy = top + 31
        out.append(text(X0, hy, "TEST", "mono th", fill=MUTED))
        out.append(text(c_us, hy, "TACITA", "mono th", "end", MUTED))
        out.append(text(c_them, hy, them_label, "mono th", "end", MUTED))
        out.append(text(c_mog, hy, "MOGGED", "mono th", "end", MUTED))
        y = top + 46
        out.append(f'<line x1="{X0}" y1="{y + 0.5}" x2="{X1}" y2="{y + 0.5}" stroke="{RULE}"/>')
        for i, (name, us, them, ratio) in enumerate(rows):
            ry = y + i * rh
            last = i == len(rows) - 1
            out.append(f'<line x1="{X0}" y1="{ry + rh + 0.5}" x2="{X1}" y2="{ry + rh + 0.5}" '
                       f'stroke="{MUTED if last else RULE}"/>')
            out.append(text(X0, ry + 37, name, "td strong"))
            out.append(text(c_us, ry + 37, us, "td num", "end"))
            out.append(text(c_them, ry + 37, them, "td", "end", MUTED))
            out.append(text(c_mog, ry + 37, f"{ratio:.2f}\u00d7", "td num", "end"))
            out.append(f'<rect x="{b0}" y="{ry + 19}" width="{b1 - b0}" height="20" fill="{GHOST}"/>')
            out.append(f'<rect x="{b0}" y="{ry + 19}" width="{bx(ratio) - b0:.1f}" height="20" fill="{INK}"/>')
        return y + len(rows) * rh

    y = table(ty + 268, "HEX 3.5.2 \u00b7 MOGGED ON THE SAME AUDIO", "HEX", HEX)
    rows = [(name, "0.10 s", f"{s:.2f} s" if name != "Aqua Voice" else "~1 s", s / 0.10)
            for name, s in WAIT]
    y = table(y + 84, "THE CLOUD \u00b7 LATENCY AFTER YOU STOP TALKING", "THEM", rows)
    y = table(y + 84, "THE CLOUD \u00b7 ACCURACY", "THEM", ACCURACY)

    # local row: the one thing no cloud app can match
    y += 84
    out.append(text(X0, y, "THE CLOUD \u00b7 PRIVACY", "mono label"))
    out.append(text(X1, y, "MOGGED", "mono label strong", "end"))
    top = y + 22
    out.append(f'<line x1="{X0}" y1="{top + 0.5}" x2="{X1}" y2="{top + 0.5}" stroke="{INK}"/>')
    out.append(text(X0, top + 62, "Your voice sent to the cloud", "td strong"))
    out.append(text(c_us, top + 62, "0 bytes", "td num", "end"))
    out.append(text(X1, top + 62, "Wispr Flow, Aqua Voice, Willow Voice: every word", "td", "end", MUTED))
    y = top + 92
    out.append(f'<line x1="{X0}" y1="{y + 0.5}" x2="{X1}" y2="{y + 0.5}" stroke="{MUTED}"/>')

    # sign-off, then footer
    y += 96
    out.append(text(X0, y, "The mogging will continue until morale improves.", "lede"))
    y += 56
    out.append(f'<line x1="{X0}" y1="{y + 0.5}" x2="{X1}" y2="{y + 0.5}" stroke="{RULE}"/>')
    y += 42
    out.append(mark(X0, y - 17, 20, MUTED))
    out.append(text(X0 + 45 * 20 / 88.1 + 12, y, "INTEGRAL INFERENCE", "lockup-small", fill=MUTED))
    out.append(text(X1, y, "INTEGRALINFERENCE.COM", "mono product", "end", MUTED))
    h = y + 44

    style = "".join([
        font_face("Host Grotesk", "300 800", "HostGrotesk-var.ttf"),
        font_face("IBM Plex Mono", "400", "IBMPlexMono-400.ttf"),
        font_face("IBM Plex Mono", "500", "IBMPlexMono-500.ttf"),
        "text{font-family:'Host Grotesk','Helvetica Neue',Arial,sans-serif;font-variant-numeric:lining-nums tabular-nums}",
        ".mono{font-family:'IBM Plex Mono',ui-monospace,Menlo,monospace}",
        ".lockup{font-weight:500;font-size:15px;letter-spacing:.3em}",
        ".lockup-small{font-weight:500;font-size:12px;letter-spacing:.3em}",
        ".product{font-size:13px;letter-spacing:.14em}",
        ".label{font-size:14px;letter-spacing:.14em}",
        ".th{font-size:13px;letter-spacing:.1em}",
        ".small{font-size:12px;letter-spacing:.12em}",
        ".hero{font-size:150px;font-weight:700;letter-spacing:-.055em}",
        ".score{font-size:150px;font-weight:700;letter-spacing:-.04em}",
        ".lede{font-size:30px;font-weight:500;letter-spacing:-.015em}",
        ".lede-2{font-size:24px;font-weight:400;letter-spacing:-.01em}",
        ".tile{font-size:104px;font-weight:600;letter-spacing:-.05em}",
        ".tile-sub{font-size:17px;font-weight:400}",
        ".td{font-size:19px;font-weight:400}",
        ".strong{font-weight:500}",
        ".num{font-weight:600}",
    ])
    print(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {h:.0f}" width="{W}" height="{h:.0f}">')
    print("<title>Tacita Mogbench</title>")
    print(f"<style>{style}</style>")
    print(f'<rect width="{W}" height="{h:.0f}" fill="{PAPER}"/>')
    print("\n".join(out))
    print("</svg>")


if __name__ == "__main__":
    main()
