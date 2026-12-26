# Try a model

Checks a running gateway with four clean texts and four attacks. Run the commands from the RunGated folder, so `--dev` finds the example agents.

```bash
rungated models pull rungated-guard-mini
rungated serve --dev --config examples/try_models/rungated.yaml
python3 examples/try_models/try_guard.py
```

Use the ONNX build of the gateway and set `ORT_LIB` to your ONNX Runtime library. During the private beta, set `HF_TOKEN` before the pull. Set `RUNGATED_URL` if the gateway runs somewhere else.

`MISS` means the gateway decided differently from what we expected. These eight texts only show that the model is connected. They are not a benchmark.
