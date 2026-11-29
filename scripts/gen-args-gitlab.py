#!/usr/bin/env python3
"""gitlab mode of scripts/gen-args.py (decisions.md D-IM-16): write calls_gen.go for gitlab.com/gitlab-org/api/client-go.

Each call-table row gets one static entry calling the service method on the client with its positional arguments
filled with fixed placeholder values (a project or group id "harness/project", numbers 1, strings "harness", an empty
options struct, a reader for uploads). The SDK's positional arguments are what it requires: it builds the request path
from them. A row whose method is an internal helper (award emoji, custom attributes, markdown uploads, time stats) is
called through the first exported method that calls it, found in the SDK source.

Usage: scripts/gen-args.py gitlab <sdk-source-dir> <module-path> <calltable.json> <go-package> <out.go>
"""
import json
import os
import re
import sys

SRC, MODULE, TABLE, GOPKG, OUT = sys.argv[1:6]

files = {}
for n in os.listdir(SRC):
    if n.endswith('.go') and not n.endswith('_test.go'):
        files[n] = open(os.path.join(SRC, n), encoding='utf-8').read()

# exported and internal functions: (receiver type or '', name) -> (file, args, returns, body)
funcs = {}
pat = re.compile(r'^func (?:\((\w+) \*?(\w+)\) )?(\w+)\((.*?)\) (\(.*?\)|\S+) \{\n(.*?)^\}', re.M | re.S)
for fname, text in files.items():
    for m in pat.finditer(text):
        funcs[(m.group(2) or '', m.group(3))] = (fname, m.group(4), m.group(5), m.group(6))

# client fields: service interface name -> client field
client = re.search(r'^type Client struct \{\n(.*?)^\}', files['gitlab.go'], re.M | re.S).group(1)
fields = {}
for m in re.finditer(r'^\t(\w+)\s+(\w+)ServiceInterface\s*$', client, re.M):
    fields[m.group(2) + 'Service'] = m.group(1)

structs, struct_bodies = set(), {}
for text in files.values():
    structs.update(re.findall(r'^type (\w+) struct', text, re.M))
    for m in re.finditer(r'^type (\w+) struct \{\n(.*?)^\}', text, re.M | re.S):
        struct_bodies[m.group(1)] = m.group(2)


def split_args(args):
    out, pending = [], []
    for a in [x.strip() for x in re.split(r',\s*(?![^\[]*\])', args) if x.strip()]:
        parts = a.split()
        if len(parts) == 1:
            pending.append(parts[0])
            continue
        for n in pending + [parts[0]]:
            out.append((n, ' '.join(parts[1:])))
        pending = []
    return out


def placeholder(name, typ):
    """(Go expression, where the request carries it) for one positional argument."""
    if typ in ('any', 'interface{}'):
        return '"harness/project"', 'path'
    if typ in ('int', 'int64', 'int32'):
        return '1', 'path'
    if typ == 'float64':
        return '1', 'path'
    if typ == 'bool':
        return 'true', 'path'
    if typ == 'string':
        return '"harness"', 'path'
    if typ == 'io.Reader':
        return 'strings.NewReader("harness")', 'root'  # an upload: the request body (multipart)
    if typ == '[]string':
        return '[]string{"harness"}', 'path'
    if typ.startswith('*') and typ[1:] in structs:
        return f'&gitlab.{typ[1:]}{{}}', ''  # options: no field required
    if typ in structs:
        # a value struct argument (gitlab CustomAttribute): its string fields form the request path and body
        body = struct_bodies.get(typ, '')
        names = re.findall(r'^\t(\w+)\s+string\b', body, re.M)
        parts = ', '.join(f'{n}: "harness"' for n in names)
        return f'gitlab.{typ}{{{parts}}}', 'path' if names else ''
    raise ValueError(f'no placeholder for argument {name} {typ}')


def caller_of(recv, name):
    """The first exported method or function that calls the internal helper recv.name."""
    call = re.compile(r'\b(?:s|\w+)\.' + name + r'\(' if recv else r'(?<![.\w])' + name + r'(?:\[[^\]]*\])?\(')
    for (r, n), (fname, args, ret, body) in sorted(funcs.items()):
        if n[0].isupper() and call.search(body) and (r in fields or r == ''):
            return r, n
    return None


table = json.load(open(TABLE, encoding='utf-8'))
entries, skipped = [], []
for row in table['rows']:
    method = row['sdk_method']
    recv, name = method.split('.') if '.' in method else ('', method)
    target = (recv, name)
    note = ''
    if name[0].islower():
        target = caller_of(recv, name)
        if target is None:
            skipped.append((row['source'], f'no exported method calls {method}'))
            continue
        note = f' // {method} through {target[0]}.{target[1]}'
    if target not in funcs or target[0] not in fields:
        skipped.append((row['source'], f'{target[0]}.{target[1]} is not a client service method'))
        continue
    fname, args, ret, body = funcs[target]
    call_args, required = [], []
    try:
        for an, at in split_args(args):
            if at.startswith('...'):
                continue
            expr, where = placeholder(an, at)
            call_args.append(expr)
            if where:
                required.append(f'{{{json.dumps(where)}, {expr}}}')
    except ValueError as e:
        skipped.append((row['source'], str(e)))
        continue
    nret = len([x for x in ret.strip('()').split(',') if x.strip()])
    lhs = ', '.join(['_'] * (nret - 1) + ['err']) if nret > 1 else 'err'
    call = f'c.{fields[target[0]]}.{target[1]}({", ".join(call_args)})'
    entries.append(f'\t{json.dumps(row["source"])}: {{[]Arg{{{", ".join(required)}}}, func(ctx context.Context, c *gitlab.Client) error {{{note}\n'
                   f'\t\t{lhs} := {call}\n\t\treturn err\n\t}}}},')

text = '\n'.join(entries)
std = ['"context"']
if 'strings.NewReader' in text:
    std.append('"strings"')
out = f'''// Code written by scripts/gen-args.py gitlab from {MODULE} and {os.path.basename(TABLE)} (decisions.md D-IM-16);
// committed and read like hand-written code. Each entry fills every positional argument the SDK requires with a fixed
// placeholder value (research R-08; decisions.md D-IM-11).

package {GOPKG}

import (
{chr(10).join(chr(9) + s for s in std)}

\tgitlab "{MODULE}"
)

// calls maps each call-table row's SDK source to its call.
var calls = map[string]entry{{
{text}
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
