#!/bin/sh
# dogfood.sh — validate the project's own prose with the ste CLI.
# Extracts requirement descriptions and acceptance criteria from the proof
# specs, then checks them and the markdown docs. Exit 1 on any finding.
set -e
cd "$(dirname "$0")/.."

go build -o .proof/ste-dogfood ./cmd/ste

python3 - <<'EOF'
import pathlib, re
out = []
for p in sorted(pathlib.Path("specs").rglob("*.req.yaml")):
    for line in p.read_text().splitlines():
        m = re.match(r"\s+(description|text):\s*(.+)", line)
        if m:
            out.append(m.group(2))
    out.append("")
pathlib.Path(".proof/dogfood-specs.txt").write_text("\n".join(out) + "\n")
EOF

.proof/ste-dogfood check --sample-dictionary \
  .proof/dogfood-specs.txt README.md docs/architecture.md
