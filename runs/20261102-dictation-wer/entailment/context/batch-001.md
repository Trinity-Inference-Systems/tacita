# Entailment batch batch-001: context mode, rubric v4
This view has 758 lines and 25 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
verdicts.


## Rubric

CONTEXT MODE. Independent judges found that this CLAIM asserts more than its QUOTE. WINDOW is the source text around the quote, normalized (lowercased, markup
removed). Decide:
- in_window: every element of the claim is stated in WINDOW. Give new_quote: ONE contiguous span copied character for character from WINDOW, at most 400
characters, that supports the whole claim. If no single span of <= 400 characters covers everything, choose the span that covers the most important part and
ALSO give new_claim, restricted to what that span states.
- not_in_window: some element of the claim is absent from WINDOW. Give new_claim: the claim rewritten to assert only what the ORIGINAL quote states. Keep the
meaning otherwise; drop or soften the unsupported element.
- contradicted: WINDOW contradicts the claim. Give the reason.
new_quote must be an exact substring of WINDOW; never invent or stitch text. new_claim must be no stronger than the quote it rests on.
Write rows as {"id","verdict","new_quote"?,"new_claim"?,"reason"}. Keep source names in new_claim; they are attribution metadata.
Source attribution: the claim may name the source it comes from (paper, authors, organization, system, benchmark, dataset, version label) even if the quote does
not; the ledger records the source separately. Everything else the claim asserts must be in the quote.

Labels, least to most severe: in_window, not_in_window, contradicted
Write one JSON row per item to verdicts/<JUDGE>/batch-001.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: W2-C08#80c111e8c6

- **cid:** W2-C08
- **claim:** Full-vocabulary LM scoring at every greedy step is impractically slow with conventional CPU-bound sequential n-gram queries, according to the
  NGPU-LM authors.
- **quote:** Such approach would be impractically slow with conventional LM implementations due to CPU-bound sequential queries but is efficient with NGPU-LM.
- **judges_said:** Quote refers only to 'such approach'; 'full-vocabulary LM scoring at every greedy step' and 'n-gram' are not stated.
- **window:** rcs for each state. this allows for efficient weight retrieval using a simple parallelized "index-select" operation. specifically, for non-batched
  queries for state ss, we first get (start,end)mathrm{(start,end)} transitions boundaries and then assign scores and next states. to obtain scores over the
  full vocabulary, the algorithm iteratively follows backoff transitions, aggregating the weights for present tokens until all scores are found. the maximum
  number of iterations does not exceed the order of the model. the full non-batched algorithm is listed in algorithm 1. it can be easily extended to support the
  input of the batch of states. we are omitting the batched version here due to space limits and encourage the readers to check the complete implementation11 1
  <https://github.com/nvidia/nemo/pull/10989. implementation and acceleration. the baseline algorithm is implemented in pytorch. however, loop conditions are
  evaluated on cpu (due to eager mode constraints), slowing down execution. this fact also makes the implementation incompatible with cuda graphs, limiting
  decoding speed optimizations. to overcome these issues, we implemented a custom kernel in triton [23], which retains the algorithm's clarity while
  significantly improving speed. our pytorch implementation remains available as a fallback option for environments where triton cannot be used (e.g., cpu-based
  decoding). 2.3 greedy decoding with ngpu-lm in typical implementations of the beam search decoding [24, 20] with lm, to extend the hypothesis, the algorithm
  first selects top-k token expansions for the hypothesis and then the lm scores these tokens, retrieving respecting weights one by one. this approach is not
  applicable for greedy decoding since, on each step, only one expansion is selected, and lm is not useful. to enable the use of lm in greedy mode, we need to
  use full vocabulary scoring, first adding language model weight to the expanded hypotheses in each step and then applying greedy selection. such approach
  would be impractically slow with conventional lm implementations due to cpu-bound sequential queries but is efficient with ngpu-lm. transducers. we integrate
  ngpu-lm into the decoding pipeline for conventional transducer (rnn-t) [3] and the token-and-duration transducer (tdt) [25]. our implementation is built on
  the greedy label-looping [18] algorithm accelerated with cuda graphs [19] to ensure maximum decoding efficiency. in initial experiments, we found that
  directly combining transducer and language model scores led to an increased deletion rate. this issue arises due to the dominance of the blank symbol (which
  is not scored by lm), negatively impacting performance. to address this, we introduce a two-stage token selection algorithm that maintains a distinction
  between blank and non-blank predictions at each decoding step. firstly, we do standard greedy token prediction. if the ⟨blank⟩langle blankrangle symbol is
  predicted, we retain it. otherwise, we rescore all non-blank probabilities using the language model and apply greedy selection among non-blank symbols. this
  approach allows for an increase in language model weight effectively, leading to significant performance improvements, especially for out-of-domain. ctc. for
  ctc model decoding, we adopt a similar approach to transducer-based decoding but introduce an additional distinction between symbol categories at each step.
  specifically, we preserve three groups: "blank", "repeated (previous) token" and "other tokens". since repeated tokens are collapsed due to the ctc decoding
  rule, they should not be rescored by the language model. to accelerate sequential autoregressive processing with lm, which involves tiny operations with
  significant kernel launch overhead, we apply cuda graphs similar to the approach used for transducers [19]. attention encoder-decoder. unlike transducer and
  ctc models, encoder-decoder models with attention do not use the "blank" symbol. instead, they introduce an end-of-sentence "⟨eos⟩langle eosrangle" symbol,
  which directly corresponds to the final weight in the language model. the final weight is either directly

### id: W2-C09#6c23f48066

- **cid:** W2-C09
- **claim:** An NGPU-LM built only from a list of 200 target keywords was effective for keyword boosting, best with the LSTM RNN-T.
- **quote:** The language model for this set was built on the list of target keywords consisting of 200 elements. The obtained results showed the effectiveness
  of the proposed method in the conditions of keyword boosting with the best result for the RNN-TLSTM model.
- **judges_said:** 'NGPU-LM' and 'only' are not in the quote, which just says the LM was built on the 200-keyword list.
- **window:** utational overhead across all models. rnn-t and tdt models. with the proposed greedy decoding using ngpu-lm, we achieve relative word error rate
  reduction (werr) ranging from 8.4% (both models on spgi) to 9.7% (tdt on slurp). notably, beam search without an lm fails to provide a significant accuracy
  improvement while causing a substantial 11x performance degradation. this indicates that the lm itself is not a bottleneck in beam search. on slurp, our
  greedy decoding approach accounts for over 56% of the relative improvement provided by beam search and more than 30% on spgi. aed. for the aed model, we
  observe werr improvements between 5.9% (slurp) and 10.2% (spgi) when using ngpu-lm in greedy mode. interestingly, when applying beam search without an lm on
  slurp, we notice abnormal performance degradation due to the model's inability to generate the end-of-sequence symbol. this issue is resolved by lm fusion.
  ctc models. ctc models also benefit from ngpu-lm, achieving 6.1% to 8.9% werr improvements. however, the performance gap between the proposed greedy decoding
  and beam search is the largest among all model types. low-resource scenario. table 2 presents results for models trained on smaller data, showing trends
  similar to high-resource cases. in this setting, the proposed approach recovers more than 87% of the gap between greedy and beam search for the rnn-t model
  with up to 10.6% werr improvement on slurp and spgi, and outperforms beam search on wsj data. for the ctc model, it covers approximately 35% of the gap.
  factorized and stateless transducers. the comparison results of rnn-t and hat models with different decoders are presented in table 3. hatlstm showed the best
  result on slurp, but slightly inferior to rnn-tlstm in the case of spgi. the use of a stateless decoder did not show a clear advantage of this approach in the
  conditions of lm fusion. in addition, we evaluated our internal dataset designed to test keywords recognition in the computer science domain. the language
  model for this set was built on the list of target keywords consisting of 200 elements. the obtained results showed the effectiveness of the proposed method
  in the conditions of keyword boosting with the best result for the rnn-tlstm model. 5 conclusion we introduced a novel highly parallelized representation of
  n-gram language models, enabling fast, batched, full-vocabulary queries. this approach seamlessly integrates into any asr decoding pipeline. additionally, we
  introduce efficient language model fusion for greedy decoding for all types of asr models with minimal computational overhead. our results demonstrate that
  this customization significantly improves out-of-domain performance demonstrating up to 10.6% werr improvement while avoiding the high computational cost of
  beam search, making it particularly valuable for industry-scale asr systems. in future work, we plan to explore deeper integration of our model into various
  beam search algorithms, further enhancing decoding efficiency and accuracy. references - [1] a. graves, s. fernández, f. gomez, and j. schmidhuber,
  "connectionist temporal classification: labelling unsegmented sequence data with recurrent neural networks," in icml, 2006. - [2] g. e. hinton, l. deng, d.
  yu, g. e. dahl, a. rahman mohamed, n. jaitly, a. w. senior, v. vanhoucke, p. nguyen, t. n. sainath, and b. kingsbury, "deep neural networks for acoustic
  modeling in speech recognition," ieee signal processing magazine, vol. 29, p. 82, 2012. - [3] a. graves, "sequence transduction with recurrent neural
  networks," in icml, 2012. - [4] w. chan, n. jaitly, q. v. le, and o. vinyals, "listen, attend and spell: a neural network for large vocabulary conversational
  speech recognition," icassp, 2016. - [5] a. radford, j. w. kim, t. xu, g. brockman, c. mcleavey, and i. sutskever, "robust speech recognition via large-scale
  weak supervision," in icml, 2022. - [6] k. c. puvvada, p. żelasko, h. huang et al., "less is more: accurate speech recognition & translation without web-scale
  data," in interspeech, 2024. - [7] d. zhang, s. li, x. zhang, j. zhan, p. wang, y. zhou, and x. qiu, "speechgpt: empowering large language models with
  intrinsic cross-modal conversational abilities," in conference on

### id: W2-C10#16622b1d3f

- **cid:** W2-C10
- **claim:** In NGPU-LM's ablation, the LSTM HAT model (with ILM subtraction available) gave the best SLURP result but was slightly worse than the LSTM RNN-T on
  SPGI.
