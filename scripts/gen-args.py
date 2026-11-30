#!/usr/bin/env python3
"""Write the argument builder (args.go) for a Stainless-generated Go SDK (decisions.md D-IM-14, D-IM-11).

For every row of a call table it writes one static entry: the service path from the client to the row's service, the
method call with its path ids as fixed strings, and a params literal that fills each field the SDK marks api:"required"
(recursively) with a fixed placeholder value: strings "harness", numbers 1, booleans true, the first declared constant
of a string enum type, the first variant of a union, a fresh reader for an upload. The output is committed and read
like hand-written code; the SDK package's args_test.go checks it.

Usage: scripts/gen-args.py <sdk-source-dir> <module-path> <calltable.json> <go-package> <out-args.go>
"""
import json
import os
import re
import sys

# Modes for SDKs that are not Stainless-generated (decisions.md D-IM-16): scripts/gen-args.py <mode> <args...> runs
# scripts/gen-args-<mode>.py with the remaining arguments.
if len(sys.argv) > 1 and sys.argv[1] in ('gitlab', 'aws', 'googleapi'):
    import runpy
    mode = sys.argv.pop(1)
    runpy.run_path(os.path.join(os.path.dirname(os.path.abspath(__file__)), f'gen-args-{mode}.py'), run_name='__main__')
    sys.exit(0)

SRC, MODULE, TABLE, GOPKG, OUT = sys.argv[1:6]
# Optional: 'pointer' when the SDK's NewClient returns *Client (cloudflare).
POINTER = len(sys.argv) > 6 and sys.argv[6] == 'pointer'

# ---------------------------------------------------------------------------------------------------------------------
# Index the SDK source: packages, imports per file, structs, string enum types and their first constant, aliases,
# methods.


class File:
    def __init__(self, path, text):
        self.path, self.text = path, text
        self.pkg = re.search(r'^package (\w+)', text, re.M).group(1)
        self.dir = os.path.dirname(os.path.relpath(path, SRC)).replace(os.sep, '/')
        self.imports = {}
        block = re.search(r'^import \((.*?)^\)', text, re.M | re.S)
        lines = block.group(1).splitlines() if block else []
        single = re.findall(r'^import ((?:\w+ )?"[^"]+")', text, re.M)
        for line in lines + single:
            m = re.match(r'\s*(\w+)?\s*"([^"]+)"', line)
            if m:
                path = m.group(2)
                self.imports[m.group(1) or path.rsplit('/', 1)[-1].split('.')[0]] = path


files = []
for root, _, names in os.walk(SRC):
    if '/internal' in root.replace(os.sep, '/') or '/examples' in root.replace(os.sep, '/'):
        continue
    for n in names:
        if n.endswith('.go') and not n.endswith('_test.go'):
            p = os.path.join(root, n)
            files.append(File(p, open(p, encoding='utf-8').read()))


def import_path(f):
    return MODULE + ('/' + f.dir if f.dir else '')


structs, enums, aliases, named, methods, maps, ifaces, impls = {}, {}, {}, {}, {}, {}, {}, {}
for f in files:
    ip = import_path(f)
    for m in re.finditer(r'^type (\w+) struct \{\n(.*?)^\}', f.text, re.M | re.S):
        structs[(ip, m.group(1))] = (f, m.group(2))
    for m in re.finditer(r'^type (\w+) = (\S+)', f.text, re.M):
        aliases[(ip, m.group(1))] = (f, m.group(2))
    for m in re.finditer(r'^type (\w+) map\[string\](\S+)$', f.text, re.M):
        maps[(ip, m.group(1))] = (f, m.group(2))
    for m in re.finditer(r'^type (\w+) (string|int64|float64|bool)$', f.text, re.M):
        named[(ip, m.group(1))] = m.group(2)
    for m in re.finditer(r'^\t(\w+)\s+(\w+)\s+= ("[^"]*"|[-\d.]+)$', f.text, re.M):
        enums.setdefault((ip, m.group(2)), m.group(1))
    for m in re.finditer(r'^func \(r \*(\w+)\) (\w+)\((.*?)\) (\(.*?\)|\S.*?) \{$', f.text, re.M):
        methods[(f.dir, m.group(1), m.group(2))] = (f, m.group(3), m.group(4))
    # union interfaces (cloudflare): type X interface { implementsX() }, implemented by func (r T) implementsX() {}
    for m in re.finditer(r'^type (\w+) interface \{\n\t(implements\w+)\(\)\n\}', f.text, re.M):
        ifaces[(ip, m.group(1))] = m.group(2)
    for m in re.finditer(r'^func \(\w+ \*?(\w+)\) (implements\w+)\(\) \{', f.text, re.M):
        impls.setdefault((ip, m.group(2)), []).append(m.group(1))

