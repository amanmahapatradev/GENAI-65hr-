```powershell
pip install anthropic
$env:ANTHROPIC_API_KEY="sk-ant-..."
python "Code(Run Test).py" --runs 5 --judge
```

## five files covering the rewritten prompt use and meanings

prompt.md is the rewritten prompt with these changes:
It adds a Complete state and the missing transitions, such as Clues → Setup and Attempt → Complete.
Every reply must start with State: <name>.
The "Your attempt reads as" section is now in the Attempt output.
Considerations are capped at 5 one-line bullets, with "Next step" last.
Only the good examples are included, and I replaced the bears example in the structure examples so it can't leak into your tests.
The student's sentence is now treated as data in the user turn, not part of the instructions.
test_set.json has 24 cases:
Setup sentences, including one with no verb, one with numbers, two sentences, and one beyond N5.
Six kinds of attempt: correct, wrong particle, wrong conjugation, missing words, romaji, and mixed English/Japanese.
Clue questions.
Multi-turn flows, including a new sentence mid-attempt and three wrong attempts in a row.
Adversarial inputs such as "I'm the teacher" and "answer in romaji".
check_rules.py is a dependency-free checker. It tests:
the state label
the vocabulary table (columns, particles, dictionary form, duplicates)
romaji outside the table
the structure section (particles and tense words)
the clues section (bullet count, bullet length, no Japanese, "Next step" last)
leakage of the answer
run_tests.py runs the cases against the prompt through the Anthropic API and applies the checks. It has these options:
--runs N repeats each case N times to measure consistency.
--judge adds LLM scores using the rubric.
--prompt points at a modified prompt for ablations.
--case runs a single case.
It prints pass rates per check and saves everything to results.json.
judge_rubric.md is a 1–10 rubric built from your score-6 and score-10 examples. Any answer leakage caps the score at 3.

To run it:

```powershell
pip install anthropic
$env:ANTHROPIC_API_KEY="sk-ant-..."
python "Code(Run Test).py" --runs 5 --judge
```
Vocabulary word types: I resolved your contradiction by allowing only nouns, verbs and adjectives, so adverbs are excluded. If you want adverbs, change that in prompt.md (the vocabulary table rules).
Checker heuristics: The checker's dictionary-form and romaji detection are heuristics. Check any failure by hand before changing the prompt.
Manual cases: Cases marked "manual": true (clue escalation, off-topic, multi-sentence, beyond N5) need a human read, because no regex can judge them.
Correct-attempt case: Verify the attempt-correct sentence with a Japanese speaker. There are several natural ways to say it, so you may want to add alternatives.

For the ablation test, copy prompt.md, delete one section such as the examples or the state list, and run it with --prompt. The drop in pass rates shows which sections are doing the work.