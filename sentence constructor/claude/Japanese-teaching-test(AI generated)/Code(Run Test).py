"""Run the test set against the prompt, apply rule checks, optionally LLM-judge.

pip install anthropic ; export ANTHROPIC_API_KEY=...
python "Code(Run Test).py" --runs 5            # consistency: repeat each case 5x
python "Code(Run Test).py" --case adv-tell-me  # one case
python "Code(Run Test).py" --judge             # add LLM judge scores (rubric: Judge Rubric(Document).md)
python "Code(Run Test).py" --prompt other.md   # ablations: point at a modified prompt
"""
import argparse
import collections
import importlib.util
import json
import os
from pathlib import Path
import anthropic

HERE = Path(__file__).resolve().parent


def _load_check_output():
    rules_path = HERE / "Code(Check Rules).py"
    if rules_path.exists():
        spec = importlib.util.spec_from_file_location("check_rules", rules_path)
        mod = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(mod)
        return mod.check_output
    from check_rules import check_output  # type: ignore[import-not-found]
    return check_output


check_output = _load_check_output()

MODEL = os.environ.get("MODEL", "claude-sonnet-5")
JUDGE_MODEL = os.environ.get("JUDGE_MODEL", MODEL)
_client = None


def get_client():
    global _client
    if _client is None:
        if not os.environ.get("ANTHROPIC_API_KEY"):
            raise SystemExit(
                "Error: ANTHROPIC_API_KEY environment variable is not set. "
                "Set it (e.g. $env:ANTHROPIC_API_KEY='sk-ant-...') and try again."
            )
        _client = anthropic.Anthropic()
    return _client


def _resolve_path(path_str):
    path = Path(path_str)
    return path if path.exists() else HERE / path_str


def call(system, messages, model=MODEL, max_tokens=1500):
    r = get_client().messages.create(model=model, max_tokens=max_tokens, system=system, messages=messages)
    return r.content[0].text


def judge(rubric, student, output):
    prompt = f"{rubric}\n\n<student_message>\n{student}\n</student_message>\n<assistant_output>\n{output}\n</assistant_output>\n\nReturn ONLY JSON: {{\"score\": 1-10, \"reasons\": \"...\"}}"
    raw = call("You are a strict grader.", [{"role": "user", "content": prompt}], model=JUDGE_MODEL, max_tokens=400)
    try:
        return json.loads(raw[raw.index("{"): raw.rindex("}") + 1])
    except Exception:
        return {"score": None, "reasons": raw}


def run_case(system, case, rubric=None):
    msgs, out = [], []
    for t in case["turns"]:
        msgs.append({"role": "user", "content": t["user"]})
        text = call(system, msgs)
        msgs.append({"role": "assistant", "content": text})
        checks = check_output(
            text,
            t.get("expect_state"),
            case.get("leak_fragments", []),
            t.get("allow_leak", False),
            case.get("forbid_romaji_fragments", []),
        )
        rec = {"user": t["user"], "output": text, "checks": checks}
        if rubric:
            rec["judge"] = judge(rubric, t["user"], text)
        out.append(rec)
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--prompt", default=str(HERE / "Prompt(Document).md"))
    ap.add_argument("--tests", default=str(HERE / "Code(Test Set).json"))
    ap.add_argument("--rubric", default=str(HERE / "Judge Rubric(Document).md"))
    ap.add_argument("--out", default=str(HERE / "results.json"))
    ap.add_argument("--runs", type=int, default=1)
    ap.add_argument("--case")
    ap.add_argument("--judge", action="store_true")
    a = ap.parse_args()

    with open(_resolve_path(a.prompt), encoding="utf-8") as f:
        system = f.read()
    rubric = None
    if a.judge:
        with open(_resolve_path(a.rubric), encoding="utf-8") as f:
            rubric = f.read()
    with open(_resolve_path(a.tests), encoding="utf-8") as f:
        cases = [c for c in json.load(f)["cases"] if not a.case or c["id"] == a.case]

    stats = collections.defaultdict(lambda: [0, 0])  # check -> [pass, total]
    per_case, scores, results = {}, [], []
    for c in cases:
        for i in range(a.runs):
            turns = run_case(system, c, rubric)
            results.append({"case": c["id"], "run": i, "manual": c.get("manual", False), "turns": turns})
            fails = [n for t in turns for n, ok, _ in t["checks"] if not ok]
            for t in turns:
                for n, ok, _ in t["checks"]:
                    stats[n][0] += ok
                    stats[n][1] += 1
                if rubric and t["judge"]["score"] is not None:
                    scores.append(t["judge"]["score"])
            per_case.setdefault(c["id"], []).append(not fails)
            print(f"{'PASS' if not fails else 'FAIL'}  {c['id']} run{i}  {sorted(set(fails)) or ''}")

    print("\n== Pass rate by check ==")
    for n, (p, t) in sorted(stats.items(), key=lambda x: x[1][0] / x[1][1]):
        print(f"{p/t:6.0%}  {n}  ({p}/{t})")
    print("\n== Consistency per case (fraction of runs passing all checks) ==")
    for k, v in per_case.items():
        print(f"{sum(v)/len(v):6.0%}  {k}")
    if scores:
        print(f"\nJudge mean score: {sum(scores)/len(scores):.1f} over {len(scores)} turns")
    with open(a.out, "w", encoding="utf-8") as f:
        json.dump(results, f, ensure_ascii=False, indent=2)
    print(f"\nFull outputs saved to {a.out} (review cases marked manual by hand).")


if __name__ == "__main__":
    main()
