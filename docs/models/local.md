---
description: Start the locked Rungated models from the customer pack, test them, and renew or go back to an older version.
---

# Run models locally

The models run inside the gateway, on a normal CPU. Your text never leaves your machine, and the machine needs no internet.

!!! note "What you need"
    Linux on a 64 bit Intel or AMD machine, with glibc 2.34 or newer. That is Ubuntu 22.04, Debian 12, Fedora 35, or later. The model pack does not run on macOS or Windows yet. The free gateway does.

## With a customer pack

Ask for access at [rungated.ai@gmail.com](mailto:rungated.ai@gmail.com). You get one file with the Enterprise gateway, the encrypted models, a licence for 30 days and two test scripts.

```bash
tar xzf rungated_your_company.tar.gz
cd your_company
./start.sh
```

The log shows `local models loaded`. Then open a second terminal in the same folder:

```bash
python3 try_guard.py
python3 try_pii.py
```

`try_guard.py` sends four clean texts and four attacks. `try_pii.py` sends made up personal data and prints what the model would see. Add your own texts to `CASES` in each file. That tells you more than our numbers.

The pack is for tests on one machine. It listens only on that machine and has no login. Ask us before you use it in production.

## With your own config

```bash
export RUNGATED_MODELS_DIR=/srv/models
export RUNGATED_LICENSE_FILE=/srv/licence.txt
rungated serve --config rungated.yaml
```

```yaml
tier1:
  enabled: true
  model: rungated-guard-mini
  ner_model: rungated-pii-small
  library_path: /usr/local/lib/libonnxruntime.so
```

You can turn on only one of the two. A [model of your own](your_own.md) needs no licence.

## The licence

* The model files are encrypted. They open only in memory, inside the Enterprise gateway, with a valid licence.
* The licence works without internet.
* When it ends, the models switch off. The gateway keeps running with its rules and the rulebook.
* To renew, replace `licence.txt` and start the gateway again.

If a model does not open, the log says why, and the gateway starts with the rules only.

## Go back to an older version

Each model version has its own folder in `models`. One licence opens every version of the same model.

```bash
MODEL_VERSION=v2 ./start.sh
```

## Speed

In our tests on a laptop, one check of a short text took 15 to 45 ms with both models on. Long texts take longer, see [Long and hidden text](overview.md#long-and-hidden-text).
