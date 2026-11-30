#!/usr/bin/env python3
"""googleapi mode of scripts/gen-args.py (decisions.md D-IM-16): write calls_gen.go for google.golang.org/api.

Each call-table row (a generated XCall.doRequest) gets one static entry: the package's service is built on the HTTP
client the caller gives, the call's constructor is reached through the service's resource fields, its positional
arguments (path parameters and the request body) are filled with fixed placeholder values (strings "harness", numbers
1, a request body with its first string field set), and Do sends the request. The constructor's positional arguments
are what the SDK requires: it builds the request path and body from them. A path parameter the SDK expands over
several segments ({+name}, {+parent}) takes the segments the expected operation's path in the stored f3cbf08 catalog
names, each of its parameters "harness" (accounts/harness/notificationSetting; decisions.md D-IM-30).

Usage: scripts/gen-args.py googleapi <sdk-source-dir> <module-path> <calltable.json> <go-package> <out.go>
"""
import json
import os
import re
import sys

SRC, MODULE, TABLE, GOPKG, OUT = sys.argv[1:6]

table = json.load(open(TABLE, encoding='utf-8'))
cache = {}
CATALOG = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'harness', 'oracle', 'catalog-f3cbf08.json')
op_paths = {(p['name'], o['id']): o['path'] for p in json.load(open(CATALOG, encoding='utf-8'))['presets']
            for o in p['operations']}


def expanded(row, arg):
    """The value of a {+arg} path parameter: the segments the expected operation's path has in its place, each of
    their parameters "harness"; "harness" when the row's path has no {+arg} or no operation path fits."""
    tpl = row['endpoint'].split(' ', 1)[1]
    if '{+' + arg + '}' not in tpl:
        return 'harness'
    ids = [row['operation_id']] if row.get('operation_id') else row.get('candidates') or []
    pattern = '^'
    for part in re.split(r'(\{[^}]*\})', tpl):
        if part == '{+' + arg + '}':
            pattern += '(?P<v>.+)'
        elif part.startswith('{'):
            pattern += '[^/]+'
        else:
            pattern += re.escape(part)
    for i in ids:
        m = re.match(pattern + '$', op_paths.get((row['preset'], i), '').split('?', 1)[0])
        if m:
            return re.sub(r'\{[^}]*\}', 'harness', m.group('v'))
    return 'harness'



def package(d):
    if d not in cache:
        name = os.path.basename(os.path.dirname(os.path.join(SRC, d, 'x'))) + '-gen.go'
        files = [n for n in os.listdir(os.path.join(SRC, d)) if n.endswith('-gen.go')]
        text = open(os.path.join(SRC, d, files[0]), encoding='utf-8').read()
        cache[d] = text
    return cache[d]


def alias(d):
    return re.sub(r'[^a-z0-9]', '', d.replace('/', ''))


entries, skipped, imports = [], [], {}
for row in table['rows']:
    src = row['source'].rsplit(':', 1)[0]
    d = os.path.dirname(src)
    call_type = row['sdk_method'].split('.')[0]
    text = package(d)
    m = re.search(r'^func \(r \*(\w+)\) (\w+)\((.*?)\) \*' + call_type + r' \{', text, re.M)
    if not m:
        skipped.append((row['source'], f'no constructor returns *{call_type}'))
        continue
    svc_type, ctor, args = m.group(1), m.group(2), m.group(3)
    # resource path from Service: fields of type *XService, nested
    fields = {}
    for sm in re.finditer(r'^type (\w+) struct \{\n(.*?)^\}', text, re.M | re.S):
        for fm in re.finditer(r'^\t(\w+)\s+\*(\w+Service)\s*$', sm.group(2), re.M):
            fields.setdefault(sm.group(1), []).append((fm.group(1), fm.group(2)))
    paths, queue = {}, [('Service', [])]
    while queue:
        t, p = queue.pop(0)
        for fname, ft in fields.get(t, []):
            if ft not in paths:
                paths[ft] = p + [fname]
                queue.append((ft, p + [fname]))
    if svc_type not in paths:
        skipped.append((row['source'], f'no path from Service to {svc_type}'))
        continue
    a = alias(d)
    imports[f'{MODULE}/{d}'] = a
    call_args, required = [], []
    pending = []
    ok = True
    for part in [x.strip() for x in args.split(',') if x.strip()]:
        bits = part.split()
        if len(bits) == 1:
            pending.append(bits[0])
            continue
        typ = bits[1]
        for argname in pending + [bits[0]]:
            if typ == 'string':
                v = json.dumps(expanded(row, argname))
                call_args.append(v)
                required.append(f'{{"path", {v}}}')
            elif typ in ('int64', 'int'):
                call_args.append('1')
                required.append('{"path", 1}')
            elif typ == '[]string':
                call_args.append('[]string{"harness"}')
                required.append('{"path", []string{"harness"}}')
            elif typ.startswith('*'):
                body_type = typ[1:]
                bm = re.search(r'^type ' + body_type + r' struct \{\n(.*?)^\}', text, re.M | re.S)
                first = re.search(r'^\t(\w+) string `json:"[^"]+"`', bm.group(1), re.M) if bm else None
                lit = f'&{a}.{body_type}{{{first.group(1)}: "harness"}}' if first else f'&{a}.{body_type}{{}}'
                call_args.append(lit)
                required.append(f'{{"root", {lit}}}' if first else f'{{"filled", {lit}}}')
            else:
                skipped.append((row['source'], f'no placeholder for argument type {typ}'))
                ok = False
        pending = []
    if not ok:
        continue
    expr = f'svc.{".".join(paths[svc_type])}.{ctor}({", ".join(call_args)})'
    dm = re.search(r'^func \(c \*' + call_type + r'\) Do\(opts \.\.\.googleapi\.CallOption\) (\S.*?) \{', text, re.M)
    do_assign = '_, err =' if dm and dm.group(1).startswith('(') else 'err ='
    entries.append(f'\t{json.dumps(row["source"])}: {{[]Arg{{{", ".join(required)}}}, func(ctx context.Context, h *http.Client) error {{\n'
                   f'\t\tsvc, err := {a}.NewService(ctx, option.WithHTTPClient(h))\n\t\tif err != nil {{\n\t\t\treturn err\n\t\t}}\n'
                   f'\t\t{do_assign} {expr}.Context(ctx).Do()\n\t\treturn err\n\t}}}},')

imp = '\n'.join(f'\t{a} "{p}"' for p, a in sorted(imports.items()))
out = f'''// Code written by scripts/gen-args.py googleapi from {MODULE} and {os.path.basename(TABLE)} (decisions.md D-IM-16);
// committed and read like hand-written code. Each entry fills every positional argument of the call's constructor
// (path parameters and the request body) with a fixed placeholder value (research R-08; decisions.md D-IM-11).

package {GOPKG}

import (
\t"context"
\t"net/http"

\t"google.golang.org/api/option"
{imp}
)

// calls maps each call-table row's SDK source to its call.
var calls = map[string]entry{{
{chr(10).join(entries)}
}}

// skipped lists the call-table rows the generator wrote no call for, with the cause (spec FR-021).
var skipped = map[string]string{{
{chr(10).join(f'{chr(9)}{json.dumps(m)}: {json.dumps(r)},' for m, r in skipped)}
}}
'''
open(OUT, 'w', encoding='utf-8').write(out)
print(f'{OUT}: {len(entries)} calls, {len(skipped)} skipped')
for m, r in skipped:
    print(f'  skipped {m}: {r}')
