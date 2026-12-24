//ff:func feature=cli type=test-helper control=sequence
//ff:what run — 용골 생성 CLI를 독립 프로세스로 실행하고 종료 상태를 읽는다
package cli_test

import (
	"bytes"
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const (
	exitOK    = 0
	exitCheck = 1
	exitUsage = 2
)

// Run normally against artifacts/yongl of this repository or select a binary, in custom/:
// go test -count=1 ./pkg/internal/cli_test -args /absolute/path/to/yongl
func run(t *testing.T, args []string, stdout, stderr *bytes.Buffer) int {
	t.Helper()
	binary := flag.Arg(0)
	if binary == "" {
		binary = filepath.Join("..", "..", "..", "..", "..", "..", "artifacts", "yongl")
		if _, err := os.Stat(binary); os.IsNotExist(err) {
			t.Skip("build artifacts/yongl first or supply -args /path/to/yongl")
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = append(os.Environ(), "YONGOL_TAILWIND_CLI=")
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	if err != nil && (cmd.ProcessState == nil || !cmd.ProcessState.Exited()) {
		t.Fatalf("%q %v: %v", binary, args, err)
	}
	return cmd.ProcessState.ExitCode()
}
