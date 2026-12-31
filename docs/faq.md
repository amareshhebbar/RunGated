# FAQ

**Does it stop all prompt injection?** No. It enforces declared policy and detects known patterns. See [Limits](security/limits.md).

**Does it add latency?** A little. With rules only, half of decisions took under 0.5 ms and 95% under 1.5 ms on two cloud CPU cores. Models add more. Measure on your own hardware.

**How do you know it works?** We publish the numbers, the parts that fail and the commands to repeat them. See [Results](results.md).

**Does it send usage data?** Not unless you turn it on. See [Anonymous usage count](security/data_handling.md#anonymous-usage-count).

**Do agents see my provider keys?** No. Keys stay on the gateway.

**What if the gateway goes down?** Fail closed by default. See [Failure modes](security/failure_modes.md).

**Can I run it without internet?** Yes. The Free build needs no network, and models run locally. Enterprise adds a signed offline bundle, see [Air gapped install](enterprise/airgap.md).

**Do I need a model?** No. The rules and the rulebook are free and work without one. A model catches attacks that are only a plain sentence, and finds names and addresses. See [Models](models/overview.md).

**Which models can I use today?** `rungated-guard-mini` finds hidden instructions and `rungated-pii-small` finds personal data. Both are in private beta and part of Enterprise. Guard mini still misses about half of the attacks that look like normal text, see the [blind test](models/overview.md#the-blind-test). You can also load your own ONNX model for free.

**Can I run the models on a Mac?** Not yet. The model pack needs Linux on an Intel or AMD machine. The free gateway runs on macOS.

**Which frameworks work?** Anything that uses an OpenAI or Anthropic compatible client, plus adapters for LangGraph, LangChain, the OpenAI Agents SDK and the Vercel AI SDK.
