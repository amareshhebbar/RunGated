---
description: Eight Rungated models are on the way. Bring your own ONNX model today.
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
| `rungated-guard-mini` | classifier | DeBERTa v3 xsmall | 70M | English | Free | not out yet |
| `rungated-guard-small` | classifier | mDeBERTa v3 base | 280M | multilingual | Free | not out yet |
| `rungated-guard-large` | classifier | ModernBERT large | 396M | English | Free | not out yet |
| `rungated-embed-mini` | embedder | MiniLM L6 v2 | 22M | English | Free | not out yet |
| `rungated-embed-multi` | embedder | Multilingual E5 small | 118M | multilingual | Free | not out yet |
| `rungated-pii-small` | personal data | DeBERTa v3 small | 141M | English | Enterprise | not out yet |
| `rungated-pii-multi` | personal data | mDeBERTa v3 base | 280M | en, fr, de, nl, es, it | Enterprise | not out yet |
| `rungated-judge` | judge | Qwen2.5 1.5B Instruct | 1.5B | English | Enterprise | not out yet |

None is published yet. `rungated models list` always shows what can be downloaded today. The mini guard may ship on a different small base if that one scores better.

## Which one to use

| You have | Use |
| --- | --- |
| English text and a normal CPU | `guard-mini` and `embed-mini` |
| Text in other languages | `guard-small` and `embed-multi` |
| A strong CPU and time for each check | `guard-large` |
| Personal data that must not leave | `pii-small` or `pii-multi` |
| Too many held actions to read | `judge` |

## How they are trained

The guards learn to find an instruction hidden in a document. One small model is trained with seven methods on the same data: a linear probe, IA3, LoRA, rsLoRA, LoRA with a PiSSA start, DoRA and full fine tuning. The judge is trained with LoRA, DoRA and QLoRA. The full comparison goes on the [results page](../results.md), with the methods that lost.

A guard is published only if it clearly beats the rules on InjecAgent attacks it never saw, and flags at most 1% of clean documents.

## Two ways to run them

<div class="grid cards" markdown>

*   :material-laptop:{ .lg } **On your machine**

    Free models, downloaded once, nothing leaves your network. Available when the first model is published.

    [:material-arrow-right: Open](local.md)

*   :material-package-variant-closed:{ .lg } **Your own**

    Any ONNX classifier, NER or embedder you trained.

    [:material-arrow-right: Open](your_own.md)

</div>

## Licence

Rungated models will be free to run, including commercially. They may not be fine tuned, redistributed or offered as a hosted service. See the [Rungated Model License](https://github.com/amareshhebbar/rungated/blob/main/MODEL_LICENSE.md). Each base model keeps its own Apache 2.0 or MIT licence.