# ---------------------------------------------------------------------------------------------------------------------
# Output imports.

imports = {}  # import path -> alias


def alias(path):
    if path not in imports:
        base = path.rsplit('/', 1)[1]
        base = re.sub(r'^v\d+$', path.rsplit('/', 2)[1], base).replace('-', '').replace('.', '')
        name, n = base, 2
        while name in imports.values() or name in ('ctx', 'c', 'p', GOPKG):
            name, n = f'{base}{n}', n + 1
        imports[path] = name
    return imports[path]


def resolve(f, typ):
    """Return (import path, name) for a type name written in file f."""
    if '.' in typ:
        q, name = typ.split('.', 1)
        return f.imports.get(q, q), name
    return import_path(f), typ


def qual(path, name):
    return f'{alias(path)}.{name}'


# ---------------------------------------------------------------------------------------------------------------------
# Placeholder values.

BUILTIN = {'string': '"harness"', 'int64': '1', 'int': '1', 'float64': '1', 'int32': '1', 'float32': '1',
           'bool': 'true', 'any': '"harness"', 'interface{}': '"harness"'}


def fields(body):
    out = []
    for line in body.splitlines():
        m = re.match(r'\t(\w+)\s+(\S.*?)\s+`(.*)`\s*$', line)
        if m:
            out.append((m.group(1), m.group(2), m.group(3)))
    return out


def value(f, typ, depth=0):
    """A Go expression of type typ (written in file f) holding a fixed placeholder value."""
    if depth > 16:
        raise ValueError(f'nesting too deep at {typ}')
    if typ in BUILTIN:
        return BUILTIN[typ]
    if typ == 'io.Reader':
        return 'strings.NewReader("harness")'
    if typ == 'time.Time':
        return 'time.Unix(1700000000, 0)'
    if typ == '[]byte':
        return '[]byte("harness")'
    if typ.startswith('[]'):
        inner = typ[2:]
        return f'{gotype(f, typ)}{{{value(f, inner, depth + 1)}}}'
    if typ.startswith('*'):
        return '&' + value(f, typ[1:], depth + 1) if is_struct(f, typ[1:]) else ptr(f, typ[1:], depth)
    if typ.startswith('map[string]'):
        return f'{gotype(f, typ)}{{"harness": {value(f, typ[11:], depth + 1)}}}'
    m = re.match(r'(\w+\.)?Opt\[(.+)\]$', typ)
    if m:
        path, _ = resolve(f, (m.group(1) or '') + 'Opt')
        return f'{alias(path)}.NewOpt({gotype(f, m.group(2))}({value(f, m.group(2), depth + 1)}))'
    m = re.match(r'(\w+\.)?Field\[(.+)\]$', typ)
    if m:
        # param.Field lives in an internal package: build it with the SDK's exported F helper
        return f'{alias(MODULE)}.F[{gotype(f, m.group(2))}]({value(f, m.group(2), depth + 1)})'
    path, name = resolve(f, typ)
    key = (path, name)
    if path.endswith('/constant'):
        # a constant type has one value, given by its Default method
        return f'{qual(path, name)}("").Default()'
    if key in aliases:
        af, target = aliases[key]
        return value(af, target, depth + 1) if target in BUILTIN else value(af, target, depth + 1)
    if key in ifaces:
        types = impls.get((path, ifaces[key]), [])
        if not types:
            raise ValueError(f'no type implements {typ}')
        return value(f if path == import_path(f) else next(x for x in files if import_path(x) == path), types[0], depth + 1)
    if key in maps:
        mf, inner = maps[key]
        return f'{qual(path, name)}{{"harness": {value(mf, inner, depth + 1)}}}'
    if key in named:
        if key in enums:
            return qual(path, enums[key])
        return f'{qual(path, name)}({BUILTIN[named[key]]})'
    if key in structs:
        sf, body = structs[key]
        fl = fields(body)
        ofs = [x for x in fl if x[0].startswith('Of')]
        req = [x for x in fl if 'api:"required"' in x[2]]
        # an untagged field that MarshalJSON writes as the root object is the request body (openai
        # BetaAgentAutomationNewParams.CreateAutomationParams): left empty, the SDK sends null (decisions.md D-IM-31)
        root = re.search(r'^func \(r ' + name + r'\) MarshalJSON\(\) \(data \[\]byte, err error\) \{\n'
                         r'\treturn param\.MarshalObject\(r, r\.(\w+)\)', sf.text, re.M)
        if root:
            rt = re.search(r'^\t' + root.group(1) + r'\s+(\S+)\s*$', body, re.M)
            if rt:
                req = req + [(root.group(1), rt.group(1), '')]
        if ofs and not req:
            fname, ftyp, _ = ofs[0]
            return f'{qual(path, name)}{{{fname}: {value(sf, ftyp, depth + 1)}}}'
        if not req and fl and depth > 0:
            # a required struct whose fields are all optional: fill the first, so the value is not empty (an empty
            # struct is left out of the request by omitzero)
            fname, ftyp, _ = fl[0]
            return f'{qual(path, name)}{{{fname}: {value(sf, ftyp, depth + 1)}}}'
        names = {x[0] for x in fl}
        if depth == 0 and {'AccountID', 'ZoneID'} <= names and not {'AccountID', 'ZoneID'} & {x[0] for x in req}:
            # the SDK's own check (cloudflare): exactly one of account ID and zone ID must be set
            req = req + [x for x in fl if x[0] == 'AccountID']
        parts = [f'{fname}: {value(sf, ftyp, depth + 1)}' for fname, ftyp, _ in req]
        return f'{qual(path, name)}{{{", ".join(parts)}}}'
    raise ValueError(f'no placeholder for type {typ} ({path}.{name})')


