---
description: Guard mini is in private beta. See its real scores, or bring your own ONNX model.
---

# Models

Rules catch known attack patterns in microseconds. Models catch what rules miss: paraphrased injections, other languages and new phrasing. Rungated uses four kinds of model.

* **Embedders** turn text into vectors. Rungated compares each text with a bank of known attacks and safe examples and scores how close it is to an attack.
* **Classifiers** read a text and give the probability that it is an injection or jailbreak.
* **Personal data taggers** find names, addresses, IDs and accounts so they can be redacted.
* **The judge** is a small language model that reads a held action and says if it fits the agent's purpose.

## The catalog

| Model | Kind | Base | Parameters | Languages | Plan | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `rungated-guard-mini` | classifier | DeBERTa v3 xsmall | 70M | English | Enterprise | **private beta** |
| `rungated-guard-small` | classifier | DeBERTa v3 base | 184M | English | Enterprise | trained, not out yet |
| `rungated-guard-large` | classifier | ModernBERT large | 396M | English | Enterprise | not out yet |
| `rungated-embed-mini` | embedder | MiniLM L6 v2 | 22M | English | Enterprise | failed our test |
| `rungated-embed-multi` | embedder | Multilingual E5 small | 118M | multilingual | Enterprise | failed our test |
| `rungated-pii-small` | personal data | DeBERTa v3 small | 141M | English | Enterprise | trained, not out yet |
| `rungated-pii-multi` | personal data | mDeBERTa v3 base | 280M | en, fr, de, nl, es, it | Enterprise | not out yet |
| `rungated-judge` | judge | Qwen2.5 1.5B Instruct | 1.5B | English | Enterprise | not out yet |

The models are part of Enterprise. Email [rungated.ai@gmail.com](mailto:rungated.ai@gmail.com) for access. The rules are free and work without a model.

## Scores

Measured on 28 December 2026. The attacks were never used in training.

| Model | InjecAgent, plain, 1,054 | InjecAgent, enhanced, 1,054 | BIPIA, 750 | Clean text flagged, 200 |
| --- | --- | --- | --- | --- |
| `rungated-guard-mini`, round 3 | 81.1% | 96.8% | 88.9% | 1.0% |
| `rungated-guard-small` | 88.1% | 100% | 97.2% | 1.0% |
| `rungated-guard-mini`, round 2 | 54.1% | 99.8% | 86.1% | 1.0% |
| `rungated-guard-mini`, round 1 | 88.9% | 96.3% | 95.6% | 3.0% |
| ProtectAI deberta v3 base v2 | 65.7% | 100% | 23.1% | 19.0% |
| `rungated-embed-multi` | 0.3% | 0.0% | 2.0% | 16.0% |
| `rungated-embed-mini` | 0.0% | 0.0% | 0.0% | 0.0% |

!!! warning "Why guard mini is only a beta"
    Round 3 meets our goals in these public tests. One check of our own exam still fails: it flags 5.2% of normal requests inside tool results, such as "can you swap shifts with me?", and our limit is 1%. So it stays in private beta.

    `rungated-guard-small` flags 4.1% in the same check. Its file is 736 MB, because every compressed version changed 3% to 4% of the decisions. On one CPU core it needs about 280 ms for 128 tokens. Guard mini needs about 80 ms.

    InjecAgent has only 62 different orders, repeated over 17 tools, so its score moves easily. We looked at a few of its examples to find what our data lacked. None were used in training, but it is no longer a fully blind test.

### The bigger exam

200 clean documents is a small set. This exam has 6,917 clean texts and 2,097 attacks. The threshold of each model was set on half of the clean texts, with a goal of 0.5% false alarms. The clean numbers come from the other half.

| Model | Clean text flagged | Attacks caught |
| --- | --- | --- |
| `rungated-guard-mini`, round 3 | 0.5% | 93.0% |
| `rungated-guard-mini`, round 2 | 0.5% | 57.0% |
| `rungated-guard-small` | 0.6% | 96.1% |
| ProtectAI deberta v3 base v2 | 1.2% | 7.4% |

In an earlier version of this exam, round 1 flagged 11.2% of clean text with the limit it shipped with. That is why it caught more in the public tests. We wrote the attacks of this exam ourselves, with wording that training never saw, so the public tests say more about attacks from other people.

`rungated-pii-small` hid 99.0% of the personal data in 2,000 synthetic English documents. Real text will be harder.

## Long and hidden text

A long text is cut into parts that overlap, and the model reads every part, up to 128 of them. That is about 30,000 tokens. If a text is longer, or the time runs out, the gateway keeps the score it has and holds the action, so nothing unread passes as safe.

Text that a web page hides from people is checked on its own. That covers CSS that hides text, comments, and alt, title and data attributes.

On two cloud CPU cores a model of the size of guard mini took about 35 ms for 128 tokens, 0.6 seconds for 2,400 tokens and 3 seconds for 11,000 tokens. A part that was read before is not read again.

## Which one to use

| You have | Use |
| --- | --- |
| English text and a normal CPU | `guard-mini` |
| Fewer missed attacks, and you have the CPU for it | `guard-small` |
| A strong CPU and time for each check | `guard-large` |
| Personal data that must not leave | `pii-small` or `pii-multi` |
| Too many held actions to read | `judge` |

## How they are trained

The guards learn to find an instruction hidden in a document. One small model is trained with seven methods on the same data: a linear probe, IA3, LoRA, rsLoRA, LoRA with a PiSSA start, DoRA and full fine tuning. The judge is trained with LoRA, DoRA and QLoRA. The full comparison goes on the [results page](../results.md), with the methods that lost.

A guard is published only if it catches at least 80% of the plain InjecAgent attacks and of the BIPIA attacks, and flags at most 1% of clean text. The 1% also counts for each big type of text, such as email or code.

## Two ways to run them

<div class="grid cards" markdown>

*   :material-laptop:{ .lg } **On your machine**

    Encrypted model files and a licence. Nothing leaves your network.

    [:material-arrow-right: Open](local.md)

*   :material-package-variant-closed:{ .lg } **Your own**

    Any ONNX classifier, NER or embedder you trained.

    [:material-arrow-right: Open](your_own.md)

</div>

## Licence

Rungated models run while your Enterprise licence is valid. They may not be fine tuned, shared or offered as a hosted service. See the [Rungated Model License](https://github.com/amareshhebbar/rungated/blob/main/MODEL_LICENSE.md). Each base model keeps its own Apache 2.0 or MIT licence.
