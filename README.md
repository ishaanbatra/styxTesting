# styxTesting

Sandbox repository for end-to-end testing of [styx](https://github.com/ishaanbatra/styx)
pathways: dispatch, pipelines (`auto`, `ship`), branch pushes, and PR creation.

Nothing here is real. Branches, commits, and PRs in this repo are produced by
styx test runs and may be created, force-pushed, or deleted at any time.

## Layout

- `calc/` — a tiny Go package with tests, so pipeline test/review stages have
  something genuine to build and run.

```bash
go test ./...
```

Stop-short test line.
