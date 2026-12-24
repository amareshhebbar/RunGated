# FAQ

**Does it stop all prompt injection?** No. It enforces declared policy and detects known patterns. See [Limits](security/limits.md).

**Does it add latency?** A little. With rules only, half of decisions took under 0.5 ms and 95% under 1.5 ms on two cloud CPU cores. Models add more. Measure on your own hardware.

**How do you know it works?** We publish the numbers, the parts that fail and the commands to repeat them. See [Results](results.md).

**Does it send usage data?** Not unless you turn it on. See [Anonymous usage count](security/data_handling.md#anonymous-usage-count).

**Do agents see my provider keys?** No. Keys stay on the gateway.

**What if the gateway goes down?** Fail closed by default. See [Failure modes](security/failure_modes.md).

**Can I run it without internet?** Yes. The Free build needs no network, and models run locally. Enterprise adds a signed offline bundle, see [Air gapped install](enterprise/airgap.md).

**Which frameworks work?** Anything that uses an OpenAI or Anthropic compatible client, plus adapters for LangGraph, LangChain, the OpenAI Agents SDK and the Vercel AI SDK.
