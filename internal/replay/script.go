package replay

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/ravistakumar/throwline/internal/match"
)

// Env returns the whole environment of a replay script whose root folder is root: PATH from this
// process; HOME and TMPDIR set to root's home/ and tmp/ folders; fixed values that make tools print
// plain, untranslated text; and RUSTUP_HOME and CARGO_HOME, so that rustup's cargo and rustc
// proxies still find a toolchain (see rustEnv).
func Env(root string) []string {
	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + filepath.Join(root, "home"),
		"LC_ALL=C",
		"LANG=C",
		"TERM=dumb",
		"NO_COLOR=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"TMPDIR=" + filepath.Join(root, "tmp"),
	}
	return append(env, rustEnv()...)
}

// rustEnv passes RUSTUP_HOME and CARGO_HOME on when they are set; otherwise it points them at the
// real home's .rustup and .cargo folders when those exist. Without them the rustup proxies stop at
// once, because the script's HOME is empty.
func rustEnv() []string {
	home, _ := os.UserHomeDir()
	var env []string
	for _, v := range []struct{ name, dir string }{{"RUSTUP_HOME", ".rustup"}, {"CARGO_HOME", ".cargo"}} {
		if val := os.Getenv(v.name); val != "" {
			env = append(env, v.name+"="+val)
			continue
		}
		if home == "" {
			continue
		}
		if info, err := os.Stat(filepath.Join(home, v.dir)); err == nil && info.IsDir() {
			env = append(env, v.name+"="+filepath.Join(home, v.dir))
		}
	}
	return env
}

// outcome is what one script run gave.
type outcome struct {
	output   string // stdout and stderr together, cut as the matcher cuts it
	exit     int    // -1 when the shell was killed by a signal
	timedOut bool
	err      error // set when the script could not be run at all
}

// runScript writes script to a file and runs it as "shell FILE" in a fresh root folder that holds
// three empty folders: work/ (the working folder), home/ (HOME) and tmp/ (TMPDIR). The file sits in
// the root, outside work/. The root is made under parent (the system temp folder when parent is "")
// and removed afterwards.
func runScript(ctx context.Context, parent, shell, script string, limit time.Duration) outcome {
	root, err := os.MkdirTemp(parent, "throwline-replay-")
	if err != nil {
		return outcome{err: err}
	}
	defer removeAll(root)
	work := filepath.Join(root, "work")
	for _, dir := range []string{work, filepath.Join(root, "home"), filepath.Join(root, "tmp")} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			return outcome{err: err}
		}
	}
	file := filepath.Join(root, "script")
	if err := os.WriteFile(file, []byte(script+"\n"), 0o600); err != nil {
		return outcome{err: err}
	}

	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, file)
	cmd.Dir = work
	cmd.Env = Env(root)
	var out capture
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.WaitDelay = time.Second
	ownProcessGroup(cmd)
	err = cmd.Run()
	killProcessGroup(cmd)

	res := outcome{output: out.String()}
	if cmd.ProcessState == nil {
		res.err = err // the shell did not start
		return res
	}
	res.exit = cmd.ProcessState.ExitCode()
	res.timedOut = ctx.Err() == context.DeadlineExceeded && !cmd.ProcessState.Exited()
	return res
}

// removeAll removes dir even when a script took away the permissions of folders inside it.
func removeAll(dir string) {
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(path, 0o700)
		}
		return nil
	})
	_ = os.RemoveAll(dir)
}

// capture keeps the part of a script's output that the matcher reads: all of it up to 64 KiB,
// else the first and last 32 KiB with a newline between, exactly as match.Cut does.
type capture struct {
	head  []byte
	tail  []byte
	total int
}

func (c *capture) Write(p []byte) (int, error) {
	n := len(p)
	c.total += n
	if room := match.HalfWindow - len(c.head); room > 0 {
		k := min(room, len(p))
		c.head = append(c.head, p[:k]...)
		p = p[k:]
	}
	c.tail = append(c.tail, p...)
	if len(c.tail) > 2*match.HalfWindow {
		c.tail = append([]byte(nil), c.tail[len(c.tail)-match.HalfWindow:]...)
	}
	return n, nil
}

func (c *capture) String() string {
	if c.total <= 2*match.HalfWindow {
		return string(c.head) + string(c.tail)
	}
	return string(c.head) + "\n" + string(c.tail[len(c.tail)-match.HalfWindow:])
}
