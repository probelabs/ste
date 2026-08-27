# ste: architecture and stakeholder map

`ste` validates text against ASD-STE100 Simplified Technical English. It is a
Go library and a CLI. The CLI is AI-native. Each command can emit JSON. The
exit codes are stable. Error messages name the next action.

## Stakeholders

| ID | Stakeholder | Need |
|----|-------------|------|
| writer | Technical writer | Find STE violations before review. |
| agent | AI agent | Read diagnostics as JSON. Decide from exit codes. Never parse prose. |
| ci | Release engineer | Gate documentation in CI. Archive findings as SARIF. |
| integrator | Go developer | Embed validation through a stable public API. |
| maintainer | ste maintainer | Extend the rule catalog without engine changes. |

## Components

| Component | Package | Responsibility |
|-----------|---------|----------------|
| api | root `ste` | Public API: Document, Validator, Diagnostic, Env, Options. |
| text | `internal/text` | Split text into sentences and words with positions. |
| markup | `internal/markup` | Remove markdown syntax. Mark list items as steps. |
| dictionary | `internal/dictionary` | Load and query the approved-word dictionary. |
| config | `internal/config` | Load ste.yaml: technical names, limits, rule toggles. |
| rules | `internal/rules` | The rule catalog. Each rule is one checker. |
| report | `internal/report` | Render diagnostics: text, JSON, SARIF. |
| cli | `cmd/ste` | The command line front end. |

## Interfaces

| ID | Boundary | Contract |
|----|----------|----------|
| cli-api | cli and api | Exported Go API of the root module. Semver-stable. |
| dict-format | dictionary file and loader | JSON schema ste-dictionary/v1. |
| machine-output | cli and agent or ci | JSON output schema and exit codes. |

## Rule catalog

Run `ste rules` for the live catalog. Rules that decide from the dictionary
emit errors. Rules that use a heuristic emit warnings.

## Dictionary data

An ASD-STE100 Issue 9 dictionary ships with the CLI and needs no flag.
`THIRD_PARTY_NOTICES.md` names the source and the terms for the data. Users
can supply a dictionary file in the ste-dictionary/v1 format. A sample
dictionary ships for demos and tests. It holds common approved words. It is
not the Issue 9 dictionary.