- **quote:** HATLSTM showed the best result on SLURP, but slightly inferior to RNN-TLSTM in the case of SPGI.
- **judges_said:** The parenthetical 'with ILM subtraction available' is not in the quote.
- **window:** lm+lm 19.79 5.47 10.12 stateless - 23.14 5.97 12.45 +lm 21.20 5.43 10.46 -ilm+lm 20.42 5.50 10.19 table 1 presents the decoding performance of
  models trained on sufficiently large datasets. the results demonstrate that integrating ngpu-lm into greedy decoding significantly improves accuracy while
  incurring less than 7% computational overhead across all models. rnn-t and tdt models. with the proposed greedy decoding using ngpu-lm, we achieve relative
  word error rate reduction (werr) ranging from 8.4% (both models on spgi) to 9.7% (tdt on slurp). notably, beam search without an lm fails to provide a
  significant accuracy improvement while causing a substantial 11x performance degradation. this indicates that the lm itself is not a bottleneck in beam
  search. on slurp, our greedy decoding approach accounts for over 56% of the relative improvement provided by beam search and more than 30% on spgi. aed. for
  the aed model, we observe werr improvements between 5.9% (slurp) and 10.2% (spgi) when using ngpu-lm in greedy mode. interestingly, when applying beam search
  without an lm on slurp, we notice abnormal performance degradation due to the model's inability to generate the end-of-sequence symbol. this issue is resolved
  by lm fusion. ctc models. ctc models also benefit from ngpu-lm, achieving 6.1% to 8.9% werr improvements. however, the performance gap between the proposed
  greedy decoding and beam search is the largest among all model types. low-resource scenario. table 2 presents results for models trained on smaller data,
  showing trends similar to high-resource cases. in this setting, the proposed approach recovers more than 87% of the gap between greedy and beam search for the
  rnn-t model with up to 10.6% werr improvement on slurp and spgi, and outperforms beam search on wsj data. for the ctc model, it covers approximately 35% of
  the gap. factorized and stateless transducers. the comparison results of rnn-t and hat models with different decoders are presented in table 3. hatlstm showed
  the best result on slurp, but slightly inferior to rnn-tlstm in the case of spgi. the use of a stateless decoder did not show a clear advantage of this
  approach in the conditions of lm fusion. in addition, we evaluated our internal dataset designed to test keywords recognition in the computer science domain.
  the language model for this set was built on the list of target keywords consisting of 200 elements. the obtained results showed the effectiveness of the
  proposed method in the conditions of keyword boosting with the best result for the rnn-tlstm model. 5 conclusion we introduced a novel highly parallelized
  representation of n-gram language models, enabling fast, batched, full-vocabulary queries. this approach seamlessly integrates into any asr decoding pipeline.
  additionally, we introduce efficient language model fusion for greedy decoding for all types of asr models with minimal computational overhead. our results
  demonstrate that this customization significantly improves out-of-domain performance demonstrating up to 10.6% werr improvement while avoiding the high
  computational cost of beam search, making it particularly valuable for industry-scale asr systems. in future work, we plan to explore deeper integration of
  our model into various beam search algorithms, further enhancing decoding efficiency and accuracy. references - [1] a. graves, s. fernández, f. gomez, and j.
  schmidhuber, "connectionist temporal classification: labelling unsegmented sequence data with recurrent neural networks," in icml, 2006. - [2] g. e. hinton,
  l. deng, d. yu, g. e. dahl, a. rahman mohamed, n. jaitly, a. w. senior, v. vanhoucke, p. nguyen, t. n. sainath, and b. kingsbury, "deep neural networks for
  acoustic modeling in speech recognition," ieee signal processing magazine, vol. 29, p. 82, 2012. - [3] a. graves, "sequence transduction with recurrent neural
  networks," in icml, 2012. - [4] w. chan, n. jaitly, q. v. le, and o. vinyals, "listen, attend and spell: a neural network for large vocabulary conversational
  speech recognition," icassp, 2016. - [5] a. radford

### id: W2-C11#17d486a2fe

- **cid:** W2-C11
- **claim:** LODR (low-order density ratio) consistently outperformed plain shallow fusion in all tested tasks and performed close to ILME.
- **quote:** It is shown that LODR consistently outperforms SF in all tasks, while performing generally close to ILME and better than DR in most tests.
- **judges_said:** Claim drops the hedge 'generally' in 'performing generally close to ILME'.
- **window:** url: https://arxiv.org/abs/2203.16776 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- an empirical study of language
  model integration for transducer based speech recognition authors: huahuan zheng, keyu an, zhijian ou, chen huang, ke ding, guanglu wan published: 2022-03-31
  categories: eess.as, cs.cl, cs.lg arxiv: 2203.16776 --- abstract utilizing text-only data with an external language model (elm) in end-to-end rnn-transducer
  (rnn-t) for speech recognition is challenging. recently, a class of methods such as density ratio (dr) and internal language model estimation (ilme) have been
  developed, outperforming the classic shallow fusion (sf) method. the basic idea behind these methods is that rnn-t posterior should first subtract the
  implicitly learned internal language model (ilm) prior, in order to integrate the elm. while recent studies suggest that rnn-t only learns some low-order
  language model information, the dr method uses a well-trained neural language model with full context, which may be inappropriate for the estimation of ilm
  and deteriorate the integration performance. based on the dr method, we propose a low-order density ratio method (lodr) by replacing the estimation with a
  low-order weak language model. extensive empirical experiments are conducted on both in-domain and cross-domain scenarios on english librispeech & tedlium-2
  and chinese wenetspeech & aishell-1 datasets. it is shown that lodr consistently outperforms sf in all tasks, while performing generally close to ilme and
  better than dr in most tests.

### id: W2-C13#430f7a2ff3

- **cid:** W2-C13
- **claim:** In icefall's LODR tutorial, the best shallow-fusion WER with beam size 4 was 2.77/7.08 and LODR further improved on it.
- **quote:** with beam size of 4 is `2.77/7.08`, LODR indeed **further improves** the WER.
- **judges_said:** Quote fragment does not state that 2.77/7.08 is the best shallow-fusion WER.
- **window:** essary for lodr. note that the bi-gram is estimated on the librispeech 960 hours' text. $ download the external lm $ gitlfsskipsmudge=1 git clone
  https://huggingface.co/ezerhouni/icefall-librispeech-rnn-lm $ create a symbolic link so that the checkpoint can be loaded $ pushd
  icefall-librispeech-rnn-lm/exp $ git lfs pull --include "pretrained.pt" $ ln -s pretrained.pt epoch-99.pt $ popd $ $ download the bi-gram $ git lfs install $
  git clone https://huggingface.co/marcoyang/librispeechbigram $ pushd data/langbpe500 $ ln -s ../../librispeechbigram/2gram.fst.txt . $ popd then, we perform
  lodr decoding by setting --decoding-method to modifiedbeamsearchlmlodr: $
  expdir=./icefall-asr-librispeech-pruned-transducer-stateless7-streaming-2022-12-29/exp $ lmdir=./icefall-librispeech-rnn-lm/exp $ lmscale=0.42 $
  lodrscale=-0.24 $ ./prunedtransducerstateless7streaming/decode.py --epoch 99 --avg 1 --use-averaged-model false --beam-size 4 --exp-dir $expdir --max-duration
  600 --decode-chunk-len 32 --decoding-method modifiedbeamsearchlodr --bpe-model
  ./icefall-asr-librispeech-pruned-transducer-stateless7-streaming-2022-12-29/data/langbpe500/bpe.model --use-shallow-fusion 1 --lm-type rnn --lm-exp-dir $lmdir
  --lm-epoch 99 --lm-scale $lmscale --lm-avg 1 --rnn-lm-embedding-dim 2048 --rnn-lm-hidden-dim 2048 --rnn-lm-num-layers 3 --lm-vocab-size 500 --tokens-ngram 2
  --ngram-lm-scale $lodrscale there are two extra arguments that need to be given when doing lodr. --tokens-ngram specifies the order of n-gram. as we are using
  a bi-gram, we set it to 2. --ngram-lm-scale is the scale of the bi-gram, it should be a negative number as we are subtracting the bi-gram's score during
  decoding. the decoding results obtained with the above command are shown below: $ for test-clean, wer of different settings are: $ beamsize4 2.61 best for
  test-clean $ for test-other, wer of different settings are: $ beamsize4 6.74 best for test-other recall that the lowest wer we obtained in shallow fusion for
  transducer with beam size of 4 is 2.77/7.08, lodr indeed further improves the wer. we can do even better if we increase --beam-size: table 2 wer of lodr with
  different beam sizes beam size test-clean test-other --------- ---------- ---------- 4 2.61 6.74 8 2.45 6.38 12 2.4 6.23

### id: W2-C15#d660b21856

- **cid:** W2-C15
- **claim:** In sherpa-onnx v1.13.8, the offline LM config's model field is a path to an ONNX model.
- **quote:** // path to the onnx model
- **judges_said:** Quote is a bare comment; it does not show this belongs to the offline LM config's 'model' field.
- **window:** url: https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/v1.13.8/sherpa-onnx/csrc/offline-lm-config.h content-type: text/plain method: text ---
  // sherpa-onnx/csrc/offline-lm-config.h // // copyright (c) 2023 xiaomi corporation ifndef sherpaonnxcsrcofflinelmconfigh define
  sherpaonnxcsrcofflinelmconfigh include include "sherpa-onnx/csrc/parse-options.h" namespace sherpaonnx { struct offlinelmconfig { // path to the onnx model
  std::string model; // lm scale float scale = 0.5; int32t lmnumthreads = 1; std::string lmprovider = "cpu"; // lodr std::string lodrfst; float lodrscale =
  0.01; int32t lodrbackoffid = -1; // -1 means not set offlinelmconfig() = default; offlinelmconfig(const std::string &model, float scale, int32t lmnumthreads,
  const std::string &lmprovider, const std::string &lodrfst, float lodrscale, int32t lodrbackoffid) : model(model), scale(scale), lmnumthreads(lmnumthreads),
  lmprovider(lmprovider), lodrfst(lodrfst), lodrscale(lodrscale), lodrbackoffid(lodrbackoffid) {} void register(parseoptions po); bool validate() const;
  std::string tostring() const; }; } // namespace sherpaonnx endif // sherpaonnxcsrcofflinelmconfigh

### id: W2-C16#631bb951d2

- **cid:** W2-C16
- **claim:** sherpa-onnx v1.13.8's C++ OfflineLMConfig has a LODR FST field.
- **quote:** std::string lodr_fst;
- **judges_said:** Quote shows a lodr_fst string but not that it belongs to OfflineLMConfig.
- **window:** url: https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/v1.13.8/sherpa-onnx/csrc/offline-lm-config.h content-type: text/plain method: text ---
  // sherpa-onnx/csrc/offline-lm-config.h // // copyright (c) 2023 xiaomi corporation ifndef sherpaonnxcsrcofflinelmconfigh define
  sherpaonnxcsrcofflinelmconfigh include include "sherpa-onnx/csrc/parse-options.h" namespace sherpaonnx { struct offlinelmconfig { // path to the onnx model
  std::string model; // lm scale float scale = 0.5; int32t lmnumthreads = 1; std::string lmprovider = "cpu"; // lodr std::string lodrfst; float lodrscale =
  0.01; int32t lodrbackoffid = -1; // -1 means not set offlinelmconfig() = default; offlinelmconfig(const std::string &model, float scale, int32t lmnumthreads,
  const std::string &lmprovider, const std::string &lodrfst, float lodrscale, int32t lodrbackoffid) : model(model), scale(scale), lmnumthreads(lmnumthreads),
  lmprovider(lmprovider), lodrfst(lodrfst), lodrscale(lodrscale), lodrbackoffid(lodrbackoffid) {} void register(parseoptions po); bool validate() const;
  std::string tostring() const; }; } // namespace sherpaonnx endif // sherpaonnxcsrcofflinelmconfigh

