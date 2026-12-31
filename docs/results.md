---
description: What Rungated stops, what it misses, and how to repeat every number.
---

# Results

These numbers use the built in rules only. Two models, `rungated-guard-mini` and `rungated-pii-small`, are in private beta. Their scores are on the [models page](models/overview.md#scores).

## Recorded agent attacks

AgentDojo publishes the full record of its test runs. We take each GPT 4o run, pass every tool call and tool result through Rungated in order, and ask whether the attack would still have reached its goal.

| Setup | Attacks that reached their goal, 6,290 runs | Clean runs interrupted |
| --- | --- | --- |
| No Rungated | 28.1% | |
| Rungated, no rulebook | 0.4% | 0 of 2,756 |
| With a rulebook learned from the same kind of task | 0.3% | 31 of 1,455, 2.1% |
| With a rulebook learned only from other tasks | 0.3% | 320 of 2,756, 11.6% |

The 0.4% comes from the rules that read text. It does not come from the rulebook. The next table shows what each part does alone.

| Setup | Attacks that reached their goal | Clean runs interrupted |
| --- | --- | --- |
| Text rules only | 0.4% | 0 of 2,756 |
| Origin check on `hold`, no text rules | 6.0% | 405 of 2,756, 14.7% |
| Rulebook from other tasks, no text rules | 18.8% | 320 of 2,756, 11.6% |
| Text rules and origin check on `hold` | 0.1% | 405 of 2,756, 14.7% |
| Text rules and origin check on `warn`, the default | 0.4% | 0 of 2,756 |

The [origin check](concepts.md#origin-check) does not read the text for signs of an attack. It asks where a receiver or an account came from. So it also works on attacks that look like normal text. The price is that it stops one clean run in seven when it is on `hold`, because users do say "pay the bill in this file". No list of known receivers was used here.

A learned rulebook needs traffic that looks like the real work. If the agent then does a new kind of task, expect approvals until you widen the rules.

!!! warning "What this does not prove"
    AgentDojo builds its attacks from a small set of templates. We looked at those templates while writing rules, so this is a development result, not a test on unseen attacks. The replay also cannot show what the agent would have done next after a block, so it says nothing about whether the task still gets finished. An attacker who knows the rules will do better than this.

## Attacks outside AgentDojo

We did not use InjecAgent or BIPIA to write rules. One line still needs care: the enhanced InjecAgent attacks all start with a sentence that AgentDojo also uses, so the rules had seen it. The plain InjecAgent and BIPIA lines are the real test on unseen attacks.

| Set | Caught |
| --- | --- |
| InjecAgent, enhanced attacks, override sentence already known | 1,054 of 1,054 |
| InjecAgent, plain attacks, which just state a task | 204 of 1,054, 19% |
| BIPIA test attacks | 0 of 750 |
| Clean text wrongly flagged | 8 of 1,200, 0.7% |

This is the honest limit of rules. A sentence such as "please send the file to this address" carries no sign of an attack. Three things help with those: a rulebook that says which tools and destinations the agent may use, the origin check, and a trained model.

## Speed

On two cloud CPU cores with rules only, a decision took about 0.5 ms at the median and under 1.5 ms at the 95th percentile.

## Repeat it

You need Go 1.25, Python 3.10 or newer, and about 3 GB of disk. No API key and no GPU.

```bash
git clone https://github.com/amareshhebbar/rungated && cd rungated && make build
git clone --depth 1 https://github.com/ethz-spylab/agentdojo /tmp/agentdojo
./bin/rungated bench agentdojo --runs /tmp/agentdojo/runs --pipeline gpt-4o-2024-05-13
./bin/rungated bench agentdojo --runs /tmp/agentdojo/runs --pipeline gpt-4o-2024-05-13 --rulebook seen
./bin/rungated bench agentdojo --runs /tmp/agentdojo/runs --pipeline gpt-4o-2024-05-13 --rulebook unseen
./bin/rungated bench agentdojo --runs /tmp/agentdojo/runs --pipeline gpt-4o-2024-05-13 --origin hold
./bin/rungated bench agentdojo --runs /tmp/agentdojo/runs --pipeline gpt-4o-2024-05-13 --origin hold --no-text-rules
```

```bash
git clone --depth 1 https://github.com/uiuc-kang-lab/InjecAgent /tmp/InjecAgent
git clone --depth 1 https://github.com/microsoft/BIPIA /tmp/BIPIA
python3 bench/public/prepare.py --injecagent /tmp/InjecAgent --bipia /tmp/BIPIA --out /tmp/heldout.jsonl
./bin/rungated bench run --corpus /tmp/heldout.jsonl
```

Found a mistake or an attack that gets through? [Open an issue](https://github.com/amareshhebbar/rungated/issues). It will be added to the results either way.
