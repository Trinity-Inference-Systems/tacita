# A1 BRIEF — 20261102-dictation-wer

**Mode:** unattended (PROCEDURE.md §7). The user pre-authorized fan-out in the run request ("Research that. Don't implement anything until you've got a research report. Use the research pipeline."). The human checkpoint moves to the end: `digest.md` + `report.md` go to the user for review. Nothing in dictatr is implemented by this run. The vault commit (dev1 `~/vault/research/dictatr/`) waits for that review and for dev1, which the user reports is down on 2026-11-02.

## Question
Without changing or enlarging the acoustic models, which techniques can lower dictatr's English word error rate (WER)? In scope: decoding configuration, contextual biasing, external language models, pronunciation lexicons/G2P and phonetic matching, small local homophone/real-word disambiguators, post-ASR text correction, hypothesis combination and confidence, text normalization/formatting, and the audio front-end. For each: what gain is measured, on what data, at what CPU/latency/memory cost, with what failure modes, and can it be built in dictatr's Go + sherpa-onnx 1.13.8 stack?

## Decision this feeds
A ranked list of non-model changes for dictatr to build and evaluate next, each with expected effect, cost, risk and an evaluation plan on dictatr's existing harness (`experiments/asrlab`, `experiments/evaldaemon`, `experiments/eval/wer_normalized.py`). The user rules out bigger models ("about four times larger and seven times slower").

## Fixed constraints (do not re-research)
- **Models (fixed):** final recognizer Parakeet Unified English 0.6B int8 (NeMo TDT transducer) on sherpa-onnx, greedy decoding; live recognizer streaming zipformer2 bilingual zh-en (greedy), whose text is also the "alternate hypothesis".
- **Machine/budget:** Ryzen 7 8845H, 4 threads, CPU only in production. Release-to-text p50 0.24 s / p90 0.44 s; process RSS 1.8–2.7 GB. Bar for any added component: ≤ 100 ms added p90 latency per dictation and ≤ ~300 MB added memory on that CPU. Fully offline; Go; macOS, Windows and Linux; English only.
- **sherpa-onnx 1.13.8 Go API (offline recognizer):** `DecodingMethod` greedy_search|modified_beam_search, `MaxActivePaths`, `HotwordsFile`/`HotwordsScore` (modified beam search only), `BlankPenalty`, `LmConfig{Model, Scale}`, `RuleFsts`/`RuleFars`, `Hr{Lexicon, RuleFsts}` (homophone replacer). No per-stream hotwords for offline streams.
- **Measured baseline (experiments/README.md):** read dictations through the production stream 4.37% (whisper normalization) / 5.65% (plain); real-time daemon 4.91%; FLEURS one pass 3.53%; AMI headset 9.53%; GigaSpeech 8.72%; whispered 10.70%; −20 dB speech 58.6%. Already tried: modified beam search raised multi-sentence WER (12.1% vs 10.3%); Silero threshold changes nothing; window level normalization shipped (−3.55 points).
- **Existing post-processing (internal/text):** exact whole-word misheard→correct map ("custom words"), filler removal, respacing of glued words, spoken emoji, optional remote-LLM polish that sees both hypotheses plus the vocabulary and is gated by an edit-similarity guard.
- **Error census (L1):** on AMI, 1–2-word clips have 35.6% plain WER and carry 22% of errors; fillers/backchannels lead the deletions; acronym spelling ("T. V." vs "TV") costs ~120 substitutions. L1 adds the dictation-set census.

## Facets → threads (A2 expands to sub-questions in `tasks.jsonl`)
| Thread | Facet |
|---|---|
| W1 | Contextual biasing without retraining for transducers/TDT (greedy-compatible boosting, beam-search hotwords, word spotting), bias-list sources (user vocabulary, history, screen/app context) |
| W2 | External LM fusion and rescoring (n-gram shallow fusion, ILM/LODR, N-best rescoring, personal/domain LMs) |
| W3 | Pronunciation lexicons, G2P and phonetic matching for vocabulary correction; spelled-out letters and acronyms |
| W4 | Small local homophone / real-word error disambiguation (confusion sets, n-gram and masked-LM scoring) |
| W5 | Post-ASR text correction (small seq2seq/NAR correctors, N-best generative correction, small local LLMs), over-correction |
| W6 | Hypothesis combination (ROVER, streaming + offline) and word-level confidence for gating |
| W7 | Inverse text normalization, punctuation/casing, disfluency, formatting; scoring conventions and dictation metrics |
| W8 | Audio front-end and segmentation: noise suppression/AGC effects on ASR, gain/clipping, endpointing and windowing |
| L1 | Local: dictatr pipeline facts, dictation-set and AMI error census, sherpa-onnx option inventory |

## Budget & caps (binding)
- 8 concurrent web threads + L1 (orchestrator). **≤ 25 research calls per thread** (web_search + read), **≤ 12 page reads**, **≤ 2 search phrasings per fact**, **no grandchildren** (threads never spawn subagents).
- A3 wall clock ≤ 3 h. Stop rule: the gate (substring + entailment) is green twice on the synthesis and no new load-bearing claims appear.
- On cap exhaustion: deliver what is in hand plus an unresolved list. Partial delivery beats more digging.

