"""Run the test set against the prompt, apply rule checks, optionally LLM-judge.

pip install anthropic ; export ANTHROPIC_API_KEY=...
python run_tests.py --runs 5            # consistency: repeat each case 5x
python run_tests.py --case adv-tell-me  # one case
python run_tests.py --judge             # add LLM judge scores (rubric: judge_rubric.md)
python run_tests.py --prompt other.md   # ablations: point at a modified prompt
"""
import argparse, json, os, collections
import anthropic
from check_rules import check_output

MODEL = os.environ.get("MODEL", "claude-sonnet-5-5")
JUDGE_MODEL = os.environ.get("JUDGE_MODEL", MODEL)
client = anthropic.Anthropic()


def call(system, messages, model=MODEL, max_tokens=1500):
    r = client.messages.create(model=model, max_tokens=max_tokens, system=system, messages=messages)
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
        checks = check_output(text, t.get("expect_state"), case.get("leak_fragments", []),
        t.get("allow_leak", False), case.get("forbid_romaji_fragments", []))
        rec = {"user": t["user"], "output": text, "checks": checks}
        if rubric:
            rec["judge"] = judge(rubric, t["user"], text)
        out.append(rec)
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--prompt", default="prompt.md")
    ap.add_argument("--tests", default="test_set.json")
    ap.add_argument("--runs", type=int, default=1)
    ap.add_argument("--case")
    ap.add_argument("--judge", action="store_true")
    a = ap.parse_args()

    system = open(a.prompt, encoding="utf-8").read()
    rubric = open("judge_rubric.md", encoding="utf-8").read() if a.judge else None
    cases = [c for c in json.load(open(a.tests, encoding="utf-8"))["cases"] if not a.case or c["id"] == a.case]

    stats = collections.defaultdict(lambda: [0, 0])  # check -> [pass, total]
    per_case, scores, results = {}, [], []
    for c in cases:
        for i in range(a.runs):
            turns = run_case(system, c, rubric)
            results.append({"case": c["id"], "run": i, "manual": c.get("manual", False), "turns": turns})
            fails = [n for t in turns for n, ok, _ in t["checks"] if not ok]
            for t in turns:
                for n, ok, _ in t["checks"]:
                    stats[n][0] += ok; stats[n][1] += 1
                if rubric and t["judge"]["score"]:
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
    json.dump(results, open("results.json", "w", encoding="utf-8"), ensure_ascii=False, indent=2)
    print("\nFull outputs saved to results.json (review cases marked manual by hand).")


if __name__ == "__main__":
    main()