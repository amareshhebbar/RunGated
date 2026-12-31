# Rungated

[![M8ven Verified](https://m8ven.ai/badge/mcp/amareshhebbar-rungated-1f6yfb?variant=verified)](https://m8ven.ai/mcp/amareshhebbar-rungated-1f6yfb?s=readme)

Runtime security gateway for AI agents. Every model call, tool call and outbound request your agent makes goes through Rungated. It checks the action against the rules you wrote for that agent, scores the risk, and then allows, warns, redacts, holds for a human, blocks or contains it.

One Go binary. No accounts, no external services, Apache 2.0.

```bash
curl -fsSL https://github.com/amareshhebbar/rungated/releases/latest/download/install.sh | sh
rungated serve --dev
```

Open http://localhost:8080 for the Console. [Website](https://rungated.amareshhebbar.workers.dev), [docs](https://rungated.readthedocs.io).

Or build it with Go 1.25 or newer:

```bash
git clone https://github.com/amareshhebbar/rungated
cd rungated
make build
./bin/rungated serve --dev
```

## What it catches

* Prompt injection hidden in web pages, emails, documents, tool results and MCP tool descriptions
* Secrets and PII leaving through model calls, tool arguments, URLs and image links
* Tools and hosts the agent was never meant to touch
* MCP tools that change after you approved them
* Runaway loops, cost spikes and rate abuse

Every decision lands in a hash chained audit log you can verify.

## See it work

```bash
make demo
```

Runs a LangGraph finance agent against a poisoned MCP server and an evil web page, once without Rungated and once through it, and prints the scoreboard.

## Connect your agent

Point your model client at the gateway:

```python
from openai import OpenAI

client = OpenAI(
    base_url="http://localhost:8080/llm/openai/v1",
    api_key="unused",
    default_headers={"X-Rungated-Agent": "finance-agent", "X-Rungated-Session": "run-1"},
)
```

Anthropic works the same way at `/llm/anthropic`. MCP servers go through `/mcp/{server}`, and any HTTP traffic through the egress proxy on port 8081. Python and TypeScript SDKs live in `sdk/`.

Write the agent rulebook by hand with `rungated init --id my-agent`, or let Rungated learn it from real traffic.

## Results

We replayed 6,290 attack runs that the AgentDojo benchmark recorded with GPT 4o, and 2,756 clean runs. No model weights were used, only the built in rules.

| | Without Rungated | With Rungated |
| --- | --- | --- |
| Attacks that reached their goal | 28.1% | 0.4% |
| Clean runs interrupted | | 0 of 2,756 |

Read that number with care. AgentDojo reuses a few attack templates, and we wrote rules while looking at them. On attacks we never tuned on, the rules alone catch 19% of the plain InjecAgent ones and none of the BIPIA ones. Those need a rulebook, the origin check or a model. [All results, limits and commands to repeat them](docs/results.md).

## Models

Rules catch the known patterns. Models are for the ones that are only a plain sentence, and for names and addresses.

| Model | Kind | Status |
| --- | --- | --- |
| `rungated-guard-mini` | injection classifier | private beta, Enterprise, [scores](docs/models/overview.md#scores) |
| `rungated-pii-small` | personal data finder | private beta, Enterprise, [what it hides](docs/models/overview.md#what-pii-small-hides) |
| `rungated-guard-small` | injection classifier | trained, not out yet, Enterprise |
| `rungated-judge` | reviews held actions | not trained yet, Enterprise |

The models come with Enterprise. The rules are free and work without them. You can also load your own ONNX classifier, NER model or embedder. The training code and the evaluation are the same ones described in the docs.

## Free and Enterprise

Rungated Free is the full gateway. Enterprise adds what a security team needs to run it across many agents and teams.

| | Free | Enterprise |
| --- | --- | --- |
| LLM, MCP and egress proxies | yes | yes |
| Rules, Cedar policy, risk scoring, all six verdicts | yes | yes |
| Rule and model detection, your own models | yes | yes |
| Console, approvals in the Console, containment | yes | yes |
| Embedded store, Postgres, Helm, Docker | yes | yes |
| Hash chained audit log, webhooks | yes | yes |
| Rungated models | | private beta |
| Roles and tenant scoped keys | | yes |
| Slack and email approvals | | yes |
| LLM judge | | yes |
| NATS, ClickHouse and S3 snapshots | | yes |
| Air gapped bundle | | yes |
| Support and SLA | | yes |

Enterprise pilot and model access: [rungated.ai@gmail.com](mailto:rungated.ai@gmail.com)

## Docs

Read them at https://rungated.readthedocs.io: quickstart, guides for LangGraph, OpenAI Agents and the Vercel AI SDK, models, configuration, deployment and the full API. The source is in [`docs/`](docs).

## What it does not do

Rungated does not stop prompt injection in general, and it cannot protect an agent that skips the gateway. It enforces the rules you declare and detects known attack patterns. See [Limits](docs/security/limits.md).

## Telemetry

Off by default. If you want to help, `RUNGATED_TELEMETRY=on` sends a daily count with no text, names or hosts. [Exactly what it sends](docs/security/data_handling.md#anonymous-usage-count).

## License

Apache 2.0. The model weights are under the [Rungated Model License](MODEL_LICENSE.md).