def is_struct(f, typ):
    return resolve(f, typ) in structs


def ptr(f, typ, depth):
    helper = 'ptrTo'
    return f'{helper}({gotype(f, typ)}({value(f, typ, depth + 1)}))'


def gotype(f, typ):
    """typ written in file f, as written in the output package."""
    if typ in BUILTIN or typ in ('io.Reader', 'time.Time', '[]byte', 'error'):
        return typ
    if typ.startswith('[]'):
        return '[]' + gotype(f, typ[2:])
    if typ.startswith('*'):
        return '*' + gotype(f, typ[1:])
    if typ.startswith('map[string]'):
        return 'map[string]' + gotype(f, typ[11:])
    m = re.match(r'(\w+\.)?Opt\[(.+)\]$', typ)
    if m:
        path, _ = resolve(f, (m.group(1) or '') + 'Opt')
        return f'{alias(path)}.Opt[{gotype(f, m.group(2))}]'
    if re.match(r'(\w+\.)?Field\[', typ):
        raise ValueError(f'type {typ} is internal to the SDK')
    path, name = resolve(f, typ)
    return qual(path, name)


# ---------------------------------------------------------------------------------------------------------------------
# Service paths from the client.

client_file = next(f for f in files if f.dir == '' and re.search(r'^type Client struct', f.text, re.M))
service_fields = {}  # (import path, struct name) -> [(field, (import path, type name))]
for (ip, name), (sf, body) in structs.items():
    if name.endswith('Service') or name == 'Client':
        out = []
        for line in body.splitlines():
            m = re.match(r'\t(\w+)\s+\*?([\w.]+Service)\s*$', line)
            if m:
                out.append((m.group(1), resolve(sf, m.group(2))))
        service_fields[(ip, name)] = out

paths = {}
queue = [((MODULE, 'Client'), [])]
while queue:
    key, path = queue.pop(0)
    for fname, target in service_fields.get(key, []):
        if target not in paths:
            paths[target] = path + [fname]
            queue.append((target, path + [fname]))


def service_path(svc, src_dir):
    ip = MODULE + ('/' + src_dir if src_dir else '')
    return paths.get((ip, svc))


# ---------------------------------------------------------------------------------------------------------------------
# Entries.

