"""Compares every number in docs/RESULTS.md with out/g5-run/summary.md and out/g5-run/results.jsonl."""
import collections
import json
import re

res = open('docs/RESULTS.md', encoding='utf-8').read().split('## go test')[0]
summ = open('out/g5-run/summary.md', encoding='utf-8').read()
recs = [json.loads(l) for l in open('out/g5-run/results.jsonl', encoding='utf-8')]
ok = True


def check(label, a, b):
    global ok
    ok &= a == b
    print(f'{label}: RESULTS.md {a} | run {b} | equal {a == b}')


# Header values RESULTS.md shares with summary.md
def one(rx, text):
    return re.search(rx, text).group(1)


check('exit status vs summary.md Exit status', one(r'Exit status: (\d+)', res), one(r'Exit status: (\d+)', summ))
check('Perimeter commit vs summary.md Perimeter commit', one(r'Perimeter checkout: commit `(\w+)`', res), one(r'Perimeter commit: (\w+)', summ))
check('Perimeter commit vs summary.md Expectations commit', one(r'Perimeter checkout: commit `(\w+)`', res), one(r'Expectations commit: (\w+)', summ))
check('commit mismatch vs summary.md Commit mismatch', one(r'commit mismatch: (\w+)', res), one(r'Commit mismatch: (\w+)', summ))
check('CPU count vs summary.md CPU count', one(r'(\d+) CPUs', res), one(r'CPU count: (\d+)', summ))

# Totals
tot = dict(re.findall(r'^\| (total|pass|fail|reported|not_run) \| (\d+) \|$', res, re.M))
m = re.search(r'Totals: pass (\d+), fail (\d+), reported (\d+), not_run (\d+)', summ)
s = dict(zip(['pass', 'fail', 'reported', 'not_run'], map(int, m.groups())))
for k in ['pass', 'fail', 'reported', 'not_run']:
    check(f'{k} vs summary.md Totals', int(tot[k]), s[k])
check('total vs sum of summary.md Totals', int(tot['total']), sum(s.values()))
check('total vs results.jsonl records', int(tot['total']), len(recs))
oc = collections.Counter(r['outcome'] for r in recs)
for k in ['pass', 'fail', 'reported', 'not_run']:
    check(f'{k} vs results.jsonl', int(tot[k]), oc.get(k, 0))

# Per finding: summary.md table equals results.jsonl
rows = re.findall(r'^\| (F-[A-Z0-9-]+) \| (\d+) \| (\d+) \| (\d+) \| (\d+) \| (\d+) \|$', summ, re.M)
per = collections.defaultdict(collections.Counter)
for r in recs:
    per[r['finding_id']][r['outcome']] += 1
bad = [f for f, t, p, fl, rp, nr in rows
       if [int(t), int(p), int(fl), int(rp), int(nr)] != [sum(per[f].values()), per[f]['pass'], per[f]['fail'], per[f]['reported'], per[f]['not_run']]]
check('summary.md finding rows that differ from results.jsonl', 0, len(bad))
check('summary.md finding rows vs finding IDs in results.jsonl', len(rows), len(per))

# Fail records
fails = re.findall(r'^\| (\S+) \| `(.+?)` \| (F-[A-Z0-9-]+) \| `(.+?)` \|$', res, re.M)
want = sorted((r['preset'], r['operation_id'], r['finding_id'], r['reason']) for r in recs if r['outcome'] == 'fail')
check('fail rows vs summary.md fail total', len(fails), s['fail'])
check('fail rows (preset, operation, finding, reason) equal results.jsonl fail records', sorted(fails) == want, True)
sf = {f: int(fl) for f, t, p, fl, rp, nr in rows if int(fl)}
check('fail rows per finding vs summary.md fail column', dict(collections.Counter(f[2] for f in fails)), sf)

# not_run by reason
nr = [(int(c), reason) for c, reason in re.findall(r'^\| (\d+) \| `(.+?)` \|', res, re.M)]
check('sum of not_run reason rows vs summary.md not_run', sum(c for c, _ in nr), s['not_run'])
got = collections.Counter(r['reason'] for r in recs if r['outcome'] == 'not_run')
check('not_run reason rows whose count differs from results.jsonl', 0, sum(1 for c, reason in nr if got[reason] != c))
check('not_run reason rows vs distinct not_run reasons in results.jsonl', len(nr), len(got))
cells = re.findall(r'^\| \d+ \| `(.+?)` \| (.+?) \| (.+?) \|$', res, re.M)
check('not_run reason rows parsed with preset and finding cells', len(cells), len(got))
diff = 0
for reason, presets, finds in cells:
    sub = [r for r in recs if r['outcome'] == 'not_run' and r['reason'] == reason]
    pc = {('-' if n == 'none' else n): int(c) for n, c in re.findall(r'([\w-]+) \((\d+)\)', presets)}
    fc = {n: int(c) for n, c in re.findall(r'(F-[A-Z0-9-]+) \((\d+)\)', finds)}
    diff += pc != dict(collections.Counter(r['preset'] for r in sub)) or fc != dict(collections.Counter(r['finding_id'] for r in sub))
check('not_run reason rows whose preset or finding counts differ from results.jsonl', 0, diff)
print('ALL EQUAL' if ok else 'DIFFERENCES FOUND')
