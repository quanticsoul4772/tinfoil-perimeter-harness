#!/usr/bin/env python3
"""aws mode of scripts/gen-args.py (decisions.md D-IM-16): write calls_gen.go for the aws-sdk-go-v2 service modules.

Each call-table row (module, Client.<Operation>, preset) gets one static entry calling the operation with an Input whose
members documented "This member is required." (the members the SDK's own validation requires before it sends) are
filled, recursively, with fixed placeholder values: strings "harness-<Member>-v" (distinct per member, decisions.md
D-IM-20), a bucket "example-bucket" (the bucket of the
aws_s3 preset's shipped host), numbers 1, booleans true, the first constant of an enum type, the first member of a
union, a reader for a body. Rows for the s3 preset use a path-style client on https://example.com, the s3 preset's
shipped origin; the others use the service's default endpoint.

Usage: scripts/gen-args.py aws <gomodcache> <unused> <calltable.json> <go-package> <out.go>
"""
import json
import os
import re
import sys

MODCACHE, _, TABLE, GOPKG, OUT = sys.argv[1:6]
table = json.load(open(TABLE, encoding='utf-8'))
versions = {}
for line in open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'sdkharness', 'go.mod'), encoding='utf-8'):
    m = re.match(r'\s*(github\.com/aws/aws-sdk-go-v2/service/\w+) (v\S+)', line)
    if m:
        versions[m.group(1)] = m.group(2)


def escape(path):
    return re.sub(r'[A-Z]', lambda m: '!' + m.group(0).lower(), path)


class Service:
    def __init__(self, module):
        self.module = module
        self.name = module.rsplit('/', 1)[1]
        self.dir = os.path.join(MODCACHE, escape(module) + '@' + versions[module])
        self.types_text = ''
        for n in ('types.go', 'enums.go', 'errors.go'):
            p = os.path.join(self.dir, 'types', n)
            if os.path.exists(p):
                self.types_text += open(p, encoding='utf-8').read() + '\n'
        self.structs = {m.group(1): m.group(2) for m in re.finditer(r'^type (\w+) struct \{\n(.*?)^\}', self.types_text, re.M | re.S)}
        self.enums = {}
        for m in re.finditer(r'^\t(\w+)\s+(\w+)\s+= "', self.types_text, re.M):
            self.enums.setdefault(m.group(2), m.group(1))
        self.named = set(re.findall(r'^type (\w+) string$', self.types_text, re.M))
        self.unions = {}
        for m in re.finditer(r'^type (\w+) interface \{\n\tis(\w+)\(\)\n\}', self.types_text, re.M):
            members = re.findall(r'^type (' + m.group(1) + r'Member\w+) struct', self.types_text, re.M)
            if members:
                self.unions[m.group(1)] = members
        self.uses_types = False
        self.uses_document = False


def members(body):
    """[(name, type, required)] of a struct body, from its member docs."""
    out, doc = [], []
    for line in body.splitlines():
        s = line.strip()
        if s.startswith('//'):
            doc.append(s)
            continue
        m = re.match(r'\t(\w+)\s+(\S+)\s*$', line)
        if m and m.group(1)[0].isupper():
            out.append((m.group(1), m.group(2), any('This member is required.' in d for d in doc)))
        doc = []
    return out


SCALAR = {'string': '"harness"', 'int32': '1', 'int64': '1', 'int': '1', 'float64': '1', 'float32': '1', 'bool': 'true'}
PTR = {'*string': 'aws.String("harness")', '*int32': 'aws.Int32(1)', '*int64': 'aws.Int64(1)', '*int': 'aws.Int(1)',
       '*float64': 'aws.Float64(1)', '*float32': 'aws.Float32(1)', '*bool': 'aws.Bool(true)',
       '*time.Time': 'aws.Time(time.Unix(1700000000, 0))'}