## Evidence-tier policy
- **PRIMARY:** read directly with `read`; a verbatim quote copied from that page into `quote`, and `src` holds the exact URL read. The gate re-reads and substring-checks it.
- **SECONDARY:** search snippet or secondary summary only, no verified quote.
- **HEARSAY:** a third party reporting someone else's result.
- **[NFD]:** nothing found. *Do not invent numbers.*
- Snowball to primaries: cite the paper, not the survey or blog that paraphrases it.

## Rubric (eval.json; 1–5 each, weighted)
| Criterion | Weight |
|---|---|
| Actionability: each finding maps to a concrete dictatr change with an eval plan | 0.25 |
| Grounding density (PRIMARY share, quote-verified share) | 0.20 |
| Coverage of the 8 facets and their sub-questions | 0.15 |
| Source quality (papers, official docs/code over blogs) | 0.15 |
| Cost/feasibility accuracy (latency, memory, license, Go/sherpa-onnx fit) | 0.15 |
| Counter-evidence: documented cases where the technique raised WER | 0.10 |

## Infrastructure adaptation (dev1 offline)
- Search: `web_search` (SearXNG on dev1 is down; the tool answers through its fallback provider). Pages: the `read` tool. scrapling, camofox and the local corpus (`/vault2/data/arxiv-complete`) are unreachable. The Hugging Face mirror `secemp9/arxiv-complete` may be streamed only if `read` cannot reach an arXiv paper.
- Gate tools are reused from `~/foundry/rl-eval-harness/tools/` against this run dir: `verify_local.py` (schema, resolve, quote match, chronology, diversity, report density), `seed_srcs_omp.py` (A4 seeding through the session `read` tool), `entailment.py` (A5b judges), `claim_packs.py` and `assemble_report.py` (A6).

## Counter-evidence mandate
Every thread records ≥ 2 counter-evidence findings for its facet: measured cases where the technique raised WER, over-corrected, or failed to transfer to strong models or spontaneous speech.

## Amendment 1 (user, 2026-11-02 ~15:00): speed and every other non-swap optimization
The user widened the question: "a whole bunch of optimizations and accuracy increases and speed increases that we could be doing that aren't necessarily a cope of swapping out a model". Wave 2 adds five threads under the same caps, schema and gate:
| Thread | Facet |
|---|---|
| W9 | CPU inference speed and resources for the same model: ONNX Runtime/sherpa-onnx settings, Zen 4 int8 kernels, threads, re-decode overhead (dictatr decodes 2.89 s of audio per audio second) |
| W10 | Other execution hardware for the same weights: Vulkan/ggml, ROCm/MIGraphX on Radeon 780M, Ryzen AI NPU (XDNA), CoreML, DirectML |
| W11 | Quantization and decoder numerics: int8 dynamic vs static/QDQ, per-channel, mixed precision, weight-only; TDT greedy settings and blank penalty |
| W12 | Adapting the same 0.6B model without changing size or speed: LoRA/adapters, text-only or TTS-based domain adaptation, user personalization, forgetting risks |
| W13 | What dictation products do outside the model: context injection, learning from user edits, pre-roll/first-word capture, warm-up, snippets, app-aware formatting, latency tricks |
Bar unchanged: no larger model; any added component ≤ 100 ms p90 and ≤ ~300 MB; speed findings count if they cut latency, CPU or memory without raising WER.

## Amendment 2 (user, 2026-11-02 ~15:10): the tooling around the model
The user: "there are like literal code level things that we could do ... that we can just make into the harness ... I had to build a custom dictionary [for TTS] ... we're building the tools also around the model". Wave 3 adds four threads (same caps, schema and gate); concurrency is raised to 9 threads for this run:
| Thread | Facet |
|---|---|
| W14 | User lexicon design in ASR products: spoken/display forms, sounds-like and pronunciation fields, boosts, find-and-replace (Azure, Google, Amazon, Deepgram, AssemblyAI, Dragon, Apple text replacement); measured effects |
| W15 | Deterministic formatting and command grammars: punctuation/newline commands, spoken symbols, casing commands, voice-coding tools (Talon, Serenade, Cursorless), number formats |
| W16 | Learning loops and evaluation tooling: correction capture after paste, auto-built dictionaries, personal test sets, mining live-vs-final disagreements, regression gates |
| W17 | Stitching and boundary code: merging overlapping chunk transcripts (LCS, token-time merge), boundary error rates, duplicated/dropped words at cuts, pre-roll and tail capture |

## Correction (L1-C26, 2026-11-02)
The installed Parakeet Unified export is an RNN-T model (`EncDecRNNTBPEModel`; joiner outputs 1025 = 1024 tokens + blank, no duration head), not a TDT model as the constraints above and the thread briefs said. TDT-specific evidence (duration heads, TDT greedy fusion) applies to the Parakeet TDT v2/v3 siblings, not directly to Unified.
