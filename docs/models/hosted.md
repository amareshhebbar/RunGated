---
description: Score text with a model server you run yourself.
---

# Model server

There is no public hosted Rungated API today. The gateway can already talk to one, so if you run a server that speaks the same protocol you can point the gateway at it.

## Turn it on

```bash
export RUNGATED_CLOUD_API_KEY=your_key
export RUNGATED_CLOUD_URL=https://models.example.com
export RUNGATED_CLOUD_CLASSIFIER=rungated-guard-small
```

Restart the gateway. The log shows `hosted models enabled`. If a call is slower than `cloud.timeout_ms`, the gateway uses your local models for that action instead. If you have none, the rules keep working.

## Settings

| Setting | Environment | Default |
| --- | --- | --- |
| `cloud.api_key` | `RUNGATED_CLOUD_API_KEY` | none, which keeps this feature off |
| `cloud.url` | `RUNGATED_CLOUD_URL` | none |
| `cloud.classifier` | `RUNGATED_CLOUD_CLASSIFIER` | none |
| `cloud.ner` | `RUNGATED_CLOUD_NER` | none |
| `cloud.embedder` | `RUNGATED_CLOUD_EMBEDDER` | none |
| `cloud.timeout_ms` | | 400 |

The text being scored is sent to the server you set. Leave this off where text must not leave your network.