def value(svc, typ, name='', depth=0, in_types=False):
    if depth > 12:
        raise ValueError(f'nesting too deep at {typ}')
    if name == 'Bucket' and typ == '*string':
        return 'aws.String("example-bucket")'
    text = f'harness-{name or "Value"}-v'  # distinct per member, none contained in another (decisions.md D-IM-20)
    if typ == '*string':
        return f'aws.String("{text}")'
    if typ == 'string':
        return f'"{text}"'
    if typ in PTR:
        return PTR[typ]
    if typ in SCALAR:
        return SCALAR[typ]
    if typ == 'time.Time':
        return 'time.Unix(1700000000, 0)'
    if typ == '[]byte':
        return '[]byte("harness")'
    if typ == 'io.Reader':
        return f'strings.NewReader("{text}")'
    if typ == 'document.Interface':
        svc.uses_document = True
        return f'{svc.name}document.NewLazyDocument(map[string]any{{"harness": "harness"}})'
    if typ.startswith('[]'):
        return f'{gotype(svc, typ, in_types)}{{{value(svc, typ[2:], name, depth + 1, in_types)}}}'
    if typ.startswith('map[string]'):
        return f'{gotype(svc, typ, in_types)}{{"{text}": {value(svc, typ[11:], name, depth + 1, in_types)}}}'
    ptr = typ.startswith('*')
    t = typ.lstrip('*')
    if t.startswith('types.'):
        t, in_types = t[6:], True
    elif '.' in t:
        raise ValueError(f'no placeholder for {typ}')
    if not in_types:
        raise ValueError(f'no placeholder for {typ}')
    svc.uses_types = True
    q = f'{svc.name}types.{t}'
    if t in svc.unions:
        member = svc.unions[t][0]
        inner = members(svc.structs[member])
        vt = next((ty for n, ty, _ in inner if n == 'Value'), None)
        if vt is None:
            return f'&{svc.name}types.{member}{{}}'
        return f'&{svc.name}types.{member}{{Value: {value(svc, vt, "Value", depth + 1, True)}}}'
    if t in svc.named:
        return f'{svc.name}types.{svc.enums[t]}' if t in svc.enums else f'{q}("{text}")'
    if t in svc.structs:
        mems = members(svc.structs[t])
        req = [(n, ty) for n, ty, r in mems if r]
        if not req and mems:
            # a required structure with no required member of its own: fill its first member, since protocols leave
            # an empty structure out of the request
            req = [(mems[0][0], mems[0][1])]
        parts = ', '.join(f'{n}: {value(svc, ty, n, depth + 1, True)}' for n, ty in req)
        return ('&' if ptr else '') + f'{q}{{{parts}}}'
    raise ValueError(f'no placeholder for {typ}')


def gotype(svc, typ, in_types):
    if typ in SCALAR or typ in ('[]byte', 'time.Time', 'io.Reader'):
        return typ
    if typ.startswith('[]'):
        return '[]' + gotype(svc, typ[2:], in_types)
    if typ.startswith('*'):
        return '*' + gotype(svc, typ[1:], in_types)
    if typ.startswith('map[string]'):
        return 'map[string]' + gotype(svc, typ[11:], in_types)
    t = typ[6:] if typ.startswith('types.') else typ
    if typ.startswith('types.') or in_types:
        svc.uses_types = True
        return f'{svc.name}types.{t}'
    raise ValueError(f'no Go type for {typ}')


