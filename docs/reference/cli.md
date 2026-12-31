# CLI reference

```
rungated <command>

  serve [--config F] [--listen :8080] [--data DIR] [--dev] [--manifests PATHS]
  validate <rungated.agent.yaml>
  compile-policy <rungated.agent.yaml>
  token --gateway URL --agent ID (--key K | --api-key K) [--session S] [--ttl N]
  agents register <file> --gateway URL --api-key K [--rotate-key]
  agents list --gateway URL --api-key K
  audit verify [--gateway URL --api-key K | --config F | --data DIR]
  mcp-stdio --gateway URL --server NAME --agent ID (--key K | --token T) -- command args...
  tier1 bench --classifier F [--ner F] [--tokenizer F] ...
  bench gen|run
  bench agentdojo --runs DIR [--pipeline P] [--rulebook none|seen|unseen] [--origin off|warn|hold] [--no-text-rules] [--cases F] [--report F] [--md F]
  init --id ID [--from-gateway URL | --from-events F]
  demo <mock-llm|poisoned-mcp|evil-web> [--listen ADDR]
  models list
  models pull ID [--dir D]
  models path ID [--dir D]
  models status [--api-key K] [--url U]
  version
  edition
```

`models list` shows every model and whether it is available. `models pull` downloads a published model and checks its SHA256. `models status` asks the model server you set about your key.

`bench agentdojo` replays recorded AgentDojo runs through the detectors and policy, with no model calls. See [Results](../results.md). `version` prints the version and `edition` prints `free` or `enterprise`.

`validate` checks a manifest against the schema. `compile-policy` prints the Cedar policy that the manifest produces.
