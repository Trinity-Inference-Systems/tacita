# Fix log: 09-speed

## Sentence-gate fixlist
- dd3b631dbf15#eaf93ef348 (caching/left context) → replaced with what W9-C19 states (offline=streaming accuracy because training and evaluation share contexts); the lever is now dictatr's own window length/overlap, marked (inferred) [W9-C21, L1-C07].
- 8555d87efdc3#beb1585cf0 (table row "per-tensor") → relabelled "Dynamic int8, QUInt8 encoder, dynamic activations"; per-tensor now attributed to W9-C14 (secondary)(contested) in prose.
- 5215a94fec09#9e588fb3bb (Whisper test-other) → restored hedge "Across nearly all configurations tested", named LibriSpeech.
- 64960d934d82#22b4cd371b ("Unified may already be fine at int8") → replaced with the numbers: Unified int8 5.45% on 94 clips, int4 no gain [W11-C14]; v2 int8 no truncations [W11-C05].

## RT3
- 1 (§8 PipeWire) → n/a to §9.
- 2 (§8 release tail) → n/a to §9.
- 3 → item 1 rewritten: spinning off via SessionConfig.* [W9-C05, W9-C39, W9-C28]; per-session threads need patched loader [W9-C25]; §9.2 notes the keys.
- 4 → §9.1 adds windows + 2.89 s/audio-s and 0.519 CPU-s [L1-C35]; §9.4 maps left context to window length/overlap; item 3 rewritten with W9-C18 caveat and 100 ms p90 check.
- 5 (§8 level) → n/a to §9.
- 6, 7 (§8) → n/a to §9.
- 8 → table row adds 881 MB / 1.45 GB; item 4 states budget risk, fp32 diagnostic only (+1.32 GB [L1-C42]), evaluation set/metric.
- 9 → added v2 int8 11.0% no truncations [W11-C05] and Unified 5.45% [W11-C14]; item 4 made conditional on truncations in dictatr's data.
- 10 → §9.2 and item 1 now state experimental repo, 21 threads, hybrid i9 host, smaller expected gain (inferred) [W9-C02, W9-C03].
- 11 → CoreML/DirectML rows re-attributed (parakeet-rs; FireRedASR on M2; diarization on Iris Xe), labelled by OS; item 7 reworded.
- 12 → Vulkan row split (NVIDIA distilled model vs whisper.cpp on 680M); NPU row names Ryzen AI 9 HX 370 (Strix).
- 13–16 (§8) → n/a to §9.
- 17 → beam search sentence now accuracy only; time cost not measured.
- 18 → range 0–0.75; 1.0 dropped with reason [W11-C24]; source named as one project's sweep, model unidentified. Rejected adding "0.25 lowest CER (19.6%, 5.5%)": not in the W11-C23 claim text in the pack.
- 19 → W9-C22 sentence reworded as relative to earlier NVIDIA transducers, streaming chunk latency, not dictatr's windows.
- 20 (§8) → n/a to §9.
- 21 → (a) ROCm row adds "(secondary)" for MIGraphX list; (b) item 4 W11-C04 and item 2 W9-C38 marked (contested); (c) §8 n/a.
- 22 → (a) per-tensor dropped from row (see fixlist); (b) "speed from the author's runtime (onnxruntime-web)" added; (c) "roughly doubled to tripled".
- 23 → "The TDT v2 int8 encoder is 622 MB; dictatr's Unified encoder size should be read from its install."
- 24 (§8) → n/a to §9.
- 25 → added scaling with working set [W9-C36] and "short windows may show less (inferred)" to §9.2 and item 2.

## RT4
- 1 (measured Vulkan path) → §9.1 adds the 780M Vulkan results [L1-C36–C41]; §9.7 adds a dictatr-measured row; item 7 now recommends evaluating it as an optional Linux decoder; [NFD] bullet "Vulkan on AMD RADV unmeasured" replaced by "macOS/Windows GPUs unmeasured". Not added: RSS growth 0.05→0.69 GB and cold-shader 0.69 s (no claim in pack).
- 3 (fp32 cost, item 4) → applied via L1-C42 (fp32 diagnostic only).
- 9 (blank-penalty range) → aligned to 0–0.75 with reason for dropping 1.0; "ship only if the paired gate passes".
- 20-area note on §9.8 #6 (missing from §12) → §12's concern; item 6 kept, now measurement-first.

## Round 2
1. 9.1 "overlapping decode windows" → replaced with re-decode description [L1-C51] + decoded/audio=2.89 [L1-C35].
2. 9.1 "24 dictations … user's vocabulary" → added L1-C01; vocabulary clause marked (inferred).
3. 9.1 4.37%/4.18% → dropped "wer_normalized.py"; "whisper" normalization [L1-C39, L1-C50]; named int8 vs Q8_0; "same Unified weights" → GGUF Q8_0 export [L1-C39], machine [L1-C52].
4. 9.2 "hybrid i9-13900KF" → removed "hybrid"; noted same-host link not stated [NFD].
5. 9.5 table row → removed "speed from onnxruntime-web".
6. 9.7 Vulkan row → GGUF Q8_0 export; "Other-OS GPUs unmeasured [NFD]"; added L1-C52.
7. 9.8 #1 → removed "cheap and low-risk" and "hybrid CPU"; 6x caveat cites W9-C26, marked (inferred).
8. 9.8 #2 → "scales with decode length" → encoder's working set [W9-C36], (inferred).
9. 9.8 #3 → "non-monotonically" → "not robust" [W9-C18]; 100 ms bar cites L1-C48.
10. 9.8 #4 → "never shippable" → "should serve as a diagnostic only (our recommendation)"; 300 MB bar cites L1-C48.
11. 9.8 #6 → cold-load step (our recommendation); code-path claim split and marked (inferred); W9-C31 cited.
12. 9.8 #7 → "fits the 300 MB bar" removed; replaces CPU engine, lowers total memory, adds none (inferred) [L1-C38].