table = json.load(open(TABLE, encoding='utf-8'))
entries, skipped = [], []
for row in table['rows']:
    svc, meth = row['sdk_method'].split('.')
    src_dir = os.path.dirname(row['source'].rsplit(':', 1)[0])
    if (src_dir, svc, meth) not in methods:
        skipped.append((row['sdk_method'], 'method not found in the SDK source'))
        continue
    f, args, ret = methods[(src_dir, svc, meth)]
    sp = service_path(svc, f.dir)
    if sp is None:
        skipped.append((row['sdk_method'], f'no path from the client to {svc}'))
        continue
    params = [a.strip() for a in re.split(r',\s*(?![^\[]*\])', args)]
    call_args, ptype, pfile = ['ctx'], None, f
    pending = []
    for a in params[1:]:
        parts = a.split()
        if parts[-1].startswith('...'):
            continue
        if len(parts) == 1:
            pending.append(parts[0])
            continue
        names = pending + [parts[0]]
        pending = []
        typ = parts[1]
        for n in names:
            if typ == 'string':
                call_args.append('"harness_id"')
            elif typ.lstrip('*') and resolve(f, typ.lstrip('*')) in structs and ptype is None:
                # the params value: the method's struct argument
                ptype = typ
                call_args.append('p')
            elif typ == 'io.Reader':
                call_args.append('strings.NewReader("harness")')
            else:
                # any other positional argument (number, named or alias type) takes a placeholder of its type
                call_args.append(value(f, typ))
    stream = 'Stream[' in ret
    binary = '*http.Response' in ret
    nret = len([x for x in ret.strip('()').split(',') if x.strip()])
    call = f'c.{".".join(sp)}.{meth}({", ".join(call_args)})'
    if stream:
        body = f'return drain({call})'
    elif binary:
        body = f'res, err := {call}\n\t\tif res != nil {{\n\t\t\tres.Body.Close()\n\t\t}}\n\t\treturn err'
    elif nret == 2:
        body = f'_, err := {call}\n\t\treturn err'
    elif nret == 1 and 'error' in ret:
        body = f'return {call}'
    else:
        skipped.append((row['sdk_method'], f'return shape {ret} is not handled'))
        continue
    if ptype:
        try:
            lit = value(pfile, ptype)
        except ValueError as e:
            skipped.append((row['sdk_method'], str(e)))
            continue
        gt = gotype(pfile, ptype)
        entries.append(f'\t{json.dumps(row["sdk_method"])}: with(func() {gt} {{ return {lit} }},\n'
                       f'\t\tfunc(ctx context.Context, c {{CLIENT}}, p {gt}) error {{\n\t\t{body}\n\t}}),')
    else:
        entries.append(f'\t{json.dumps(row["sdk_method"])}: noParams(func(ctx context.Context, c {{CLIENT}}) error {{\n'
                       f'\t\t{body}\n\t}}),')

CLIENT_PLACEHOLDER = '{CLIENT}'
client_type = ('*' if POINTER else '') + qual(MODULE, 'Client')
text = '\n'.join(entries).replace(CLIENT_PLACEHOLDER, client_type)
used = sorted(imports.items(), key=lambda kv: kv[0])
imp = '\n'.join(f'\t{a} "{p}"' if p.rsplit("/", 1)[1] != a else f'\t"{p}"' for p, a in used)
std = ['"context"']
if re.search(r'\bio\.Reader', text):
    std.append('"io"')
if 'strings.NewReader' in text:
    std.append('"strings"')
if 'time.Unix' in text:
    std.append('"time"')

out = f'''// Code written by scripts/gen-args.py from {MODULE} and {os.path.basename(TABLE)} (decisions.md D-IM-14); committed
// and read like hand-written code. Each entry fills every field the SDK marks api:"required" with a fixed placeholder
// value (research R-08; decisions.md D-IM-11).

package {GOPKG}

import (
\t{chr(10).join(chr(9) + s for s in std).strip()}

{imp}
)

// calls maps each call-table SDK method to its call.
var calls = map[string]entry{{
{text}
}}

// skipped lists the call-table SDK methods the generator wrote no call for, with the cause (spec FR-021).
var skipped = map[string]string{{
{chr(10).join(f'{chr(9)}{json.dumps(m)}: {json.dumps(r)},' for m, r in skipped)}
}}
'''
open(OUT, 'w', encoding='utf-8').write(out)
print(f'{OUT}: {len(entries)} calls, {len(skipped)} skipped')
for m, r in skipped:
    print(f'  skipped {m}: {r}')
