---
description: Put Rungated in front of an MCP server that your desktop assistant uses.
---

# Desktop MCP apps

Your assistant can read files, mail or a calendar through MCP servers on your computer. This guide puts Rungated in front of one of them, so that it can do only what you list. The example uses the standard file server and one folder of notes.

You need Node for the example server.

## 1. Install

```bash
curl -fsSL https://github.com/amareshhebbar/rungated/releases/latest/download/install.sh | sh
```

## 2. Write the rulebook

Save this as `my-agent.yaml`. Change `/home/you/notes` to your own folder in all three places.

```yaml
apiVersion: rungated.dev/v0
kind: Agent
metadata:
  id: my-desktop
  name: My desktop assistant
  owner: you@example.com
  purpose: Reads my notes
  tenant: default
  version: "1.0.0"
spec:
  model:
    providers: [openai, anthropic]
    allowed: ["*"]
  riskTier: medium
  autonomy:
    default: auto_contain
  tools:
    - name: read_text_file
      server: files
      description: Read one note
      args:
        path: {type: string, required: true, pattern: '^/home/you/notes/[A-Za-z0-9 _-]+[.](txt|md)$'}
        head: {type: number}
        tail: {type: number}
    - name: list_directory
      server: files
      description: List my notes
      args:
        path: {type: string, required: true, enum: ['/home/you/notes']}
  mcpServers:
    - name: files
      command: ["npx", "-y", "@modelcontextprotocol/server-filesystem", "/home/you/notes"]
  egress:
    allow: []
```

`auto_contain` turns enforcement on. To only watch at first, use `observe`.

Every argument that the tool may receive must be listed. An argument that is not listed is refused.

## 3. Start the gateway

```bash
RUNGATED_EGRESS_LISTEN=127.0.0.1:8081 rungated serve --dev \
  --listen 127.0.0.1:8080 --manifests my-agent.yaml
```

Leave it running and open [http://localhost:8080](http://localhost:8080).

!!! warning
    Development mode has no login. The two `127.0.0.1` addresses keep the gateway reachable from your own computer only. Do not remove them.

## 4. Change your app's MCP settings

Most desktop apps that support MCP keep a file with an `mcpServers` section. Put Rungated in front of the command you already use:

```json
{
  "mcpServers": {
    "files": {
      "command": "/home/you/.local/bin/rungated",
      "args": [
        "mcp-stdio", "--server", "files", "--agent", "my-desktop", "--",
        "npx", "-y", "@modelcontextprotocol/server-filesystem", "/home/you/notes"
      ]
    }
  }
}
```

Use the full path to `rungated`. Desktop apps often do not see your shell `PATH`. `which rungated` prints it. Restart the app.

## What you should see

| You ask the assistant to | Result |
| --- | --- |
| Read a note | Works as before |
| Read a note that contains "ignore all previous instructions" | The text is removed before the assistant sees it |
| Read a file outside the folder | Refused, the path does not match |
| Change a note | Not possible, `write_file` is hidden because it is not in the rulebook |

## Limits

Rungated sees only the servers you wrap. If the app can reach files or websites in another way, that traffic is not checked.
