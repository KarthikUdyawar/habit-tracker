# Contributing

Thanks for looking at this. It is a small personal project, so keep changes small.

## Setup

```bash
make deps
make run
```

See `make help` for all commands.

## Before you open a PR

```bash
make check
```

This runs formatting, `go vet`, tests, and build. All must pass.

## Rules

- One focused change per PR.
- Add a failing test first, then the fix (see `docs/CLAUDE.md`).
- Update `docs/` if behavior changes.
- Do not add dependencies without discussing them in an issue first.

## Commits

Short imperative subject, e.g. `Fix archive error handling`.

## Diagram: contributing

```mermaid
flowchart LR
  branch["Branch from main"] --> check["make check passes"]
  check --> pr["Open a pull request"]
  pr --> review["Review"]
  review --> merge["Merge"]
```