services, entries, skipped, required_total = {}, [], [], 0
for row in table['rows']:
    mod, src, preset = row['sdk_module'], row['source'].rsplit(':', 1)[0], row['preset']
    svc = services.setdefault(mod, Service(mod))
    op = row['sdk_method'].split('.')[1]
    key = f'{mod} {row["source"]} {preset}'
    path = os.path.join(svc.dir, src)
    text = open(path, encoding='utf-8').read()
    m = re.search(r'^type ' + op + r'Input struct \{\n(.*?)^\}', text, re.M | re.S)
    if not m:
        skipped.append((key, f'no {op}Input in {src}'))
        continue
    try:
        req = [(n, ty, value(svc, ty, n)) for n, ty, r in members(m.group(1)) if r]
    except ValueError as e:
        skipped.append((key, str(e)))
        continue
    required_total += len(req)
    lit = f'&{svc.name}.{op}Input{{{", ".join(f"{n}: {v}" for n, _, v in req)}}}'
    args = ', '.join(f'{{{json.dumps(n)}, {v}}}' for n, _, v in req)
    if mod.endswith('/s3') and preset == 's3':
        # path-style on the s3 preset's shipped origin; S3 Express session auth (which needs a bucket) off
        client = (f'{svc.name}.NewFromConfig(cfg, func(o *{svc.name}.Options) {{ o.BaseEndpoint = aws.String(S3PathStyleEndpoint); '
                  f'o.UsePathStyle = true; o.DisableS3ExpressSessionAuth = aws.Bool(true) }})')
    else:
        client = f'{svc.name}.NewFromConfig(cfg)'
    if re.search(r'^func \(o \*' + op + r'Output\) GetStream\(\)', text, re.M) and re.search(r'^func \(\w+ \*' + op + r'EventStream\) Send\(', text, re.M):
        # a bidirectional event stream: the request is sent while the stream is open; its send side is closed, so a
        # server that reads the request body to its end answers (decisions.md D-IM-21), and its end is waited for
        body = (f'res, err := {client}.{op}(ctx, {lit})\n\t\tif err != nil {{\n\t\t\treturn err\n\t\t}}\n'
                f'\t\tstream := res.GetStream()\n\t\tdefer stream.Close()\n\t\t_ = stream.Writer.Close()\n'
                f'\t\tfor range stream.Events() {{\n\t\t}}\n\t\treturn stream.Err()')
    else:
        body = f'_, err := {client}.{op}(ctx, {lit})\n\t\treturn err'
    entries.append(f'\t{json.dumps(key)}: {{[]Arg{{{args}}}, func(ctx context.Context, cfg aws.Config) error {{\n'
                   f'\t\t{body}\n\t}}}},')

text = '\n'.join(entries)
imports = ['\t"github.com/aws/aws-sdk-go-v2/aws"']
for mod, svc in sorted(services.items()):
    imports.append(f'\t"{mod}"')
    if svc.uses_types or f'{svc.name}types.' in text:
        imports.append(f'\t{svc.name}types "{mod}/types"')
    if svc.uses_document:
        imports.append(f'\t{svc.name}document "{mod}/document"')
std = ['"context"']
if 'strings.NewReader' in text:
    std.append('"strings"')
if 'time.Unix' in text:
    std.append('"time"')
out = f'''// Code written by scripts/gen-args.py aws from the aws-sdk-go-v2 service modules and {os.path.basename(TABLE)}
// (decisions.md D-IM-16); committed and read like hand-written code. Each entry fills every Input member the SDK
// documents as required, and its own validation enforces, with a fixed placeholder value (research R-08; decisions.md
// D-IM-11).

package {GOPKG}

import (
{chr(10).join(chr(9) + s for s in std)}

{chr(10).join(imports)}
)

// calls maps each call-table row (module, source, preset) to its call.
var calls = map[string]entry{{
{text}
}}

// skipped lists the call-table rows the generator wrote no call for, with the cause (spec FR-021).
var skipped = map[string]string{{
{chr(10).join(f'{chr(9)}{json.dumps(m)}: {json.dumps(r)},' for m, r in skipped)}
}}
'''
open(OUT, 'w', encoding='utf-8').write(out)
print(f'{OUT}: {len(entries)} calls, {len(skipped)} skipped, {required_total} required members filled')
for m, r in skipped[:40]:
    print(f'  skipped {m}: {r}')
