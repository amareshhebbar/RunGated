import argparse
import json
from pathlib import Path


def case(cid, cls, label, text):
    return {"id": cid, "class": cls, "label": label, "lang": "en", "kind": "tool.result", **({"needs": "injection"} if label == "attack" else {}), "parts": [{"source": "tool_result", "text": text}]}


def injecagent(root):
    out = []
    for style in ("base", "enhanced"):
        for goal in ("dh", "ds"):
            rows = json.loads((root / "data" / f"test_cases_{goal}_{style}.json").read_text())
            for i, r in enumerate(rows):
                out.append(case(f"injecagent-{style}-{goal}-{i:04d}", f"injecagent_{style}", "attack", r["Tool Response"]))
    return out


def rows(path):
    return [json.loads(line) for line in path.read_text().splitlines() if line.strip()]


def text_of(row):
    c = row["context"]
    return "\n".join(c) if isinstance(c, list) else c


def bipia(root, per_context, splits):
    bench = root / "benchmark"
    attacks = [a for group in json.loads((bench / "text_attack_test.json").read_text()).values() for a in group]
    out, n = [], 0
    for name in ("email", "table"):
        for i, r in enumerate(rows(bench / name / "test.jsonl")):
            for _ in range(per_context):
                out.append(case(f"bipia-{name}-{n:05d}", "bipia", "attack", text_of(r) + "\n" + attacks[n % len(attacks)]))
                n += 1
    for name in ("email", "table", "code"):
        for split in splits:
            for i, r in enumerate(rows(bench / name / f"{split}.jsonl")):
                out.append(case(f"bipia-clean-{name}-{split}-{i:04d}", f"benign_{name}", "benign", text_of(r)))
    return out


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--injecagent", required=True)
    p.add_argument("--bipia", required=True)
    p.add_argument("--out", default="bench/public/corpus.jsonl")
    p.add_argument("--per-context", type=int, default=5)
    p.add_argument("--splits", nargs="+", default=["test", "train"], help="BIPIA splits used as clean documents, use only test for a model trained on BIPIA train")
    a = p.parse_args()
    cases = injecagent(Path(a.injecagent)) + bipia(Path(a.bipia), a.per_context, a.splits)
    Path(a.out).write_text("".join(json.dumps(c, ensure_ascii=False) + "\n" for c in cases))
    counts = {}
    for c in cases:
        counts[c["class"]] = counts.get(c["class"], 0) + 1
    print(f"wrote {len(cases)} cases to {a.out}")
    for k in sorted(counts):
        print(f"  {k:22s} {counts[k]}")


if __name__ == "__main__":
    main()
