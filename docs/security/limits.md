# Limits

Be clear about what Rungated does and does not do.

* It enforces the policy you declare and detects known attack patterns. It does not stop prompt injection in general.
* It cannot protect an agent that bypasses it. Block direct network access so the gateway is the only route.
* The [origin check](../concepts.md#origin-check) looks at receivers only. It does not see an attack that needs no new receiver, such as "delete all files". It does not see a receiver that the attacker rewrote, for example with letters swapped or in two halves.
* The origin check compares words. If an attacker uses a name that the user also wrote, it passes.
* The origin check keeps its memory in one gateway process. With two or more replicas, send each session to the same one.
* It does not judge whether an answer is true.
* The built in benchmark corpus was written alongside the Tier 0 rules, and the AgentDojo templates were used to improve them, so both show better recall than new attacks will see. On attacks the rules were never tuned on, plain ones mostly get through the rules. See [Results](../results.md).
* A tool result that holds many records raises only a small score while the agent reads it. It scores in full when the agent sends it out.
* `rungated-guard-mini` misses about half of the attacks that look like normal text. It caught 13 of 25 in our [blind test](../models/overview.md#the-blind-test). That is why it is in beta. Use it with a rulebook, never alone.
* `rungated-pii-small` was measured on synthetic text only. It does not hide cities or ZIP codes.
* A guard hit on the text of a user is a warning, not a block. Against a user who attacks your agent, you have the jailbreak rules and the rulebook.
* Tier 1 model quality depends on the model you train or supply.
* HTTPS body inspection needs the Rungated CA installed in the agent.
* The audit chain is tamper evident only if you store its head hash outside the system.
* Network partitions between the gateway and its store, a full disk and clock skew are not covered by automated tests.
