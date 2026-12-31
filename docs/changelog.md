# Changelog

## Next

A new check looks at where a receiver came from. If an agent sends money, a message or a link to somebody that only a tool result named, the call is marked. The default is a warning, so nothing new is stopped until you choose `hold`. See [Origin check](concepts.md#origin-check).

`POST /v1/sessions/request` and `user_request` in the SDKs tell the gateway what the user asked for. The LLM judge gets it too.

`risk.guardAlone: notice` keeps a guard model from removing text on its own.

The results page now shows what each part does alone. The 0.4% on AgentDojo comes from the text rules, not from the rulebook.

## 0.12.3

A privacy fix for the LLM proxy. Update if you use it with `privacy.redactBeforeModel`. When an agent calls a tool, the gateway puts the real values back for the tool. On the next turn, the chat history sent those values to the model again, for example the address in a `send_email` call. The arguments of earlier tool calls are now scanned too, for OpenAI chat, OpenAI responses and Anthropic messages. Personal data models now also read earlier answers of the assistant.

## 0.12.2

A guard model no longer blocks a normal request from a user. A guard looks for orders inside data, such as an email or a web page, but a user is allowed to give orders. "Add this address to the mailing list" was blocked in our own test. A hit on the text of a user is now a warning. Text from tools, files and the web is treated as before, and so are the jailbreak rules. Set `tier1.user_weight` to change it.

A birth date is hidden as a whole. Before, the month could stay visible.

`try_pii.py` now says when a request was blocked, and checks each part of a date.

## 0.12.1

`rungated-pii-small` is in private beta. It finds personal data, so the gateway can hide it before a model sees it. `examples/try_models/try_pii.py` shows what gets hidden.

Three fixes for personal data models. A password that a model finds now counts as a secret, and a medical record number as health data. Before, both were ordinary personal data, so a rule for `secret.*` or `phi.*` missed them. Long texts get more time. If a text is too long to read in full, the action is marked as not fully checked, and what was found is kept.

The model list is shorter. `rungated-embed-mini` and `rungated-embed-multi` failed our test. `rungated-guard-large` and `rungated-pii-multi` were never trained. All four were never released. You can still load your own embedder.

## 0.12.0

Local models now read the whole text. Before, a text longer than about 2,400 tokens was read at the start and the end only. Text that a web page hides is checked on its own. A text that is too long to read in time is held, and the score so far is kept.

Rungated models are part of Enterprise from now on and are in private beta. `rungated-guard-mini` has real scores in the docs and on the website. Round 3 of 28 December 2026 catches 81.1% of the plain InjecAgent attacks. Older rounds are shown too. Each trained model on the website has a benchmark window with its scores and its training curve. `rungated-guard-small` is now a 184M English model. The rules, the rulebooks and your own models stay free. The contact address is now rungated.ai@gmail.com.

`rungated models list` shows beta models. `examples/try_models` checks a running gateway with four clean texts and four attacks.

## 0.11.1

`tier1.ner_model` loads a personal data model by name, and `RUNGATED_TIER1_MODEL` and `RUNGATED_TIER1_NER_MODEL` do the same from the environment. The model list has eight planned models, five free and three for Enterprise. Package pages link to the real website and docs.

New guide for desktop MCP apps. The MCP page now says that a stdio server must be declared in the manifest. New look for the docs and the website.

## 0.11.0

Fewer false alarms. Reading a list of records no longer holds an agent, several items of the same kind of personal data no longer add up to a block, and harmless phrases such as "ignore the previous message" no longer count as an attack. In a replay of 2,756 clean AgentDojo runs, none is interrupted. Before, one in four was.

New rules for injected tasks, messages addressed to the model, fake system tags and misspelled overrides. Learned rulebooks accept more normal variation. When an argument is refused, the reason says which rule failed. A null value for an optional argument counts as not given. Local models get 500 ms per action, up from 40, so long texts are no longer held for being slow.

`rungated bench agentdojo` replays recorded benchmark runs, and the docs have a results page with commands to repeat every number. The model list shows which models are published. There is no hosted API yet, so `cloud.url` has no default. Optional anonymous usage count, off by default.

Rungated is now open source under Apache 2.0, with an Enterprise edition built from the same code. Local embedders score text by similarity to a bank of known attacks. `rungated models list`, `pull`, `path` and `status`. `rungated edition` and `/v1/version` show the edition.

Feedback buttons in the Console and a feedback API, so teams can mark decisions right or wrong. Text split across message parts is checked as a whole. Sensitive data types an agent's rulebook does not allow are held when they leave, even to allowed hosts. Requests typed by a user that ask to move data, read credentials or run code are no longer softened. Bounded memory: events kept in memory are capped (`store.memory_events`, default 20,000), older audit records are read from disk, incidents and finished approvals are pruned, and the event log rotates at 256 MB. Ten minute guides for LangGraph, the OpenAI Agents SDK and the Vercel AI SDK with runnable examples. `rungated init` writes a starter rulebook, or learns one from an agent's recorded traffic with `--from-gateway` or `--from-events`. Release builds for macOS and Windows, and a one line installer with checksum verification.

## 0.10.0

Slack approvals can be limited to named users. The image creates and owns its data volume, so a fresh named volume starts as a non root user. The Helm ServiceMonitor sends the bearer key that the metrics endpoint requires. Added image, kind cluster and load smoke checks, a Tier 1 training script and a landing page.

## 0.9.0

First public layout of the docs. Gateway with LLM proxy, MCP proxy, egress proxy and decision API. Cedar policy, tiered detectors, risk fusion, six verdicts. Console, Python and TypeScript SDKs.
