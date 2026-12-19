## What and why

<!-- What this changes and the problem it solves. Link the issue if there is one. -->

## How it was checked

<!-- For a row: the system and tool version you replayed it on, and the near misses you tried.
     For code: the test that fails without this change. -->

## Checklist

- [ ] `make check` passes. Its last replay line: <!-- paste it -->
- [ ] For a row: the `seen` text was copied from a real run; `works` was not weakened; `make gen` was run.
- [ ] For a row: I broke it on purpose (a wrong `seen`, a failing `works`) and replay refused it.
- [ ] For a change to a command's output or exit status: `sh scripts/e2e.sh` passes.
- [ ] No new module: standard library only, and no `go.sum`.
- [ ] Docs and `CHANGELOG.md` say what changed.
- [ ] A person has read and run everything here. Commits have subjects like `area: lower-case sentence` and carry no assistant attribution lines.
