---
description: Runtime security for AI agents. Every action checked, scored and recorded.
hide:
  - navigation
  - toc
---

<div class="rg-hero" markdown>

# Check it before it happens

<p class="rg-lede">Rungated sits between your AI agent and everything it touches. Model calls, tool calls and outbound requests are checked against the agent's rulebook, scored for risk, and then allowed, redacted, held for a person, blocked or contained.</p>

<div class="rg-actions" markdown>
[Quickstart](quickstart.md){ .md-button .md-button--primary }
[How it works](concepts.md){ .md-button }
</div>

<div class="rg-terminal" markdown>
```bash
curl -fsSL https://github.com/amareshhebbar/rungated/releases/latest/download/install.sh | sh
rungated serve --dev
open http://localhost:8080
```

</div>

</div>

## Start here

On 6,290 recorded AgentDojo attack runs, attacks that reached their goal fell from 28.1% to 0.4%, with none of 2,756 clean runs interrupted. This comes from rules that know the attack texts of AgentDojo. On plain attacks they had not seen, they catch 19% or less. [Read what that does and does not prove](results.md).

## Find your page

| You | Start with |
| --- | --- |
| I use an assistant on my own computer | [Desktop MCP apps](guides/desktop_mcp.md) |
| I build agents | [Quickstart](quickstart.md), then [LangGraph](guides/langgraph.md), [OpenAI Agents SDK](guides/openai_agents.md) or [Vercel AI SDK](guides/vercel_ai_sdk.md) |
| I run agents for a company | [Data handling](security/data_handling.md), [Kubernetes](self_hosting/kubernetes.md) and [Free and Enterprise](editions.md) |
| I want to check the claims | [Results](results.md) and [Limits](security/limits.md) |

## What it handles

| Problem | What Rungated does |
| --- | --- |
| A web page or document tells the agent to ignore its instructions | Scans everything the model reads and quarantines hidden instructions |
| The agent calls a tool it should not | Checks every tool call against the agent's rulebook before it runs |
| Secrets or customer data leave through the model or the network | Redacts values before the provider sees them and scans outbound requests |
| A risky action needs a person | Holds it and waits for approval in the Console |
| An agent is compromised | Contains it: revokes its tokens and refuses further actions |
| Nobody can say what an agent did | Hash chained audit log, live stream and incident timelines |

## How it fits

```mermaid
flowchart LR
    A[Your agent] -->|model calls| G[Rungated]
    A -->|tool calls| G
    A -->|HTTP| E[Egress proxy]
    G --> P[Rules, detectors, risk]
    E --> P
    P -->|allowed| M[Providers, MCP servers, the web]
    P --> L[Audit log and live stream]
```

## What it is not

Rungated enforces the rules you declare and detects known attack patterns. It does not stop prompt injection in general, and it cannot protect an agent that skips it. Read [Limits](security/limits.md) before you rely on it.
