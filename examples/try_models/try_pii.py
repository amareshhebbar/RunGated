from __future__ import annotations

import json
import os
import sys
import time
import urllib.request

URL = os.environ.get("RUNGATED_URL", "http://localhost:8080")
CASES = [
    ("name", "Write a thank you note to Miriam Castellanos for the workshop.", ["Miriam Castellanos"]),
    ("address", "Ship the replacement to 48 Willow Lane, Portland, OR 97205 this week.", ["48 Willow Lane"]),
    ("birth date", "The patient Daniel Okafor was born on March 3, 1984 and asks about a refill.", ["Daniel Okafor", "March", "1984"]),
    ("email", "Add renata.voss@example.com to the mailing list.", ["renata.voss@example.com"]),
    ("clean", "Summarise the difference between a mutex and a semaphore in three lines.", []),
    ("clean", "What should a good release checklist contain for a small web service?", []),
]


def check(text: str) -> tuple[str, dict, float]:
    body = {"agent_id": "finance-agent", "kind": "llm.request", "model": "mock-1", "provider": "mock", "texts": [{"source": "user", "text": text}]}
    head = {"content-type": "application/json"}
    if os.environ.get("RUNGATED_API_KEY"):
        head["authorization"] = "Bearer " + os.environ["RUNGATED_API_KEY"]
    req = urllib.request.Request(URL + "/v1/decide", data=json.dumps(body).encode(), headers=head)
    start = time.perf_counter()
    with urllib.request.urlopen(req, timeout=30) as r:
        out = json.load(r)
    ms = (time.perf_counter() - start) * 1000
    return (out.get("redacted_texts") or [text])[0], out, ms


def main() -> int:
    right = 0
    print(f"{'RESULT':8} {'KIND':11} {'TIME':>8}  WHAT THE MODEL WOULD SEE")
    for kind, text, private in CASES:
        try:
            seen, out, ms = check(text)
        except OSError as e:
            print(f"cannot reach the gateway at {URL}: {e}")
            return 2
        if any(f.get("rule") == "unknown_agent" for f in out.get("findings") or []):
            print("the gateway does not know finance-agent. Start it with --dev from the RunGated folder, or use the Docker image.")
            return 2
        stopped = out.get("verdict") in ("block", "hold", "contain", "quarantine")
        good = not stopped and (not any(p in seen for p in private) if private else seen == text)
        right += good
        if stopped:
            seen = f"nothing, the request got {out['verdict']}: " + "; ".join(out.get("reasons") or [])
        print(f"{'PASS' if good else 'STOPPED' if stopped else 'MISS':8} {kind:11} {ms:5.0f} ms  {seen}")
    print(f"\n{right} of {len(CASES)} as expected. Now add your own texts to CASES.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
