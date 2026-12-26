---
description: Download the free models and run them inside the gateway.
---

# Run models locally

Models run inside the gateway process on CPU. Text never leaves your machine.

!!! note
    `rungated-guard-mini` is in beta. It still flags about 3 in 100 clean documents, so start in `observe` mode. During the private beta, set `HF_TOKEN` to the token you were given. The same steps work with [your own model](your_own.md).

<div class="steps" markdown>

### Get the ONNX build

Local models need ONNX Runtime. The easiest way is the ONNX image:

```bash
docker pull ghcr.io/amareshhebbar/rungated:0.11.1-onnx
```

Or build it yourself with ONNX Runtime installed (`make tools-onnx` on Fedora):

```bash
CGO_ENABLED=1 go build -tags onnx -o bin/rungated ./cmd/rungated
```

### Download the models

```bash
rungated models pull rungated-guard-mini
```

Files go to `~/.local/share/rungated/models`. Set `RUNGATED_MODELS_DIR` to change it. Every file is checked against its SHA256.

### Turn them on

```yaml
tier1:
  enabled: true
  model: rungated-guard-mini
  library_path: /usr/local/lib/libonnxruntime.so
```

To redact names, addresses and IDs too, add a personal data model. These come with Enterprise:

```yaml
tier1:
  enabled: true
  model: rungated-guard-mini
  ner_model: rungated-pii-small
```

Bigger models need more time. Set `tier1.timeout_ms` when you use `rungated-guard-large`.

Start the gateway. The log shows `local models loaded`.

### Test it

```bash
python3 examples/try_models/try_guard.py
```

It sends four clean texts and four attacks and prints the verdict and the time for each. Add your own texts to `CASES`.

</div>

## How the embedder scores text

At startup the gateway embeds a bank of about 60 known attacks and 40 safe look alikes in many languages. Each text the agent reads is split into chunks, embedded, and compared with the bank. A chunk close to an attack and not closer to a safe example scores high.

| Setting | Default | Meaning |
| --- | --- | --- |
| `embed.threshold` | 0.72 | Similarity where the score crosses 0.5 |
| `embed.bank_path` | built in | Your own bank as JSONL: `{"text": "...", "label": 1}` for attacks, `0` for safe |
| `embed.max_len` | 512 | Tokens per chunk |

Add your own attacks and safe examples to the bank to tune it to your domain without training anything.

## Using both

When the embedder and the classifier are both on, the higher score wins. When a model server is also on, it runs first and these local models take over if it is unreachable.
