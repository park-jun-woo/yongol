//ff:func feature=style type=util control=sequence
//ff:what runCLI — Tailwind CLI를 시트 사본 하나에 제한 시간 안에서 돌리고 출력(stdout+stderr)을 돌려준다. 시간 초과는 죽은 실행의 오류 원문을 붙인다
package style

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// runCLI builds input with the Tailwind CLI in dir. The output CSS goes to
// a file in dir and is not used: only success and the error matter.
func runCLI(tw Tailwind, input, dir string) ([]byte, error) {
	timeout := tw.Timeout
	if timeout == 0 {
		timeout = time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, tw.CLI, "-i", input, "-o", filepath.Join(dir, "tailwind-out.css"))
	cmd.Dir = dir
	cmd.WaitDelay = time.Second // a wrapper script's child must not hold the pipes past the timeout
	cmd.Env = append(os.Environ(), "NODE_PATH="+nodePath(tw))
	out, err := cmd.CombinedOutput()
	// A run that failed past the deadline was cut short: say so, keeping the
	// error of the killed run (signal: killed, I/O wait) as text. %v, not %w:
	// the killed run's *exec.ExitError must not read as the CLI rejecting the
	// sheet, which buildSheet tells apart with errors.As. A run that exited 0
	// is a success even if the deadline passed as it ended.
	if err != nil && ctx.Err() != nil {
		return out, fmt.Errorf("timed out after %s: %v", timeout, err)
	}
	return out, err
}
