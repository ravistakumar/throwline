# Measured

What was run, when, on what, and what has not been run yet.

Run on 2026-12-19 on macOS 27.2.1 (Apple silicon), with `make check`:

```text
lint: 190 rows in 28 files, 0 problems
replay: 190 rows, 190 passed, 0 skipped (pinned), 0 skipped (optional), 0 failed
```

CI replays the rows on every push, on GitHub's `macos-latest` and `ubuntu-latest` runners. The first
fully green run on both that also checks the demo
([run 50493336263](https://github.com/ravistakumar/throwline/actions/runs/50493336263), on commit 21c68f1)
gave:

```text
macOS: replay: 179 rows, 178 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed
Linux: replay: 99 rows, 99 passed, 0 skipped (pinned), 0 skipped (optional), 0 failed
```

On both, the demo's output matched [its transcript](../examples/demo/transcript.txt) and the
end-to-end script passed.

The latest run on `main` when this page was written ([run 50501234502](https://github.com/ravistakumar/throwline/actions/runs/50501234502),
on commit 7671687) replayed every row it has now:

```text
macOS: replay: 190 rows, 189 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed
Linux: replay: 107 rows, 107 passed, 0 skipped (pinned), 0 skipped (optional), 0 failed
```

The first run on Linux ([run 50492160004](https://github.com/ravistakumar/throwline/actions/runs/50492160004),
then 180 rows) gave:

```text
macOS: replay: 180 rows, 179 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed
Linux: FAILED: replay: 100 rows, 99 passed, 0 skipped (pinned), 0 skipped (optional), 1 failed
```

Linux replays only the rows marked for any system, since the rest are for macOS. The macOS runner
has no Docker, so `docker-no-daemon` skips there, as its pin allows. The Linux failure was
`sh-pipefail`: newer dash accepts `set -o pipefail`, so its failing example did not fail. A row
cannot yet say which version of a program it is for, so it was dropped rather than pinned.

The versions of the tools in the local macOS run are listed in
[docs/replay.md](replay.md#tool-versions-the-rows-were-proved-with).

Before release the rows were also run once against 448 real failures on macOS, each of which should
get no hint or one named hint. Rows that gave a wrong hint were narrowed or dropped until none did.
That set of failures is not in the repository yet, so this check is not repeated by CI.

`replay` runs each row's failing example and checks that it fails with the row's own text and
selects that row, runs its fixed example and checks that it exits 0 and draws no hint, and checks
that each near miss written in the row selects nothing. [docs/replay.md](replay.md) says how.
The same run checks formatting, vets the code, runs the tests (including fixtures that a broken
row must fail) and checks that the generated pages are current.

Not run yet:

- **The agent adapters** on a real install of Claude Code, Codex, Grok Build, Copilot or an Agent
  Plugins client. Their tests use payloads written from the vendors' documentation.
- **The skills' trigger tests.**
