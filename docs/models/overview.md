---
description: Bring your own ONNX model today. Free Rungated models are in training.
---

# Models

Rules catch known attack patterns in microseconds. Models catch what rules miss: paraphrased injections, other languages and new phrasing. Rungated uses three kinds of model.

* **Embedders** turn text into vectors. Rungated compares each text with a bank of known attacks and safe examples and scores how close it is to an attack.
* **Classifiers** read a text and give the probability that it is an injection or jailbreak.
* **Span NER** finds names, addresses, IDs and other personal data so they can be redacted.

## The catalog

| Model | Kind | Status |
| --- | --- | --- |
| `rungated-guard-mini` | injection classifier | in training, will be free to download |
| `rungated-embed-mini` | embedder | in training, will be free to download |

Neither is published yet. `rungated models list` always shows what can be downloaded today. The other models it lists are planned and cannot be used yet.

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
