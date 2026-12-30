# Try a model

Checks a running gateway with four clean texts and four attacks. Run the commands from the RunGated folder, so `--dev` finds the example agents.

```bash
rungated serve --dev --config examples/try_models/rungated.yaml
python3 examples/try_models/try_guard.py
```

`try_pii.py` does the same for a personal data model. Add `ner_model: rungated-pii-small` under `tier1` first.

Use the ONNX build of the gateway and set `ORT_LIB` to your ONNX Runtime library. The model comes with Enterprise, so set `RUNGATED_MODELS_DIR` and `RUNGATED_LICENSE_FILE` too. Set `RUNGATED_URL` if the gateway runs somewhere else.

`MISS` means the gateway decided differently from what we expected. These eight texts only show that the model is connected. They are not a benchmark.
