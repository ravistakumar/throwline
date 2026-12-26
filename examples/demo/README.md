# Demo: what an agent sees when its shell command fails

![The demo in a terminal: failed commands, the one-line hints, and the Claude Code hook](../../docs/demo.gif)

From a fresh clone, this takes a few seconds once Go has its build cache:

```sh
git clone https://github.com/ravistakumar/throwline
cd throwline
make demo        # or: bash examples/demo/run.sh
```

You need Go, git and bash. The script builds throwline from the checkout (or uses the program
named in `THROWLINE`). It works in a temporary directory and deletes it at the end;
`KEEP=1 make demo` keeps it, so you can look at the files. Nothing else is touched.

The full output is in [transcript.txt](transcript.txt). CI runs the demo on Linux and macOS and
fails when its output differs from that file (`make demo-check`).

## What each step shows

**Step 1: a GNU habit on macOS (replayed).** An agent writes `sed -i 's/a/b/' config.txt` and
`date -d yesterday`, as on Linux. macOS has BSD sed and date, so both fail. throwline prints one
line for each: what to write instead, why, and the row's ID. The error texts were recorded from
macOS's own `sed` and `date` and are fed to `throwline why --os darwin`, so this step prints the
same on every system. The same sed text with `--os linux` gets no hint, because GNU sed accepts
the command.

**Step 2: a failure, run live.** The agent runs `git status` one folder above the repository.
throwline reads the real error and says to use `git -C DIR`.

**Step 3: the same failure through the Claude Code hook (live).** The script builds the payload
Claude Code sends after a failed Bash command, with the fields throwline reads, and pipes it to
`throwline hook claude`. The reply is the same hint, in `additionalContext`, which Claude Code
puts next to the failed command's output.

**Step 4: the fixed command works (live).** `git -C app status --short` lists the project's files.

**Step 5: no hint unless a row is sure (live).** A Go test fails. No row is sure what is wrong,
so `throwline why` prints nothing and exits 1, and `throwline hook claude` prints nothing and exits
0. A payload it cannot read also gets no reply and exit status 0, so a hook never breaks the agent.

Steps 2 to 5 run real commands. The demo leaves test timings out of the Go test output so that
the transcript stays the same between runs.

## Try it on a Mac

On macOS, run the step 1 commands yourself and pipe the error to throwline:

```sh
printf 'a\n' > config.txt
sed -i 's/a/b/' config.txt 2>&1 | throwline why --cmd "sed -i 's/a/b/' config.txt" --exit 1
```

## Next

- Set up the hook for your agent: [docs/agents.md](../../docs/agents.md)
- How a row is chosen, and when none is: [docs/how-it-works.md](../../docs/how-it-works.md)
- Every row, with the scripts it was tested with: [docs/hints/](../../docs/hints/README.md)
