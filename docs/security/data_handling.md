# Data handling and audit

This page states what Rungated sees, what it stores, what it sends elsewhere and how far the audit trail can be trusted. It describes the code as shipped. Where a guarantee has a limit, the limit is stated.

## What passes through

Every action the gateway evaluates carries text: prompts, model output, tool arguments, tool results, MCP resources, HTTP bodies seen by the egress proxy. Detectors read that text in memory. Tier 1 models run in process on the gateway host. The optional LLM judge (Tier 2) sends the held action to the model you configure, so enabling it sends that text to that provider. Leave it off where data must not leave your network.

## What is stored

| Data | Where | Content |
| --- | --- | --- |
| Decision events | Store (embedded file or Postgres), event bus | Verdict, score, findings, the action with text. Text is truncated to `MaxStoredText` (default 4000 characters). Spans matched by non injection detectors are replaced with `[masked:<class>]` before storage |
| Audit records | Store | Sequence number, time, event id, tenant, agent, type, verdict, score, a SHA 256 digest of the event, previous hash, own hash. No action text |
| Vault mappings | In memory, per session | Original value to token mapping for redaction and restore. Expires after 24 hours of idle time |
| Origin check | In memory, per session | The last request of the user, up to 4000 characters, and salted hashes of words from texts the agent read. No text of a tool result. Gone after one hour of idle time |
| Approvals | Store | The held action, approver, outcome |
| Forensic snapshots | Local files or S3 | Written on containment. Contain action text and recent session history, so treat them as sensitive and apply bucket level controls |
| Master key | `data_dir/master.key` (mode 0600) or `RUNGATED_MASTER_KEY` | 32 byte key. Per tenant keys are derived from it. Back it up, losing it makes encrypted data unrecoverable |

Per agent control: `spec.privacy.storeContent: false` stores no action text at all, only verdicts, scores and findings. Use it for agents that handle the most sensitive data.

## Limits of masking in stored text

Masking removes values that a detector recognised. A value no detector recognised is stored as is, within the 4000 character cap. Injection findings are deliberately not masked because the matched text is the evidence. If your compliance position is that no customer text may be stored, set `storeContent: false` instead of relying on masking.

## Redaction before the model

With `privacy.redactBeforeModel: true` and matching `redactClasses` or default sensitive classes, matched values are replaced by session scoped tokens before the request reaches the model provider. Tokens in the model response are restored on the way back, including inside streamed output and, when `restoreInToolArgs` is true, inside tool arguments. Values are encrypted with AES GCM under the tenant key while held. The provider does not see a value that was found, but it does see the text around it. A value that no detector found goes through as it is. The rules find emails, phone numbers, cards, some government IDs and known kinds of keys. Names and street addresses need a [personal data model](../models/overview.md#what-pii-small-hides).

The whole chat is checked on every request, including the arguments of earlier tool calls. Before version 0.12.3 those arguments were not checked, so a restored value could reach the provider on the next turn. Update if you use an older version.

## Where data goes

| Destination | When | What |
| --- | --- | --- |
| Model providers | Always, for allowed LLM requests | Request text after redaction |
| Webhooks, and in Enterprise ClickHouse, Slack, email | When configured | Event payloads. The same masking and truncation as stored events apply. Webhooks are signed with HMAC SHA 256 |
| LLM judge, Enterprise | When enabled | The action text and the last request of the user |
| Model server | When `cloud.api_key` and `cloud.url` are set | The text being scored, sent to the server you chose |
| S3, Enterprise | When snapshots are pointed at it | Forensic snapshots |
| Us | Never, unless you turn on the anonymous usage count | See below. No text, names, hosts, keys or rules in any case |

## Anonymous usage count

Off by default. Turn it on with `RUNGATED_TELEMETRY=on` or:

```yaml
telemetry:
  enabled: true
```

It helps us know whether anyone uses this. Ten minutes after start, and then once a day, the gateway sends this and nothing else:

```json
{
  "install_id": "9f2c0f3e6b0d4a51b7c8d9e0f1a2b3c4",
  "version": "0.11.0",
  "edition": "free",
  "os": "linux",
  "arch": "amd64",
  "decisions": "1000 to 9999",
  "agents": "1 to 9",
  "models": false
}
```

The id is random and is kept in `data_dir/install_id`. Delete the file to get a new one. Decisions and agents are ranges, not exact counts, and cover the time since the gateway started. Like any web request, it reaches the server from your IP address, which we do not store in the table. A failed ping is ignored and never slows a decision. A build with no endpoint set sends nothing even when this is on. The code is `internal/telemetry/telemetry.go`, and the table it writes to is `deploy/telemetry/supabase.sql`. Set `telemetry.url` to send it to your own server.

## Audit trail

Each audit record includes the hash of the previous record, so changing, deleting or reordering a record breaks every later hash. `GET /v1/audit/verify` recomputes the chain, and with events checking on it also compares each record against the stored event digest. The Console has the same check.

What this protects: accidental corruption and tampering with part of the history by someone who can edit rows but does not recompute the whole chain.

What this does not protect: an attacker with write access to the store who rewrites the chain from the point of change onward and recomputes every hash. To close that gap, export the head hash on a schedule to a system the gateway operator cannot write to, such as a write once bucket, a ticket or a separate log service, and compare it during verification. The verify response returns `head_hash` and `records` for this purpose.

## Audit timing

Audit appends are asynchronous. A decision is returned to the caller first and the audit record follows, usually within tens of milliseconds on the embedded store and local bus. If the process is killed with SIGKILL inside that window, the decision was made and enforced but its audit record is lost, because the local bus is in memory. Records already written survive a kill and the chain still verifies, this is tested in `scripts/outage_test.py`. For deployments where no decision may go unaudited, use the NATS JetStream bus in Enterprise, which persists events before they are processed, and keep Postgres as the store.

## Access control

The Console and control API use an admin API key. Enterprise adds scoped keys per role (security, developer, auditor) and tenant scoping on containment and release. Agents authenticate with their own agent key or a short lived agent token. `serve --dev` turns authentication off and is for local use only.

## Retention and deletion

The embedded store keeps everything until you delete the data directory. Postgres retention is yours to configure. The vault holds mappings in memory only and clears them after the session TTL or when the process exits.
