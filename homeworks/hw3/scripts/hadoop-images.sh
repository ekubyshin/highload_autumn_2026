#!/usr/bin/env bash
set -eu
python3 - "$1" <<'PY'
from pathlib import Path
from html import escape
import re, sys
p = Path(sys.argv[1])
for src, name in [('before-fsck.txt','replicas'),('counters.tsv','counters'),('recovery.txt','recovery')]:
    if name == 'counters' and p.name.startswith('storage-'):
        continue
    lines = (p/src).read_text().splitlines()
    if name == 'replicas':
        # Preserve block IDs, live counts and every transfer address; omit storage UUIDs.
        lines = [re.sub(r'DatanodeInfoWithStorage\[([^,]+),[^\]]+\]', r'\1', line) for line in lines if line.startswith('/') or 'Live_repl=' in line]
    elif name == 'counters':
        table = [line.split('\t') for line in lines]
        widths = [max(map(len, col)) for col in zip(*table)]
        lines = ['  '.join(v.ljust(w) for v,w in zip(row,widths)) for row in table]
    lines = [line.expandtabs(18) for line in lines]
    width = max(600, max(map(len,lines))*9+36)
    text = ''.join(f'<text x="16" y="{56+i*21}">{escape(s)}</text>' for i,s in enumerate(lines))
    (p/(name+'.svg')).write_text(f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{70+len(lines)*21}"><rect width="100%" height="100%" fill="#182238"/><g fill="#f1f5ff" font-family="monospace" font-size="14"><text x="16" y="25">{escape(p.name)} / {src}</text>{text}</g></svg>\n')
PY
