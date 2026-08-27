# ste: the ASD-STE100 validator

`ste` validates text against ASD-STE100 Simplified Technical English. It is a
Go library and a CLI. The CLI is AI-native. Each command can emit JSON. The
exit codes are stable. Error messages name the next action.

> An ASD-STE100 Issue 9 dictionary ships with the CLI and needs no flag.
> `THIRD_PARTY_NOTICES.md` names the source and the terms for the data. Supply your own file with `--dictionary` or `STE_DICTIONARY`. Use
> `--no-dictionary` to turn the dictionary rules off. A sample dictionary
> stays for demos and tests: `--sample-dictionary`.

## Install

```sh
go install github.com/probelabs/ste/cmd/ste@latest
```

## Use

```sh
ste check manual.md                          # pretty output with source lines
ste check --format json docs/*.md            # ste-diagnostics/v1 JSON
ste check --format sarif docs/*.md           # SARIF 2.1.0 for code scanning
ste check --format text docs/*.md            # one line for each finding
cat procedure.txt | ste check -              # read from stdin
ste rules                                    # list the rule catalog
ste dictionary inspect my-dictionary.json    # validate a dictionary file
```

Exit codes: `0` no findings, `1` findings, `2` execution error. Errors on
stderr carry a `hint:` line. The hint names the next action.

When a rule knows an approved alternative, the finding names it. The `pretty`
format shows it below the source line. The JSON output carries it as
`suggestion`.

The CLI parses markdown files as markdown. The parser ignores code fences,
inline code, comments, and tables. List items count as procedure steps. Use `--plain` or
`--markdown` to override detection.

## Project config

The CLI reads `ste.yaml` from the working directory upward. Use `--config` to
give a path or `--no-config` to disable discovery.

```yaml
technical_names: [ReqProof, SARIF]
limits:
  instruction_words: 20
  descriptive_words: 25
rules:
  disable: [passive-voice]
  severity:
    noun-cluster: info
```

## Rules

Run `ste rules` for the live catalog. Each rule names its ASD-STE100 section.
Rules that decide from the dictionary emit errors. Rules that use a heuristic
emit warnings.

## Library

```go
dict, _ := ste.FullDictionary() // embedded Issue 9 dictionary
env := &ste.Env{Dict: dict, Opts: ste.DefaultOptions()}
v := ste.NewValidator(env, rules.Catalog()...)
diags := v.Validate(ste.ParseMarkdown("Remove the valve."))
```

`ste.LoadDictionary(path)` reads a `ste-dictionary/v1` file.

## Two forms of one spec

The project holds the same spec in two forms: the Go source in `ste.go`,
`cmd/ste/`, and `internal/`, and a `Node.js` form in `node/`. Both give the
same rule catalog, the same message text, the same exit code set, and the
same output format set.

The `node/` form is a [ReqProof](https://github.com/probelabs/reqproof)
`Mirror`. Eight `Mirror` files in `proof/mirrors/` link each Go
component to its `node/` `target`. Each `Mirror` keeps the full `verification ledger`
of the source: the `Implements:` and `Verifies:` annotation text, the
`MC/DC` `witness` rows, and the `obligation evidence`.
`proof mirror status` is the `parity` report for each
`Mirror`, and `proof audit --check mirror_complete` stops a `target` that
`drops` a `cell` the source holds.

```sh
node node/bin/ste.js check manual.md     # the Node.js CLI
node --test node/test/*.test.js          # the Node.js test suite
proof mirror status                      # parity view, all mirrors
```

The `node/` directory has no `dependencies`. It needs `Node.js` version `18` or
more. The embedded dictionary ships as data in `node/data/`.

## Dictionary format (`ste-dictionary/v1`)

```json
{
  "schema": "ste-dictionary/v1",
  "entries": [
    {"word": "use", "part_of_speech": "verb", "approved": true,
     "forms": ["uses", "used"]},
    {"word": "utilize", "part_of_speech": "verb", "approved": false,
     "alternatives": ["use"]}
  ]
}
```

## Development

Requirements and verification use [ReqProof](https://github.com/probelabs/reqproof).
The specs live in `specs/`. The code carries `Implements:` and `Verifies:`
annotations. `proof audit` is the project health gate: 209 checks, zero
errors, zero warnings. The tests check the parser, the rules, and the output
formats.

```sh
go test ./...
node --test node/test/*.test.js
proof validate
proof status
proof mirror status
./scripts/dogfood.sh   # the tool checks its own docs and specs
```
## License

MIT. ASD-STE100 is a specification of ASD. This project has no affiliation
with ASD.
