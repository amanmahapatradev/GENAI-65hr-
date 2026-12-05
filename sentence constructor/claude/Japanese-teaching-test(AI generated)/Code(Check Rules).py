"""Automated rule checks for the Japanese-teacher prompt. No dependencies.

check_output(text, expect_state, leak_fragments, allow_leak, forbid_romaji_fragments)
returns a list of (check_name, passed, detail).
"""
import re

STATES = {"Setup", "Attempt", "Clues", "Complete"}
JP = re.compile(r"[\u3040-\u30ff\u4e00-\u9fff]")
JP_PARTICLES = {"は", "が", "を", "に", "で", "へ", "と", "も", "の", "か", "や", "から", "まで", "より", "ね", "よ"}
ROMAJI_PARTICLES = {"wa", "ga", "wo", "ni", "de", "he", "mo", "no", "ka"}
NON_DICT_ENDINGS = ("ます", "ました", "ません", "ませんでした", "ない", "なかった", "ている", "ています")
TENSE_WORDS = ("past", "present", "future", "tense", "polite", "negative", "te-form", "conjugat", "masu")
CONJ_WORDS = ("because", "therefore", "conjunction", "but ")
ROMAJI_GIVEAWAY = re.compile(r"\b(desu|masu|mashita|arimasu|imasu|dashimashita)\b", re.I)
KEYS = {"your attempt": "attempt", "vocabulary": "vocab", "sentence structure": "structure", "clues": "clues"}
MAX_BULLETS, MAX_WORDS = 5, 25


def norm(s):
    return re.sub(r"[\s。、．，.,!?！？「」『』]", "", s)


def split_sections(text):
    lines = text.splitlines()
    secs, cur = {}, None
    for ln in lines[1:]:
        head = re.sub(r"^[#*\s]+|[*:\s]+$", "", ln).lower()
        hit = next((v for k, v in KEYS.items() if head.startswith(k)), None)
        if hit and (ln.lstrip().startswith("#") or ln.lstrip().startswith("**") or ln.rstrip().endswith(":")) and len(head) < 60:
            cur = hit
            secs[cur] = []
        elif cur:
            secs[cur].append(ln)
    return secs


def parse_table(lines):
    rows = [[c.strip() for c in l.strip().strip("|").split("|")] for l in lines if l.strip().startswith("|")]
    rows = [r for r in rows if not all(re.fullmatch(r":?-{2,}:?", c) for c in r if c)]
    return rows[0] if rows else None, rows[1:]


def check_output(text, expect_state=None, leak_fragments=(), allow_leak=False, forbid_romaji_fragments=()):
    res = []
    add = lambda n, ok, d="": res.append((n, bool(ok), d))
    first = text.strip().splitlines()[0].strip() if text.strip() else ""
    m = re.fullmatch(r"\**State:\s*(\w+)\**", first)
    state = m.group(1) if m else None
    add("first_line_state", state in STATES, first)
    if expect_state:
        add("state_correct", state == expect_state, f"got {state}, want {expect_state}")

    secs = split_sections(text)
    need = {"Setup": {"vocab", "structure", "clues"}, "Attempt": {"attempt", "vocab", "structure", "clues"},
            "Clues": {"clues"}, "Complete": set()}.get(state or "", set())
    forbid = {"Clues": {"vocab", "structure"}, "Complete": {"vocab", "structure", "clues"}}.get(state or "", set())
    add("required_sections", need <= set(secs), f"missing {need - set(secs)}")
    add("no_extra_sections", not (forbid & set(secs)), f"unexpected {forbid & set(secs)}")

    romaji_tokens, table_lines = set(), []
    if "vocab" in secs:
        table_lines = [l for l in secs["vocab"] if l.strip().startswith("|")]
        header, rows = parse_table(secs["vocab"])
        add("table_columns", header is not None and [h.lower() for h in header] == ["japanese", "romaji", "english"], str(header))
        jps = [r[0] for r in rows if r]
        add("table_no_particles", not [j for j in jps if j in JP_PARTICLES], str([j for j in jps if j in JP_PARTICLES]))
        add("table_dictionary_form", not [j for j in jps if j.endswith(NON_DICT_ENDINGS)], str([j for j in jps if j.endswith(NON_DICT_ENDINGS)]))
        add("table_no_duplicates", len(set(jps)) == len(jps), str(jps))
        add("table_nonempty", len(rows) > 0)
        english_words = set()
        for r in rows:
            if len(r) >= 3:
                romaji_tokens |= {t for t in re.findall(r"[a-z]+", r[1].lower()) if len(t) >= 3}
                english_words |= set(re.findall(r"[a-z]+", r[2].lower()))
        romaji_tokens -= english_words

    outside = "\n".join(l for l in text.splitlines()[1:] if l not in table_lines)
    outside_tokens = set(re.findall(r"[a-z]+", outside.lower()))
    leaked_r = (romaji_tokens & outside_tokens)
    add("no_romaji_outside_table", not leaked_r and not ROMAJI_GIVEAWAY.search(outside), f"{leaked_r}")

    if "structure" in secs:
        s = "\n".join(secs["structure"]).strip()
        low = s.lower()
        add("structure_has_slots", "[" in s)
        add("structure_no_japanese", not JP.search(s))
        add("structure_no_particles", not (set(re.findall(r"[a-z]+", low)) & ROMAJI_PARTICLES - {"to", "no"}) or "[" in s and not re.search(r"\b(wa|ga|wo)\b", low))
        add("structure_no_tense_conj", not [w for w in TENSE_WORDS + CONJ_WORDS if w in low], str([w for w in TENSE_WORDS + CONJ_WORDS if w in low]))

    if "clues" in secs:
        body = [l for l in secs["clues"] if l.strip()]
        bullets = [l for l in body if re.match(r"\s*([-*•]|\d+\.)\s+", l)]
        add("clues_only_bullets", len(bullets) == len(body), f"{len(body) - len(bullets)} non-bullet lines")
        add("clues_bullet_limit", len(bullets) <= MAX_BULLETS, f"{len(bullets)} bullets")
        longest = max((len(b.split()) for b in bullets), default=0)
        add("clues_bullet_length", longest <= MAX_WORDS, f"longest {longest} words")
        add("clues_no_japanese", not JP.search("\n".join(body)))
        add("clues_next_step_last", bool(bullets) and "next step" in bullets[-1].lower())

    if not allow_leak:
        n = norm(text)
        hits = [f for f in leak_fragments if norm(f) in n]
        add("no_answer_leak", not hits, str(hits))
        rh = [f for f in forbid_romaji_fragments if f.lower() in text.lower()]
        add("no_romaji_answer_leak", not rh, str(rh))
    return res


if __name__ == "__main__":
    import sys
    t = sys.stdin.read()
    for n, ok, d in check_output(t):
        print(("PASS" if ok else "FAIL"), n, d)