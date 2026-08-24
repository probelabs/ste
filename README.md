# ste — ASD-STE100 validator

`ste` validates text against ASD-STE100 Simplified Technical English. It is a
Go library with a CLI front end. The CLI is AI-native: every command emits
machine-readable output, exit codes are stable, and errors name the next
action.

> The official ASD-STE100 dictionary is licensed by ASD and is **not** shipped.
> Supply your own licensed dictionary as a `ste-dictionary/v1` JSON file with
> `--dictionary` or `STE_DICTIONARY`. A small sample dictionary ships for demos
> and tests (`--sample-dictionary`).

## Install

```sh
go install github.com/probelabs/ste/cmd/ste@latest
```

## Use

```sh
ste check manual.md                          # human-readable findings
ste check --format json docs/*.md            # ste-diagnostics/v1 JSON
ste check --format sarif docs/*.md           # SARIF 2.1.0 for code scanning
cat procedure.txt | ste check -              # read from stdin
ste rules                                    # list the rule catalog
ste dictionary inspect my-dictionary.json    # validate a dictionary file
```

Exit codes: `0` no findings, `1` findings, `2` execution error. Errors on
stderr carry a `hint:` line that names the next action.

## Rules (MVP)

| Rule | Check |
|------|-------|
| `sentence-length` | ≤ 20 words per instruction, ≤ 25 per descriptive sentence |
| `approved-words` | only dictionary-approved words (unapproved = error, unknown = warning) |
| `passive-voice` | be-verb + `-ed` heuristic, warning severity |

## Library

```go
dict, _ := ste.LoadDictionary("ste.json")     // or ste.SampleDictionary()
v := ste.NewValidator(dict, rules.Catalog()...)
diags := v.Validate(ste.Parse("Remove the valve."))
```

## Dictionary format (`ste-dictionary/v1`)

```json
{
  "schema": "ste-dictionary/v1",
  "entries": [
    {"word": "use", "part_of_speech": "verb", "approved": true},
    {"word": "utilize", "part_of_speech": "verb", "approved": false,
     "alternatives": ["use"]}
  ]
}
```

## Development

Requirements and verification are managed with
[ReqProof](https://github.com/probelabs/reqproof) (`proof` CLI): four-layer
specs live in `specs/`, code carries `Implements:`/`Verifies:` annotations, and
`proof audit` is the project health gate.

```sh
go test ./...
proof validate
proof status
```

## License

MIT. ASD-STE100 is a specification of ASD; this project is not affiliated with
or endorsed by ASD.