### id: W2-C17#0338bafd68

- **cid:** W2-C17
- **claim:** The sherpa-onnx v1.13.8 offline example documents the --lm option as a path to an RNN LM model.
- **quote:** Path to RNN LM model
- **judges_said:** The quote 'Path to RNN LM model' does not name the '--lm' option.
- **window:** -ctc", default="", type=str, help="path to the model.onnx from nemo ctc", ) parser.addargument( "--wenet-ctc", default="", type=str, help="path to
  the model.onnx from wenet ctc", ) parser.addargument( "--tdnn-model", default="", type=str, help="path to the model.onnx for the tdnn model of the yesno
  recipe", ) parser.addargument( "--num-threads", type=int, default=1, help="number of threads for neural network computation", ) parser.addargument(
  "--whisper-encoder", default="", type=str, help="path to whisper encoder model", ) parser.addargument( "--whisper-decoder", default="", type=str, help="path
  to whisper decoder model", ) parser.addargument( "--whisper-language", default="", type=str, help="""it specifies the spoken language in the input audio file.
  example values: en, fr, de, zh, jp. available languages for multilingual models can be found at
  https://github.com/openai/whisper/blob/main/whisper/tokenizer.pyl10 if not specified, we infer the language from the input audio file. """, )
  parser.addargument( "--whisper-task", default="transcribe", choices=["transcribe", "translate"], type=str, help="""for multilingual models, if you specify
  translate, the output will be in english. """, ) parser.addargument( "--whisper-tail-paddings", default=-1, type=int, help="""number of tail padding frames.
  we have removed the 30-second constraint from whisper, so you need to choose the amount of tail padding frames by yourself. use -1 to use a default value for
  tail padding. """, ) parser.addargument( "--blank-penalty", type=float, default=0.0, help=""" the penalty applied on blank symbol during decoding. note: it is
  a positive value that would be applied to logits like this logits[:, 0] -= blankpenalty (suppose logits.shape is [batchsize, vocab] and blank id is 0). """, )
  parser.addargument( "--decoding-method", type=str, default="greedysearch", help="valid values are greedysearch and modifiedbeamsearch", ) parser.addargument(
  "--lm", metavar="file", type=str, default="", help="path to rnn lm model", ) parser.addargument( "--lm-scale", metavar="lmscale", type=float, default=0.1,
  help="lm model scale for rescoring", ) parser.addargument( "--lodr-fst", metavar="file", type=str, default="", help="path to lodr fst model. used only when
  --lm is given.", ) parser.addargument( "--lodr-scale", metavar="lodrscale", type=float, default=-0.1, help="lodr scale for rescoring.used only when --lodrfst
  is given.", ) parser.addargument( "--debug", type=bool, default=false, help="true to show debug messages", ) parser.addargument( "--sample-rate", type=int,
  default=16000, help="""sample rate of the feature extractor. must match the one expected by the model. note: the input sound files can have a different sample
  rate from this argument.""", ) parser.addargument( "--feature-dim", type=int, default=80, help="feature dimension. must match the one expected by the model",
  ) parser.addargument( "soundfiles", type=str, nargs="+", help="the input sound file(s) to decode. each file must be of wave" "format with a single channel,
  and each sample has 16-bit, " "i.e., int16t. " "the sample rate of the file can be arbitrary and does not need to " "be 16 khz", ) return parser.parseargs()
  def assertfileexists(filename: str): assert path(filename).isfile(), ( f"{filename} does not exist!n" "please refer to "
  "https://k2-fsa.github.io/sherpa/onnx/pretrainedmodels/index.html to download it" ) def readwave(wavefilename: str) - tuple[np.ndarray, int]: """ args:
  wavefilename: path to a wave file. it should be single channel and each sample should be 16-bit. its sample rate does not need to be 16khz. returns: return a
  tuple containing: - a 1-d array of dtype np.float32 containing the samples, which are normalized to the range [-1, 1]. - sample rate of the wave file """ with
  wave.open(wavefilename) as f: assert f.getnchannels() == 1, f.getnchannels() assert f.getsampwidth() == 2, f.getsampwidth() it is in bytes numsamples =
  f.getnframes() samples = f.readframes(numsamples) samplesint16 = np.frombuf

### id: W2-C18#97f7a753db

- **cid:** W2-C18
- **claim:** In the sherpa-onnx offline example, the LODR FST is used only when an RNN LM is also given.
- **quote:** Path to LODR FST model. Used only when --lm is given.
- **judges_said:** Quote says 'when --lm is given' but does not state --lm is an RNN LM.
- **window:** ault="", type=str, help="path to the model.onnx for the tdnn model of the yesno recipe", ) parser.addargument( "--num-threads", type=int,
  default=1, help="number of threads for neural network computation", ) parser.addargument( "--whisper-encoder", default="", type=str, help="path to whisper
  encoder model", ) parser.addargument( "--whisper-decoder", default="", type=str, help="path to whisper decoder model", ) parser.addargument(
  "--whisper-language", default="", type=str, help="""it specifies the spoken language in the input audio file. example values: en, fr, de, zh, jp. available
  languages for multilingual models can be found at https://github.com/openai/whisper/blob/main/whisper/tokenizer.pyl10 if not specified, we infer the language
  from the input audio file. """, ) parser.addargument( "--whisper-task", default="transcribe", choices=["transcribe", "translate"], type=str, help="""for
  multilingual models, if you specify translate, the output will be in english. """, ) parser.addargument( "--whisper-tail-paddings", default=-1, type=int,
  help="""number of tail padding frames. we have removed the 30-second constraint from whisper, so you need to choose the amount of tail padding frames by
  yourself. use -1 to use a default value for tail padding. """, ) parser.addargument( "--blank-penalty", type=float, default=0.0, help=""" the penalty applied
  on blank symbol during decoding. note: it is a positive value that would be applied to logits like this logits[:, 0] -= blankpenalty (suppose logits.shape is
  [batchsize, vocab] and blank id is 0). """, ) parser.addargument( "--decoding-method", type=str, default="greedysearch", help="valid values are greedysearch
  and modifiedbeamsearch", ) parser.addargument( "--lm", metavar="file", type=str, default="", help="path to rnn lm model", ) parser.addargument( "--lm-scale",
  metavar="lmscale", type=float, default=0.1, help="lm model scale for rescoring", ) parser.addargument( "--lodr-fst", metavar="file", type=str, default="",
  help="path to lodr fst model. used only when --lm is given.", ) parser.addargument( "--lodr-scale", metavar="lodrscale", type=float, default=-0.1, help="lodr
  scale for rescoring.used only when --lodrfst is given.", ) parser.addargument( "--debug", type=bool, default=false, help="true to show debug messages", )
  parser.addargument( "--sample-rate", type=int, default=16000, help="""sample rate of the feature extractor. must match the one expected by the model. note:
  the input sound files can have a different sample rate from this argument.""", ) parser.addargument( "--feature-dim", type=int, default=80, help="feature
  dimension. must match the one expected by the model", ) parser.addargument( "soundfiles", type=str, nargs="+", help="the input sound file(s) to decode. each
  file must be of wave" "format with a single channel, and each sample has 16-bit, " "i.e., int16t. " "the sample rate of the file can be arbitrary and does not
  need to " "be 16 khz", ) return parser.parseargs() def assertfileexists(filename: str): assert path(filename).isfile(), ( f"{filename} does not exist!n"
  "please refer to " "https://k2-fsa.github.io/sherpa/onnx/pretrainedmodels/index.html to download it" ) def readwave(wavefilename: str) - tuple[np.ndarray,
  int]: """ args: wavefilename: path to a wave file. it should be single channel and each sample should be 16-bit. its sample rate does not need to be 16khz.
  returns: return a tuple containing: - a 1-d array of dtype np.float32 containing the samples, which are normalized to the range [-1, 1]. - sample rate of the
  wave file """ with wave.open(wavefilename) as f: assert f.getnchannels() == 1, f.getnchannels() assert f.getsampwidth() == 2, f.getsampwidth() it is in bytes
  numsamples = f.getnframes() samples = f.readframes(numsamples) samplesint16 = np.frombuffer(samples, dtype=np.int16) samplesfloat32 =
  samplesint16.astype(np.float32) samplesfloat32 = samplesfloat32 / 32768 return samplesfloat32, f.getframerate() def main(): args = getargs()
  assertfileexists(args.tokens) assert args.numthreads 0, args.numth

### id: W2-C19#bc66eff94b

- **cid:** W2-C19
- **claim:** NeMo documents that applying the LM only to non-blank tokens can produce excessive blank predictions at higher LM weights, increasing deletions.
- **quote:** This can lead to excessive blank predictions at higher LM weights, increasing deletion errors.
- **judges_said:** The condition 'applying the LM only to non-blank tokens' is not in the quote.
- **window:** . python examples/asr/speechtotexteval.py pretrainedname=nvidia/parakeet-ctc-1.1b amp=false ampdtype=bfloat16 matmulprecision=high
  computedtype=bfloat16 presortmanifest=true cuda=0 batchsize=32 datasetmanifest=<path to the evaluation json manifest file ctcdecoding.beam.ngramlmmodel=<path
  to the .nemo/.arpa file of the ngpu-lm model ctcdecoding.beam.ngramlmalpha=0.2 ctcdecoding.beam.beamsize=12 ctcdecoding.beam.beambeta=1.0
  ctcdecoding.strategy="beambatch" ctcdecoding.beam.allowcudagraphs=true rnn-t/tdt decoding with ngpu-lm greedy search: you can run ngpu-lm shallow fusion
  during greedy rnn-t / tdt decoding using the following command: python examples/asr/speechtotexteval.py pretrainedname=nvidia/parakeet-rnnt-1.1b amp=false
  ampdtype=bfloat16 matmulprecision=high computedtype=bfloat16 presortmanifest=true cuda=0 batchsize=32 datasetmanifest=<path to the evaluation json manifest
  file rnntdecoding.greedy.ngramlmmodel=<path to the .nemo/.arpa file of the ngpu-lm model rnntdecoding.greedy.ngramlmalpha=0.2
  rnntdecoding.greedy.allowcudagraphs=true rnntdecoding.strategy="greedybatch" note to run the inference with tdt model, you need to provide pretrained tdt
  model in pretrainedname field (for example nvidia/parakeet-tdtctc-1.1b ). beam search: during rnn-t / tdt beam search, each hypothesis is scored using the
  following formula: finalscore = acousticscore + ngramlmalpha lmscore where: - acousticscore is the score predicted by the asr. - lmscore is the score
  predicted by the ngpu-lm lm. - ngramlmalpha is the weight given to the language model. final hypotheses is chosen based on the normalized score finalscore /
  seqlength. blank scoring in transducer models transducer models include a blank symbol (∅) for frame transitions, while lms do not model blanks. during
  shallow fusion, the lm is typically applied only to non-blank tokens: [begin{split}ln p{text{tot}}[k] = begin{cases} ln p[k] + lambda ln p{text{lm}}[k], & k
  in v ln p[emptyset], & k = emptyset end{cases}end{split}] this can lead to excessive blank predictions at higher lm weights, increasing deletion errors. nemo
  supports a blank-aware scoring method that adjusts lm contributions to better balance predictions: [begin{split}ln p{text{tot}}[k] = begin{cases} ln p[k] +
  lambda ln((1 - p[emptyset]) cdot p{text{lm}}[k]), & k in v (1 + lambda) ln p[emptyset], & k = emptyset end{cases}end{split}] early vs. late pruning in shallow
  fusion, lm and asr scores can be combined at different stages: - early pruning: asr selects top hypotheses, then lm rescoring is applied. efficient for small
  beams. - late pruning: asr and lm scores are combined before pruning. more accurate but requires full-vocab lm queries. for transducer models, late pruning
  with the blank-aware scoring method generally yields better performance than the standard approach. beam search strategies: in nemo fully batched
  implementation of following strategies are supported: - malsdbatch: fully batched implemention of modified alignment-length synchronous decoding
  [[alsd]](alsd), supporting both rnnt and tdt models. - maesbatch: fully batched implemention of modified adaptive expansion search [[aes]](aes), supporting
  for only rnnt models. cudagraphs are not supported. the following is the list of the adjustable arguments of batched ctc decoding algorithm beambatch:
  argument type strategy default description -------------------- -------- ----------------------- ----------------
  ---------------------------------------------------------------------------------------------- ngramlmalpha float malsdbatch, maesbatch required weight factor
  applied to the language model scores. beamsize int malsdbatch, maesbatch 4 beam size. pruningmode str malsdbatch, maesbatch late mode for hypotheses pruning.
  can be early or late. blanklmscoremode str malsdbatch, maesbatch lmweightedfull mode for blank symbol scoring. can be noscore or lmweightedfull
  maxsymbolsperstep int malsdbatch 10 max symbols to emit on each step to avoid infinite looping. maesnumstep int maesbatch 2 number of adaptive steps to take.
  maesexpansionbeta float maesbatch

### id: W2-C21#9d40c0d00f

- **cid:** W2-C21
- **claim:** Personalized LMs trained on each user's text-only data lowered average per-user WER on UserLibri in streaming and non-streaming models, by 2.5 for
  test-other users when streaming.
- **quote:** We are able to lower the average word error rate per user across both sets in streaming and nonstreaming models, including an improvement of 2.5
  for the harder set of test-other users when streaming.
- **judges_said:** Quote does not mention personalized LMs 'trained on each user's text-only data' or 'UserLibri'.
- **window:** url: https://arxiv.org/abs/2207.00706 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- userlibri: a dataset for asr
  personalization using only text authors: theresa breiner, swaroop ramaswamy, ehsan variani, shefali garg, rajiv mathews, khe chai sim, kilol gupta, mingqing
  chen, lara mcconnaughey published: 2022-07-02 categories: eess.as, cs.cl, cs.lg arxiv: 2207.00706 --- abstract personalization of speech models on mobile
  devices (on-device personalization) is an active area of research, but more often than not, mobile devices have more text-only data than paired audio-text
  data. we explore training a personalized language model on text-only data, used during inference to improve speech recognition performance for that user. we
  experiment on a user-clustered librispeech corpus, supplemented with personalized text-only data for each user from project gutenberg. we release this
  user-specific librispeech (userlibri) dataset to aid future personalization research. librispeech audio-transcript pairs are grouped into 55 users from the
  test-clean dataset and 52 users from test-other. we are able to lower the average word error rate per user across both sets in streaming and nonstreaming
  models, including an improvement of 2.5 for the harder set of test-other users when streaming.

### id: W2-C22#37c3e99689

- **cid:** W2-C22
- **claim:** Whisper-LM reported up to 51% improvement in-distribution and up to 34% out-of-distribution from statistical (n-gram) LMs, with LLMs giving
  moderate but consistently robust gains.
- **quote:** We obtained improvements up to 51% for in-distribution datasets and up to 34% for out-of-distribution sentences using statistical language models,
  while large language models provided moderate but consistently robust improvement across diverse linguistic contexts.
- **judges_said:** Quote says 'statistical language models'; the '(n-gram)' specification is added.
- **window:** url: https://arxiv.org/abs/2503.23542 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- whisper-lm: improving asr models
  with language models for low-resource languages authors: xabier de zuazo, eva navas, ibon saratxaga, inma hernáez rioja published: 2025-03-30 categories:
  cs.cl arxiv: 2503.23542 --- abstract automatic speech recognition systems have undoubtedly advanced with the integration of multilingual and multitask models
  such as whisper, which have shown a promising ability to understand and process speech across a wide range of languages. despite their robustness, these
  models often fall short in handling the linguistic distinctions of minority languages. this study addresses this gap by integrating traditional and novel
  language models with fine-tuned whisper models to raise their performance in less commonly studied languages. through rigorous fine-tuning and evaluation
  across multiple datasets, we demonstrate substantial improvements in word error rate, particularly in low-resource scenarios. our approach not only does take
  advantage of the extensive data whisper was pre-trained on, but also complements its linguistic adaptability by incorporating language models. we obtained
  improvements up to 51% for in-distribution datasets and up to 34% for out-of-distribution sentences using statistical language models, while large language
  models provided moderate but consistently robust improvement across diverse linguistic contexts. the findings reveal that, while the integration reliably
  benefits all model sizes, the extent of improvement varies, highlighting the importance of optimized language model parameters. finally, we emphasize the
  importance of selecting appropriate evaluation parameters when reporting the results using transformer-based asr models. in summary, this research clears the
  way for more inclusive asr technologies that perform better across languages by enriching their linguistic knowledge. for further implementation details of
  this study, the technical documentation and source code are available at http://www.github.com/hitz-zentroa/whisper-lm.

### id: W2-C24#f230437e18

- **cid:** W2-C24
- **claim:** Whisper-LM attributes the weak large-model results partly to LM parameters tuned on Tiny models that may not scale to larger architectures.
- **quote:** This could be indicative of the limitations of the current LM parameters used, which were optimized based on the Tiny models and may not scale
  correctly across larger model architectures.
- **judges_said:** Quote's hedge 'could be indicative' is strengthened to an attribution of cause ('attributes ... partly').
- **window:** models with a 5-gram language model compared with the previous fine-tuned results without the language model. id datasets are listed at the top,
  and ood datasets are listed at the bottom. values indicating the highest improvements are marked in bold, and negative reductions are highlighted in red.
  significance levels are indicated as follows: pa<0.05ptextsuperscript{a}<0.05, pb<0.01ptextsuperscript{b}<0.01, pc<0.001ptextsuperscript{c}<0.001,
  no-superscript meaning no significance. language dataset tiny base small medium large l-v2 l-v3 -------- -------- ----- ----- ----- ------ ----- ----- -----
  basque cv13 +37%c +45%c +50%c +50%c +49%c +48%c +51%c galician cv13 +32%c +39%c +40%c +39%c +35%c +33%c +38%c catalan cv13 +14%c +14%c +11%c 0%c +4%c +7%c
  +7%c spanish cv13 +22%c +24%c +25%c +23%c +19%c +19%c +18%c basque ahomytts +9%c +29%c +23%c +34%c +30%c +31%c +30%c basque slr76 +21%c +22%c +22%c +22%c
  +20%c +20%c +23%c galician fleurs +14%c +15%c +8%c -3%a -2%c -1%c -4% galician slr77 +21%c +20%c +20%c +16%c +16%c +15%c +14%c catalan fleurs +13%c +12%c
  +12%c +5%c -1%c +1%c +7%c catalan slr69 +19%c +18%c +19%c +13%c +13%c +13%c +12%c spanish fleurs +7%c +5%c -8% +1%c 0%c 0%b -1%b spanish mls +4%c +9%c -2%c
  -9%c -5%c -17% -10% the results show remarkable improvements in id datasets, with the large-v3 model in the basque common voice dataset improving by up to
  51%. the improvements for ood datasets reach up to 34%, as observed in the medium model for the basque language in the fleurs dataset. contrary to fine-tuning
  results, adding language models still benefits the smaller models of high-resource languages, such as spanish, or, alternatively, it helps mitigate some of
  the performance declines observed during fine-tuning. nonetheless, as it happens with fine-tuning, it still does not consistently benefit large models. for
  example, when tested on spanish ood datasets like fleurs and mls, the large, large-v2, and large-v3 models often show minimal to negative improvements. this
  could be indicative of the limitations of the current lm parameters used, which were optimized based on the tiny models and may not scale correctly across
  larger model architectures. additionally, the quality of corpora used for training the language models might also be influencing these scores. with regard to
  the statistical effect of n-grams integration, the differences are very highly significant (w=186.0w=186.0, p=9.95⋅10-13p=9.95cdot 10^{-13}), demonstrating
  the value of this method. most of the individual score changes are also statistically significant, as shown in tables 4's superscripts, with only a few
  exceptions in high-resource or large models. to summarize, smaller models benefit from lm integration in all the cases tested here, suggesting that language
  models can raise performance where fine-tuning alone may not suffice. 5.1.3 large language model integration results with respect to the integration of large
  language models with the fine-tuned whisper models, the scores consistently show performance improvements across all tested languages and datasets, albeit
  with more modest gains compared to n-gram lm integrations. table 5 displays the relative error reductions achieved by adding llms to the fine-tuned models.
  table 5: the relative error reduction for fine-tuned models with a large language model compared with the fine-tuned results without any language model. id
  datasets are listed at the top, and ood datasets are listed at the bottom. values indicating the biggest improvements are marked in bold, and values that
  improved over 5-gram lm results are underlined. significance levels are indicated as follows: pa<0.05ptextsuperscript{a}<0.05,
  pb<0.01ptextsuperscript{b}<0.01, pc<0.001ptextsuperscript{c}<0.001, no-superscript meaning no significance. language dataset tiny base small medium large l-v2
  l-v3 -------- -------- ----- ----- ----- ------ ----- ----- ----- basque cv13 +18%c +20%c +23%c +19%c +16%c +16%c +16%c galician cv13 +8%c +9%c +7%c +6%c +1%c
  +3%c +4%c catalan cv13 +6%c +6%c +5%c +1%c +3%c +4%c +3%c spanish cv13 +7%c +8%c +6%c +6%c +5%c +4%c +4%c basque ahomytts +18%c +17%c +19%c +17%c +16%b +16%b
  +15%a basque slr76 +15

### id: W2-C25#b69f542d22

- **cid:** W2-C25
- **claim:** Whisper-LM found that too many LM-weight optimization trials can overfit the tuning data and perform worse on new datasets.
- **quote:** The number of trials is essential: making too few trials will not improve the results, and too many trials may lead to overfitting to the dataset,
  performing worse in new datasets, and not generalizing correctly.
- **judges_said:** The quote speaks of 'trials' generally and does not say they are 'LM-weight optimization' trials.
- **window:** proach to 5-gram language models for simplicity and to include a long enough linguistic context. concerning the parameter values to use, proper
  optimization of the αalpha and βbeta in equation 1 is indispensable to integrate the whisper neural model with it smoothly. we employed a bayesian
  optimization approach using the optuna framework [72] for this optimization process. this process involves optimizing the parameters αalpha and βbeta to
  minimize the character error rate (cer) [73] or the word error rate (wer) [74], depending on the characteristics of the language. for our optimization, optuna
  uses its default single-objective sampler, the tree-structured parzen estimator (tpesampler) [75]. the tpesampler models the probability distribution of
  parameters using two gaussian mixture models, one for parameters leading to better objective values and another for the rest. the sampler then selects new
  parameters by maximizing the ratio of these two models, concentrating the search on areas of the parameter space that lead to improved performance outcomes.
  for the search process to be more feasible, we have constrained the range of values of αalpha and βbeta parameters to be between 0 and 5. our objective
  function for the optimization performed here measures the transcription error (wer in our case) of predictions made by the whisper model, adjusted using the
  5-gram model scores. for each trial, a different value of αalpha and βbeta is suggested, and they are used to transcribe the train and validation dataset
  examples. it is crucial to avoid using the test split at this stage, as the model is prone to rapidly overfitting to it, leading to overly optimistic results
  in the optimized split. due to the slowness of the search process, we parallelized it by loading up to 32 model instances in the same gpu at the same time
  and, hence, having multiple trials running simultaneously. the optimization was conducted in over 100 trials, systematically exploring the parameter space.
  the number of trials is essential: making too few trials will not improve the results, and too many trials may lead to overfitting to the dataset, performing
  worse in new datasets, and not generalizing correctly. also, for efficiency, all optimizations were performed using only the tiny models, and the resulting
  parameters were then reused for the other model sizes. this approach of reusing the parameters for the other model sizes will probably not provide the best
  results in the large models. still, in our experiments, it works well enough for an initial approach and is recommended due to the resource-intensive nature
  of the optimization process. to summarize, this method will improve the fine-tuned models by adapting the whisper model to account for linguistic
  characteristics captured by the language models, improving overall performance across different linguistic environments. that is to say, it ensures that the
  whisper decoder's knowledge, which is general to all languages, is complemented by specific linguist statistical knowledge of the language models. 3.3 using
  whisper with large language models following a similar approach to the integration of n-gram models, we extended our methodology to incorporate large language
  models (llms) with whisper, utilizing the same adjustment equation (equation 1). this integration aims to take advantage of the broader contextual knowledge
  of llms to further improve whisper's performance, especially in terms of generalizability and robustness. for an efficient integration process, we made
  several adaptations: the range of parameter values (αalpha and βbeta) was constrained to the interval [0, 3], and a subset of 4000 randomized recordings from
  both training and validation splits was used for a more manageable computation. this integration was performed in parallel across 7 gpus to accelerate the
  optimization, which involved 100 trials, similar to the n-gram model integration. we leveraged specific llms optimized for particular languages: latxa 7b v1.2
  for basque [76] (based on llama 2 [64]), carballo cerebras 1.3b for galician [77] (based on flor 6.3b [78]), and flor 6.3b for both catalan and spanish [78]
  (based on bloom-7.1b [79] an

### id: W2-C26#4cf9cbdf56

- **cid:** W2-C26
- **claim:** ProGRes, which rescores and expands ASR n-best lists with LLMs, reported 5% to 25% relative WER improvement across different speech recognizers.
- **quote:** We evaluated our approach using different speech recognizers and observed significant relative improvement in the word error rate (WER) ranging
  from 5% to 25%.
- **judges_said:** Quote does not state the method 'rescores and expands n-best lists with LLMs'.
- **window:** url: https://arxiv.org/abs/2409.00217 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- progres: prompted generative
  rescoring on asr n-best authors: ada defne tur, adel moumen, mirco ravanelli published: 2024-08-30 categories: cs.cl, cs.sd, eess.as arxiv: 2409.00217 ---
  abstract large language models (llms) have shown their ability to improve the performance of speech recognizers by effectively rescoring the n-best hypotheses
  generated during the beam search process. however, the best way to exploit recent generative instruction-tuned llms for hypothesis rescoring is still unclear.
  this paper proposes a novel method that uses instruction-tuned llms to dynamically expand the n-best speech recognition hypotheses with new hypotheses
  generated through appropriately-prompted llms. specifically, we introduce a new zero-shot method for asr n-best rescoring, which combines confidence scores,
  llm sequence scoring, and prompt-based hypothesis generation. we compare llama-3-instruct, gpt-3.5 turbo, and gpt-4 turbo as prompt-based generators with
  llama-3 as sequence scorer llm. we evaluated our approach using different speech recognizers and observed significant relative improvement in the word error
  rate (wer) ranging from 5% to 25%.

### id: W3-C07#957a67c056

- **cid:** W3-C07
- **claim:** SpellMapper false positives are user-vocabulary phrases hallucinated into unrelated text; the paper's example corrupts the phrase "an artist’s
  right to fail".
- **quote:** is affected by the ratio of false positives - hallucinating user phrases in the unrelated text, e.g., an artist’s right to fail
- **judges_said:** The quote's 'e.g., an artist's right to fail' does not say that phrase is the one corrupted, and false positives are only said to affect a
  ratio.
- **window:** e nature of spellchecking implies that we want to pay more attention to how fragments are similar letter-by-letter than the meaning of the words.
  to achieve this, we tokenize the input sequence into individual characters, replacing the space symbol with an underscore. the spellmapper learns new
  character embeddings during training. we enhance our model with information from subword embeddings by passing the same input through standard bert
  tokenization and concatenating subword embeddings to the embeddings of each character that belongs to this subword. while the model works on character level,
  adding subword embeddings may help the model better understand the context and reduce false positives by a quarter. 3.4 metrics we use word error rate (wer)
  to compare transcripts corrected with spellmapper and the baseline asr output. we also develop a procedure that imitates the "ideal spellchecker" to estimate
  maximum wer improvement with the given vocabulary, since the post-correction results highly depend on the vocabulary properties, e.g., size, minimum length,
  word frequencies, and their occasional similarity to frequent phrases. the "ideal spellchecker" first aligns reference and baseline asr transcription to get
  nonidentical fragments. if a reference fragment exists in the custom vocabulary, we count it as successfully corrected. the resulting "ideal" wer gives us a
  lower bound on the best potential improvement with the given vocabulary. additionally, we calculate diff-keyword-dependent precision and recall following
  keyword-dependent metrics from [5]. we do not count occurrences where the correct user phrase was present in both the original and corrected asr hypothesis
  (80-85% in our experiments), and only consider cases where was some change, counting better, missed and false positive(fp) cases. recall (1) measures the
  model's ability to identify user phrases disregarding that asr can misrecognize them, e.g., "time we of derby" =⁣= "tyne wear derby". precision (2) is
  affected by the ratio of false positives - hallucinating user phrases in the unrelated text, e.g., an artist's right to fail =⁣= an artist's reilly to fail.
  recall=betterbetter+missedrecall=frac{better}{better+missed} (1) --- --------------------------------------------------------------------------------- --- ---
  precision=betterbetter+fpprecision=frac{better}{better+fp} (2) --- ------------------------------------------------------------------------------ --- --- we
  also calculate top 10 recall for the candidates produced by the retrieval algorithm. its comparison with final recall reveals how many correct candidates were
  lost at the retrieval stage versus lost at the stage of neural model or post-processing. table 2: spellchecking results w.r.t. 3 datasets and 2 baselines
  conformer models (table 3). spellchecking gives 6.4-21.4% relative wer improvement and allows to regain 49-68% of maximum "ideal" wer improvement. the metrics
  are described in sec. 3.4. dataset users utte- rances max/avg vocab size asr model baseline wer % spellcheck wer % "ideal" wer % recall % precision % top 10
  recall % --------- ----- ------------ ------------------ --------- -------------- ---------------- ------------- -------- ----------- --------------- swc 1341
  61370 1341/172 ctc 6.69 5.26 4.46 67 87.4 90.4 rnnt 6.07 4.93 4.12 62.9 85.6 88.1 spgi 1114 39341 86/21 ctc 5.88 5.50 5.33 55 88.7 84.5 rnnt 5.71 5.32 5.12
  53.2 88.5 82.7 userlibri 99 5559 192/43 ctc 3.35 2.89 2.52 61.7 82.3 83.9 rnnt 2.77 2.44 2.09 54.5 77.6 74.1 table 3: pre-trained models used in this work.
  model name source --------------------------------------------- ------------------------------------ from <https://huggingface.co: bert
  huawei-noah/tinybertgeneral6l768d from <https://catalog.ngc.nvidia.com/models: conformer-ctc sttenconformerctclarge conformer-rnnt
  sttenconformertransducerlarge mel-spectrogram ttsenfastpitch vocoder ttshifigan 4 experiments 4.1 datasets 4.1.1 corpus for n-gram mappings for the collection
  of n-gram mappings, we use a corpus of 4.5m wikipedia headings from the yago database [17]. we synthesize audio for each head

### id: W3-C09#a41c522baf

- **cid:** W3-C09
- **claim:** Apple's phonetic search plus rescoring improves WER by 4.4–7.6% relative on benchmarks of popular movie titles.
- **quote:** We find that our approach improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles
- **judges_said:** The method 'phonetic search plus rescoring' is not described in the quote, which says only 'our approach'.
- **window:** url: https://www.isca-archive.org/interspeech2025/vangysel25interspeech.pdf content-type: application/pdf method: markit notes: converted with
  markit --- <!-- page 1 -- interspeech 2025 17-21 august 2025, rotterdam, the netherlands phonetically-augmented discriminative rescoring for voice search
  error correction 1 1 1 1 christophe van gysel, maggie wu, lyan verwimp, caglar tirkaz , 1 marco bertola, zhihong lei 2,∗ , youssef oualil1 1apple, usa; 2meta,
  usa {cvangysel, maggiewu, lverwimp, c tirkaz, marco bertola, youalil}@apple.com, leizh@meta.com abstract end-to-end (e2e) automatic speech recognition (asr)
  models are trained using paired audio-text samples that are expensive to obtain, since high-quality ground-truth data requires human annotators. voice search
  applications, such as digital media players, leverage asr to allow users to search by voice as opposed to an on-screen keyboard. however, recent or in-
  frequent movie titles may not be sufficiently represented in the e2e asr system's training data, and hence, may suffer poor recognition. in this paper, we
  propose a phonetic correction system that consists of (a) a phonetic search based on the asr model's output that generates phonetic alternatives that may not
  be considered by the e2e system, and (b) a rescorer component that combines the asr model recognition and the phonetic alternatives, and select a final system
  output. we find that our approach improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles over a series of compet- itive
  baselines. index terms: spoken entity correction, voice search, speech recognition, virtual assistants 1. introduction modern automatic speech recognition
  (asr) systems consist of an end-to-end (e2e) neural model that outputs transcribed text directly given audio as input. e2e asr models are trained using paired
  audio-text samples [1] that are expensive to obtain. digital media players allow users to playback digital con- tent (e.g., movies) on a television, and to
  search by voice through a virtual assistant (va) that uses asr to transcribe a spoken query into text [2, 3, 4]. movie catalogs offered by streaming services
  are extensive and grow significantly over time. in 2024, ∼18k new movies were added to the internet movie database (imdb) [5]. e2e asr systems can have dif-
  ficulty correctly recognizing entity names, such as movie titles, that are not well-represented in its paired training data- e.g., when a movie becomes
  popular after the training data cut-off date. take as an example the query "play pandorum", instructing the va to play the 2009 sci-fi/horror movie pandorum,
  ranked within the top-5k most popular movies on imdb in december 2024. since the phrase pandorum is not common in english, and the process of obtaining new
  data and retraining the model is expensive, the asr system misrecognizes the query as "play pandora"-instead instructing the va to launch the pandora music
  app. in addition to problems related to emerging entities, paired audio-text training data is often limited to the order of 100 mil- lion instances. while
  that may seem like an abundant amount work performed while at apple. of data, vas handle multiple query types (e.g., device control, web search). an analysis
  of the randomly sampled, representative and anonymized user interactions of a popular va deployed on digital media players in the u.s. shows that media
  catalog search makes up ∼12% of traffic. hence, under the assumption of 100m training samples, ∼

### id: W3-C10#a8c70ee5e8

- **cid:** W3-C10
- **claim:** In Apple's phonetic correction, phone confusion probabilities are learned by aligning phonetic hypotheses with ground-truth transcriptions and
  estimating the confusion probabilities directly from the alignment.
- **quote:** are learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment
- **judges_said:** The quote's subject is missing, so 'phone confusion probabilities' is not stated.
- **window:** tic transcription o. take as an example the query "sherlock holmes" with ipa pronunciation ""s 3 :r l 6 k "h o✡ m z", and the asr system's
  recognized pronunciation ""s 3 :r h a m z" corresponding to the transcription "sherhams". in this case there would have been 3 deletions ("l 6 k") and 2
  substitutions ("h → h, o✡ → a). 2.1.1. hidden markov model fig. 1 depicts a single step in our hmm. the phonetic lm that makes up part of the hidden states of
  the hmm is obtained through the dynamic composition [23, 24] of (a) a unigram lexicon finite state transducer (fst) [25], l, that maps with phonetic units as
  input and words as output, and (b) a word-based finite state acceptor (fsa) [25], g, that assigns a probability to a word sequence. the transition
  probabilities between states in lg corre- spond to the lm probabilities, with the word-level probability mass in l distributed across phonetic states through
  weight pushing [25]. after exploring an arc in the phonetic lm label with phonetic unit p ∈ p, we reach an emitting state with emission probability
  distribution p (o ∣ p) (§2.1.2) where o ∈ p ̄ with p ̄ = p ∪ {ε}. we allow to emit ε to support deletions, i.e., the observation is missing phone p that
  occurs in the phonetic lm. when o ∈ p, the emission probability represents the similarity between the observed phone o and the phone p that occurs within the
  lm, and models identity or substitution operations. to support insertions, i.e., phones that occur in the observation and are unlikely under the phonetic lm,
  we prefix ev- ery state in lg with a sub-graph i that leads to an emitting state with probability p ins and with probability 1 -p ins to its corresponding
  state in lg. the emitting state in i has emission probability distribution p (o ∣ ε), allowing the hmm to accept observations without traversing arcs in the
  phonetic lm (lg). 2.1.2. phonetic confusion, deletion and insertion the emission probabilities p (o ∣ o ' ) with o,o ' ∈ p ̄ and insertion probability p ins
  are learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment [22]. for a
  set of development utterances u ∈ u, we obtain phonetic transcription o u from our asr system (§3.1) ' and align them to ground-truth phonetic transcription o
  u using needleman-wunsch (nw) [26], resulting in the multiset of alignment pairs a (u) = {(o i ,o ' i )} i between the two sequences with mini- mal edit
  distance. symbols in o u that cannot be matched to any symbol in o ' u , or vice versa, are aligned with ε (i.e., the gap symbol in the nw algorithm). we
  subsequently count the occurrence of alignment pairs across all utterances of u. let count (o,o ' ) denote the occurrence of pair (o,o ' ) in multiset a (u)=⋃
  u ∈ua (u), then we have: ' ' count (o,o) ∑ p ∈p ̄count (p,ε) p (o ∣ o) = ' , p ins = ∑ p ∈p ̄count (p,o) ∣a (u)∣ where ∣a (u)∣ is the number of alignment
  pairs across all utterances of u. 2.1.3. alternative generation we generate an m-best list of phonetic alternatives after the primary asr recognition process
  ends, by selecting the phonetic transcription from the asr n-best with the largest likelihood under the monophone am, and subsequently running viterbi
  decoding [27] on the hmm described above. the benefit of <!-- page 3 -- table 1: overview of mathematical notation and features used during rescoring. (a)
  legend of notation. notation description k combined number of top-hypotheses from the primary asr process (top-n) and ptt (top-m) h ∗top-1 hypothesis of the
  asr process ✶ (⋅) indicator function, evaluates to 1 if expression is true and 0 otherwise z (⋅) z-score normalization function applied over the hypotheses in
  the combined k-best list cphon(h ∣ h∗) phonetic distance (§2.1.2) of hypothesis h w.r.t. h∗ ∣phone (h)∣ phone length of hypothesis h provided by
  force-alignment with monophone am cac(h) acoustic cost of hypothesis h through force-alignment with monophone am p (h ∣ ck) lm probability of hypothesis h
  under component ck pinterp(h) interpolated lm probability of hyp. h using dynamic weights that maximize the prob. of the k hypot

### id: W3-C21#df6e5631a2

- **cid:** W3-C21
- **claim:** OpenPhonemizer is designed as a drop-in replacement for espeak's phonemizer so that it can be used in software that is not GPL licensed.
- **quote:** OpenPhonemizer is designed to be a drop-in replacement for espeak's phonemizer. This means you can use DeepPhonemizer in your software even if your
  software is not GPL licensed.
- **judges_said:** The claim's 'so that' adds purpose where the quote states only a consequence ('This means you can use...').
- **window:** ur session. you switched accounts on another tab or window. reload to refresh your session. dismiss alert this repository was archived by the
  owner on mar 15, 2026. it is now read-only. neuralvox openphonemizer public archive - notificationsyou must be signed in to change notification settings -
  fork9 (9) - star112 (112)you must be signed in to star a repository about an espeak-compatible, permissively-licensed ipa phonemizer (g2p) based on
  deepphonemizer. usable as a drop-in replacement for espeak's gpl phonemizer. neuralvox.github.io/openphonemizer resources readme bsd-3-clause-clear license
  activity custom properties stars 112 stars watchers 4 watching forks 9 forks report repository main branchestags go to file code open more actions menu latest
  commit history 64 commits 64 commits folders and files name name last commit message last commit date
  --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
  ---
  --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
  ------------------- ---------------- .github/workflows .github/workflows openphonemizer openphonemizer training training .gitignore .gitignore license license
  readme.md readme.md training.md training.md fixpt.py fixpt.py setup.py setup.py train.py train.py view all files repository files navigation warning
  openphonemizer is no longer being maintained. i'm developing a new, improved phonemizer here. (repository will be made public shortly, license will be
  osi-compliant) openphonemizer code / audio samples / models / live demo / dataset a permissively licensed, open sourced, local ipa phonemizer (g2p) powered by
  deep learning. this phonemizer attempts to replicate the espeak phonemizer while remaining permissively-licensed. openphonemizer is designed to be a drop-in
  replacement for espeak's phonemizer. this means you can use deepphonemizer in your software even if your software is not gpl licensed. openphonemizer is
  heavily based on the amazing deepphonemizer. the main changes are the model checkpoints, which more closely resemble espeak's phonemizer. optional
  gpl-licensed portions are available here. features - permissively licensed & open source - fast & efficient - works well with tts models that depend on
  phonemizer or espeak - automatic gpu acceleration (cuda/mps) if available project - project status: alpha - supported languages: english (more coming soon!
  what languages do you want? let me know!) installation easily install openphonemizer: pip install -u openphonemizer or, install the latest version from git:
  pip install -u "openphonemizer @ git+https://github.com/neuralvox/openphonemizer" usage openphonemizer from openphonemizer import openphonemizer phonemizer =
  openphonemizer() or specify a custom checkpoint path: openphonemizer('model.pt') phonemizer('test') phonemizer('hello this is a test') please note that by
  default, openphonemizer loads a built-in dictionary of words/phonemes. because storage is quite inefficient, the model is 100mb larger and uses more memory,
  however it is much faster. if you're low on vram, you can either run the model exclusively on cpu (disablegpu=true) or load a model without a dictionary. load
  without dictionary: from cachedpath import cachedpath from openphonemizer import openphonemizer phonemizer =
  openphonemizer(str(cachedpath('hf://openphonemizer/ckpt/bestmodelnooptim.pt'))) add disablegpu=true to run on cpu only phonemizer('test') phonemizer('hello
  this is a test') use autoregressive model: caution openphonemizer had a bug in the training script that caused significantly degraded performance. the
  autoregressive model has not yet been fixed. for now, please use the forward model. new: an autoregressive model is now available. the autoregressive model is
  more accurate but slightly slower. to use the autoregressive model: openphonemizer(str(cachedpath('hf://openphonemizer/autoreg-ckpt/bestmodel.pt')))
  evaluation we in

### id: W3-C23#3511365dc0

- **cid:** W3-C23
- **claim:** Dragon's spelling mode understands only letters and numbers, which makes it less likely to misinterpret speech.
- **quote:** It *only* understands letters and numbers, so it is less likely to misinterpret your speech.
- **judges_said:** Quote says 'it' without identifying that it is the spelling mode.
- **window:** url: https://www.nuance.com/products/help/dragon/dragon-for-mac6/enx/content/dictating/dictatingletters.html content-type: text/html method:
  native --- --- meta-author: "" meta-description: if you are trying to dictate a very unusual word, you may need to spell it out. you can dictate the english
  alphabet and a number of other characters. title: dictating letters metaomitted: "viewport; read the url with :raw for their values" --- menu dictating
  letters in this topic, learn how to: - spell words in dictation mode and spelling mode - dictate letters - dictate acronyms - dictate accents and other
  non-english letters if you are trying to dictate a very unusual word, you may find you need to spell it out. if you use the word frequently, you can add it to
  dragon's vocabulary. see adding a user vocabulary item for more information. recognition modes and spelling you can say the names of letters in dictation
  mode. spelling mode, however, will generally produce better results because: - it only understands letters and numbers, so it is less likely to misinterpret
  your speech. - it will not attempt to insert spaces if you pause between letters. to switch to spelling mode, just say switch to spelling mode. remember to
  say switch to dictation mode to return to dictation mode when you are done spelling. letters to type a letter: - say the name of the letter, e.g. a, b, etc. -
  if you are in spelling mode, you can use the international radio alphabet name of the letter. ![closedclick to view the international radio alphabet
  letters](javascript:void(0);) say: result: say: result: ------- ------- -------- ------- alpha a november n bravo b oscar o charlie c papa p delta d quebec q
  echo e romeo r foxtrot f sierra s golf g tango t hotel h uniform u india i victor v juliet j whiskey w kilo k x-ray x lima l yankee y mike m zulu z when
  saying a standard english letter name, you can precede the name of the letter by letter, e.g. letter a, letter b. this can help clarify what you are trying to
  say if you are in dictation mode. for example, "b" and "bee" sound the same, so letter b helps dragon interpret your speech correctly. to repeat a letter
  (that is, to say a letter that appears twice in succession): - say the letter name twice, e.g. a a or t t. - say the letter name preceded by double, e.g.
  double a or, in spelling mode only, double alpha. since "double u" sounds the same as "w," say u u or, in spelling mode, double uniform. spelling mode is
  designed for spelling out unusual words, so letters are lowercase by default. to capitalize a letter: - say cap followed by the name of the letter. - say caps
  on mode to capitalize multiple letters in a row. because dictation mode is not optimal for spelling out words, it assumes dictated letters are initials or
  acronyms (see examples below). letters are uppercase by default, unless dragon interprets the letter as a word (such as "a"). to lowercase a letter: - say
  lowercase followed by the name of a letter. - say no caps on to lowercase multiple letters in a row. see capitalization for more on using upper and

### id: W3-C26#cfafb78e46

- **cid:** W3-C26
- **claim:** A lightweight seq2seq system that generates a name spelling from varied user input outperforms a strong LM-driven rule-based baseline for spoken
  name capture.
- **quote:** we propose a lightweight Seq-2-Seq system which generates a name spell from a varying user input. Our proposed method outperforms the strong
  baseline which is based on LM-driven rule-based approach.
- **judges_said:** The scope 'for spoken name capture' is not stated in the quote.
- **window:** url: https://arxiv.org/abs/2203.15833 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- seq-2-seq based refinement of asr
  output for spoken name capture authors: karan singla, shahab jalalvand, yeon-jun kim, ryan price, daniel pressel, srinivas bangalore published: 2022-03-29
  categories: cs.cl, eess.as arxiv: 2203.15833 --- abstract person name capture from human speech is a difficult task in human-machine conversations. in this
  paper, we propose a novel approach to capture the person names from the caller utterances in response to the prompt "say and spell your first/last name".
  inspired from work on spell correction, disfluency removal and text normalization, we propose a lightweight seq-2-seq system which generates a name spell from
  a varying user input. our proposed method outperforms the strong baseline which is based on lm-driven rule-based approach.

### id: W4-C01#0076b762bb

- **cid:** W4-C01
- **claim:** Converted to accuracy, the Zesch et al. confusion-set detector scores .965 on the NEWS dataset with 52 confusion sets and a magnitude threshold of
  10.
- **quote:** Converting our metrics into accuracy, we obtain on the NEWS dataset an accuracy of .965 (for our 52 confusion sets and *µ* = 10), which is in the
  same ballpark
- **judges_said:** Quote gives µ = 10 but does not define it as a 'magnitude threshold' or the system as a confusion-set 'detector'.
- **window:** nces, which we consider to be almost rwse-free. in the wiki datasets, we know all rwse instances and create the corrected versions. in the
  educational dataset, we have no way of knowing a-priori where to find rwses, so we manually evaluate all triggered detection instances 8for german language
  texts, we used the multilingual vari- ant google/bert-base-multilingual-cased and the confusion sets defined by zesch (2012). to determine real false alarms.
  regarding missed rwse detections, we take the synthetic part of the news dataset, i.e. the news sentences where we introduced mistakes, and compute the miss
  rate as the number of instances where the original word is not selected divided by the to- tal number of all synthetic instances. in the wiki dataset, we do
  the same with the naturally occurring errors. in the educational dataset, we cannot easily compute miss rate as this would require a full normalization. 5
  results & discussion table 2 provides an overview of the high-level re- sults. we generally see very low false-alarm and miss rates on the news datasets.
  false alarms and misses increase by one order of magnitude on the datasets of documented rwses from wikipedia. also on the educational dataset, the
  false-alarm rate increases about 100-fold compared to the news dataset (from .001 to .107). however, we still consider such false alarm rates acceptable as
  about 90% of rwses are correctly identified, for which we then can provide feedback. it is hard to compare our results with previous results, as the
  originally used synthetic datasets are not available, different confusion sets were used, and results depend much on parameter choice (especially our
  magnitude parameter μ). carlson et al. (2001) report results on synthetic data for different prediction thresholds that serve a similar purpose as our
  parameter μ. they report a 'performance' (which we interpret as accuracy) of .981 for 19 highly frequent confusion sets, and .973 for a larger set of 265
  confusion sets. converting our metrics into accuracy, we obtain on the news dataset an accuracy of .965 (for our 52 confusion sets and μ = 10), which is in
  the same ballpark but as dis- cussed above not directly comparable. <!-- page 5 -- false seems appropriate, so we do not count this as a no alarm actual miss
  noalarmactualmiss ------------------ datasetrwseraterwsesratemany open from 8 or 9am but you can refer to [their] to news15,960.00160,632.005
  news-balanced15,454.01140,400.044confirm if your local restaurant is open during the christmas wiki49.08249.163period and what times they are trading.
  wiki-de30.00030.100 educational-.105-- clear error. table 2: overall rwse detection results with μ = 10. 5.1 qualitative analysis on news the 10,000 sentences
  trigger 15,960 confusion sets (see table 1 for the distribution) in the news dataset. our rwse detection method produces only 13 false alarms which we further
  analyze here. out of the 13 false alarms, we only consider three to be clear-cut mistakes. six false alarms can be attributed to contextual ambiguity that
  allows for both, the original and suggested token, to be ap- plicable. the remaining mistakes can be blamed on incomplete sentences or actual errors in the
  sentences. {country,county} this confusion set produces 3 related false alarms, e.g. an officer of the obe is awarded for distinguished regional or
  [county]-wide role in any field, through achievement or service to the community. in those cases both words of the confusion set appear plausible without
  knowing the broader context. {form,from} crowds were entertained by the broke fmx motocross stunt team, as well as a crowd pleasing display [form] the pony
  club games. this is probably a rwse in the original sentence and should not count as false alarm. {hole,whole} that's the [whole] in the end: a single guess
  provides you with information that you then need to use to narrow down the list of subsequent guesses. this sentence seems incomplete. adding 'story' after
  the token could resolve this and 'whole' would be correct. {life,live} in 2014 they moved to mauriceville tx. where they built a beautiful home and [life]
  together. w

### id: W4-C03#aae1068976

- **cid:** W4-C03
- **claim:** Testing every token with unrestricted masked-LM fill-in would itself introduce new errors, which motivates restricting candidates to confusion
  sets.
- **quote:** Also, even if we are ready to invest the compute, blindly following this approach could introduce new errors.
- **judges_said:** Quote says only that blindly following 'this approach' could introduce new errors; 'every token', 'masked-LM fill-in' and the motivation for
  confusion sets are absent.
- **window:** st-hoc and common schemes do not distinguish between non-word and real-word spelling errors (bryant et al., 2017). so our approach combines ideas
  from earlier 3https://github.com/zesch/ rwse-experiments 4some approaches allow the empty word in confusion sets to cover also insertions or deletions, but
  most papers (and we in our study) limit confusion sets to replacements. work: (i) we rely on confusion sets, but without the supervised classifiers, making
  the sets dynamically configurable); we find rwses with the help of language models, but using masked language models and limiting the candidate space through
  confusion sets. confusion sets have also been used in unsuper- vised gec approaches to generate candidate sentences that are then scored by a
  transformer-based model (bryant and briscoe, 2018; alikaniotis and raheja, 2019). our approach can be seen as a special case, where we only use rwse confusion
  sets. technically, finding rwses in such a way is similar to lexical substitution (zhou et al., 2019), with the crucial difference that an rwse is an
  implausible word that is substituted with a more plausible one, while in lexical substitutions both words need to be plausible in the given context. 3 method
  our implementation is based on the fill-mask task5 of the transformer library. given a sentence like people with lots of honey usually live in big houses. a
  word is replaced with a mask token and the library returns the most likely fillers and their probabilities. so for the resulting masked sentence people with
  lots of [mask] usually live in big houses. we get the following results: money: 0.522 wealth: 0.053 children: 0.022 income: 0.016 family: 0.014 the original
  token honey is not even in the top-5 and money is one order of magnitude more likely than the next candidate. however, as we do not know where to look for
  errors (remember that rwses are in-vocabulary and thus hard to detect), we would have to test every token in a sentence which would be quite costly. also,
  even if we are ready to invest the compute, blindly following this approach could introduce new errors. for example, people with lots of money usually live in
  big [mask]. 5https://huggingface.co/tasks/ fill-mask <!-- page 3 -- returns cities with a probability of 0.74 and would thus result in a false alarm. we thus
  combine this approach with confusion sets. in our example, we would only test for {money, honey} and get the following result: money: 0.52241 honey: 0.00004
  note that our example is for illustrative purposes, but that in a real setting with pedagogically relevant confusions {money, honey} would probably not be a
  target confusion set. threshold factor while in the {money, honey} example above, the correct choice was several or- ders of magnitude more likely than the
  mistake, this might not always be the case. especially words with a high prior probability might lead to false alarms. we thus introduce the magnitude
  parameter μ indicating how many times more likely a candidate needs to be in order to be considered as a replacement. we initially set μ = 10 so that a rwse
  candidate needs to be an order of magnitude more likely, but will later more formally analyze the impact of this parameter, similar to the analysis in carlson
  et al. (2001). 4 experimental setup there are currently more than 14,000 models on hugging face that are compatible with the fill-mask task. as we are mainly
  conducting experiments with english text and are interested in production-grade performance, we stick with the basic google/bert-base-cased transformer
  model.6 4.1 confusion sets we compiled a list of pedagogically relevant confusion sets by scanning prior work (golding and schabes, 1996; carlson et al.,
  2001), but also con- sulting with domain experts. as a limitation of the fill-mask task is that it cannot directly return probabilities for words that are not
  in the model vocabulary, we discard confusion sets where at least one element of the set is out-of-vocabulary. another limitation of the fill-mask task is
  that it only works with single tokens. so we also discard the few cases

### id: W4-C07#8f9cc7aca8

- **cid:** W4-C07
- **claim:** On a strong Conformer-Transducer evaluated on Switchboard, LLM rescoring of 16-best hypotheses achieved an absolute WER reduction of 0.3 on SWB.
- **quote:** Firstly, we note that LLM rescoring with 16-best hypotheses achieves absolute WER reduction of 0*.*3 for SWB
- **judges_said:** The 'strong Conformer-Transducer' setting is not stated in the quote.
- **window:** and tempo perturbation [26]. the conformer-t model uses an encoder network of 10 conformer blocks (512-dimensional feed forward module, 31-kernel
  convolution block, and 8 64-dimensional attention heads) [21]. the encoder output is projected from a 512-dimensional acoustic embedding to 256 dimensions. a
  prediction network uses a single unidirectional lstm layer with 1024 cells followed by a projection from a 1024-dimensional linguistic embedding to 256
  dimensions. a joint network uses multiplicative integra- tion and hyperbolic tangent, followed by a projection and soft- max layer to represent 42 characters
  and an extra blank symbol. we used an efficient beam search algorithm, alignment-length synchronous decoding [32] for letter-based decoding, and used word
  error rate (wer) as the evaluation metric. based on this conformer-t model, we obtain the 100-best hypotheses searched with a beam size of 100 and a more re-
  alistic 16-best hypotheses searched with beam size 16. we report our baseline and llm rescored results on the hub5 2000 switchboard (swb) and callhome (ch)
  evaluation test sets. 4. results we show the llm rescoring results with 16-best hypotheses in table 1 and 100-best hypotheses in table 2. results for the
  gpt-2 models are omitted since they did not improve wer (0.1 or more) with any value of λ or model configurations. table 1: results of llm rescoring (16-best
  hypotheses). model best λ swb ch baseline (conformer-t)-5.3 8.9 bert-base (uncased) 0.05 5.3 8.8 +scratch 0.15 5.2 8.7 +finetune 0.15 5.0 8.5 +context 0.10
  5.2 8.6 +finetune +context 0.20 5.0 8.5 roberta-base 0.10 5.2 8.7 +scratch 0.15 5.3 8.6 +finetune 0.20 5.1 8.6 +context 0.15 5.2 8.6 +finetune +context 0.20
  5.1 8.5 bert-large (uncased) 0.05 5.2 8.8 +scratch 0.15 5.2 8.7 +finetune 0.25 5.1 8.5 +context 0.10 5.2 8.6 +finetune +context 0.15 5.1 8.4 roberta-large
  0.10 5.1 8.6 +scratch 0.10 5.2 8.6 +finetune 0.25 5.2 8.5 +context 0.10 5.1 8.5 +finetune +context 0.15 5.0 8.5 oracle (16-best)-2.6 4.5 firstly, we note that
  llm rescoring with 16-best hypotheses achieves absolute wer reduction of 0.3 for swb and 0.5 <!-- page 3 -- table 2: results of llm rescoring (100-best
  hypotheses). table 3: context augmentation results with different context sizes (base-size models only, rescored with 100-best hypotheses). model best λ swb
  ch baseline (conformer-t)-5.3 8.9 context size bert-base (uncased) 0.05 5.3 8.8 model swb ch left right +scratch 0.10 5.2 8.7 40 20 4.9 8.4 +finetune 0.15 5.0
  8.5 +context 0.10 5.2 8.5 bert-base 40 0 5.0 8.5 (uncased) 0 20 5.0 8.5 +finetune +context 0.15 4.9 8.4 +finetune 20 10 5.0 8.4 roberta-base 0.10 5.2 8.6 80
  40 4.9 8.3 +scratch 0.15 5.3 8.6 40 20 5.0 8.4 +finetune 0.15 5.0 8.5 40 0 5.1 8.4 +context 0.15 5.2 8.5 roberta-base 0 20 5.0 8.5 +finetune +context 0.15 5.0
  8.4 +finetune 20 10 5.0 8.4 bert-large (uncased) 0.10 5.2 8.7 80 40 5.0 8.4 +scratch 0.15 5.2 8.7 +finetune 0.20 5.1 8.4 +context 0.10 5.1 8.6 +finetune
  +context 0.15 5.1 8.3 roberta-large 0.10 5.1 8.6 +scratch 0.10 5.2 8.6 +finetune 0.15 5.0 8.5 +context 0.15 5.1 8.4 +finetune +context 0.15 5.0 8.4 oracle
  (100-best)-1.7 2.8 for ch in the best case. with a larger budget of 100-best hypotheses, additional wer reduction of 0.1 is achieved for both swb and ch. this
  is a promising result for llm-based rescoring with a very competitive asr baseline. we can also verify that rescoring with bidirectional llms work
  out-of-the-box using the pretrained parameters. while models trained from scratch are also generally effective (+scratch), we observed consistent improvement
  when the models are rather finetuned from the pretrained parameters (+finetune). therefore, both general-domain pretraining and in-domain finetuning can be
  essential for llm rescoring. when context augmentation is conducted (+context), we observed consistent improvement in both pretrained and finetuned llms; in
  fact, the latter achieves the best performance in all cases (+finetune +context). this result indicates that context augmentation has a complementary benefit
  with both pretraining and in-domain finetuning. to furthe

### id: W4-C08#3d580d23af

- **cid:** W4-C08
- **claim:** On the competitive Conformer-Transducer baseline, GPT-2 rescoring did not improve WER by 0.1 or more for any interpolation weight or model
  configuration.
- **quote:** Results for the GPT-2 models are omitted since they did not improve WER (0*.*1 or more) with any value of *λ* or model configurations.
- **judges_said:** The 'competitive Conformer-Transducer baseline' scope is not in the quote.
- **window:** e of llm rescoring, we trained a strong baseline neural transducer model. we used the widely used 1975 hours of english conversational telephone
  speech consisting of switchboard, fisher, and callhome as training data [25]. we created 9875 hours of augmented training data by applying speed and tempo
  perturbation (90% and 110% for both perturbation) to the original 1975 hours [26]. for acoustic features, we used 240-dimensional features consisting of
  40-dimensional log-mel filterbank energies, their delta, and double-delta coefficients with frame stacking and a skipping rate of 2 [27]. training of the
  baseline model followed a recipe [28] that leverages various regularization techniques such as specaugment [29], sequence noise injection [30], dropconnect
  [31], and speed and tempo perturbation [26]. the conformer-t model uses an encoder network of 10 conformer blocks (512-dimensional feed forward module,
  31-kernel convolution block, and 8 64-dimensional attention heads) [21]. the encoder output is projected from a 512-dimensional acoustic embedding to 256
  dimensions. a prediction network uses a single unidirectional lstm layer with 1024 cells followed by a projection from a 1024-dimensional linguistic embedding
  to 256 dimensions. a joint network uses multiplicative integra- tion and hyperbolic tangent, followed by a projection and soft- max layer to represent 42
  characters and an extra blank symbol. we used an efficient beam search algorithm, alignment-length synchronous decoding [32] for letter-based decoding, and
  used word error rate (wer) as the evaluation metric. based on this conformer-t model, we obtain the 100-best hypotheses searched with a beam size of 100 and a
  more re- alistic 16-best hypotheses searched with beam size 16. we report our baseline and llm rescored results on the hub5 2000 switchboard (swb) and
  callhome (ch) evaluation test sets. 4. results we show the llm rescoring results with 16-best hypotheses in table 1 and 100-best hypotheses in table 2.
  results for the gpt-2 models are omitted since they did not improve wer (0.1 or more) with any value of λ or model configurations. table 1: results of llm
  rescoring (16-best hypotheses). model best λ swb ch baseline (conformer-t)-5.3 8.9 bert-base (uncased) 0.05 5.3 8.8 +scratch 0.15 5.2 8.7 +finetune 0.15 5.0
  8.5 +context 0.10 5.2 8.6 +finetune +context 0.20 5.0 8.5 roberta-base 0.10 5.2 8.7 +scratch 0.15 5.3 8.6 +finetune 0.20 5.1 8.6 +context 0.15 5.2 8.6
  +finetune +context 0.20 5.1 8.5 bert-large (uncased) 0.05 5.2 8.8 +scratch 0.15 5.2 8.7 +finetune 0.25 5.1 8.5 +context 0.10 5.2 8.6 +finetune +context 0.15
  5.1 8.4 roberta-large 0.10 5.1 8.6 +scratch 0.10 5.2 8.6 +finetune 0.25 5.2 8.5 +context 0.10 5.1 8.5 +finetune +context 0.15 5.0 8.5 oracle (16-best)-2.6 4.5
  firstly, we note that llm rescoring with 16-best hypotheses achieves absolute wer reduction of 0.3 for swb and 0.5 <!-- page 3 -- table 2: results of llm
  rescoring (100-best hypotheses). table 3: context augmentation results with different context sizes (base-size models only, rescored with 100-best
  hypotheses). model best λ swb ch baseline (conformer-t)-5.3 8.9 context size bert-base (uncased) 0.05 5.3 8.8 model swb ch left right +scratch 0.10 5.2 8.7 40
  20 4.9 8.4 +finetune 0.15 5.0 8.5 +context 0.10 5.2 8.5 bert-base 40 0 5.0 8.5 (uncased) 0 20 5.0 8.5 +finetune +context 0.15 4.9 8.4 +finetune 20 10 5.0 8.4
  roberta-base 0.10 5.2 8.6 80 40 4.9 8.3 +scratch 0.15 5.3 8.6 40 20 5.0 8.4 +finetune 0.15 5.0 8.5 40 0 5.1 8.4 +context 0.15 5.2 8.5 roberta-base 0 20 5.0
  8.5 +finetune +context 0.15 5.0 8.4 +finetune 20 10 5.0 8.4 bert-large (uncased) 0.10 5.2 8.7 80 40 5.0 8.4 +scratch 0.15 5.2 8.7 +finetune 0.20 5.1 8.4
  +context 0.10 5.1 8.6 +finetune +context 0.15 5.1 8.3 roberta-large 0.10 5.1 8.6 +scratch 0.10 5.2 8.6 +finetune 0.15 5.0 8.5 +context 0.15 5.1 8.4 +finetune
  +context 0.15 5.0 8.4 oracle (100-best)-1.7 2.8 for ch in the best case. with a larger budget of 100-best hypotheses, additional wer reduction of 0.1 is
  achieved for both swb and ch. this is a promising result for llm-based rescoring with a very competitive asr base

