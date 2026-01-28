# clane — TODO (agent template)

## Context
- Date: 2026-01-28
- Goal: MVP implementation per docs/prd.md
- Owner: AI agent (Codex)

## Assumptions
- Agent session dirs are read-only.
- SQLite DB lives under `~/.clane/clane.db` unless overridden later.

## Dependencies
- None currently identified.

## Blockers
- None.

## Task board
Legend: [ ] pending, [x] done

| ID | Status | Task | Depends on | Blockers | Notes |
| --- | --- | --- | --- | --- | --- |
| T1 | [x] | Initialize Go module + add discovery utilities (fingerprint + last non-empty JSONL line) with unit tests. | - | - | Enables discoverers + metrics. |
| T2 | [x] | Implement Codex discoverer (scan `~/.codex/sessions`, find JSONL, build session metadata). | T1 | - | Use tail helper, fingerprint. |
| T3 | [x] | Implement Claude discoverer (scan `~/.claude/projects/*/sessions`). | T1 | - | Use tail helper, fingerprint. |
| T4 | [x] | Add SQLite store (schema, migrations, CRUD). | T1 | - | Cache only, no transcripts. |
| T5 | [x] | CLI/TUI bootstrap (Bubble Tea, keybindings, panels). | T2,T3,T4 | - | Minimal main dashboard. |
| T6 | [x] | Workload metrics computation + cache invalidation. | T1,T4 | - | Parse JSONL heuristically. |

## Definition of done
- [x] Tests run and passing.
- [x] docs/todo.md updated with status.
- [x] Changes committed with clear message.

## Reuse notes
- Replace the Context section per new request.
- Append new tasks to Task board with unique IDs.
- Keep Dependencies/Blockers current and move completed items to [x].
