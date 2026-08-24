# ste — Architecture and Stakeholder Map

`ste` is a validator for ASD-STE100 Simplified Technical English. It is a Go
library with a CLI front end. The CLI is AI-native: every command emits
machine-readable output, exit codes are stable, and errors name the next
action.

## Stakeholders

| ID | Stakeholder | Need |
|----|-------------|------|
| writer | Technical writer | Find STE violations in procedural and descriptive text before review. |
| agent | AI coding/writing agent | Consume diagnostics as structured JSON; decide pass/fail from exit codes; never parse prose. |
| ci | Release engineer | Gate documentation in CI; archive findings as SARIF. |
| integrator | Downstream Go developer | Embed validation through a stable public API. |
| maintainer | ste maintainer | Extend the rule catalog without touching the engine. |

## Components

| Component | Package | Responsibility |
|-----------|---------|----------------|
| api | root `ste` | Public API: `Document`, `Validator`, `Diagnostic`, options. |
| text | `internal/text` | Split source text into sentences and words; STE-aware (abbreviations, units). |
| dictionary | `internal/dictionary` | Load and query the approved-word dictionary (user-supplied file; small embedded sample). |
| rules | `internal/rules` | Rule catalog. Each rule is a deterministic checker over a `Document`. |
| report | `internal/report` | Render diagnostics: text, JSON, SARIF. |
| cli | `cmd/ste` | Cobra CLI: `check`, `rules`, `dictionary`, `version`, `completion`. |

## Interfaces

| ID | Boundary | Contract |
|----|----------|----------|
| cli-api | cli ↔ api | Exported Go API of the root module; semver-stable. |
| dict-format | user dictionary file ↔ dictionary | JSON schema `ste-dictionary/v1`. |
| machine-output | cli ↔ agent/ci | JSON output schema + exit codes (0 clean, 1 findings, 2 error). |

## Rule catalog (MVP)

| Rule | ASD-STE100 basis | Deterministic? |
|------|------------------|----------------|
| sentence-length | Writing rules 3.x: ≤ 20 words per instruction, ≤ 25 words per descriptive sentence | yes |
| approved-words | Dictionary: use only approved words with approved meaning | yes (needs dictionary) |
| passive-voice | Writing rules: use the active voice | heuristic, warning severity |

## Dictionary licensing

The official ASD-STE100 dictionary is licensed by ASD. `ste` does NOT ship it.
Users supply their own licensed dictionary in `ste-dictionary/v1` JSON. A small
sample dictionary ships for tests and demos only.
