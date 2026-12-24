//ff:func feature=style type=test control=sequence
//ff:what runCLI 시험 — -i/-o 인자·작업 폴더·NODE_PATH를 넘기고, 실패 출력·종료 오류, 제한 시간 초과(죽은 실행의 오류 원문을 붙이되 ExitError로 풀리지 않음), 없는 실행 파일을 돌려준다
package style

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunCLI(t *testing.T) {
	dir := t.TempDir()
	echo := filepath.Join(t.TempDir(), "node_modules", ".bin", "tailwindcss")
	if err := os.MkdirAll(filepath.Dir(echo), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(echo, []byte("#!/bin/sh\nprintf '%s|' \"$@\" \"$PWD\" \"$NODE_PATH\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(Tailwind{CLI: echo}, "in.css", dir)
	want := "-i|in.css|-o|" + filepath.Join(dir, "tailwind-out.css") + "|" + dir + "|" + filepath.Dir(filepath.Dir(echo)) + "|"
	if err != nil || string(out) != want {
		t.Errorf("default node path: %q, %v; want %q", out, err, want)
	}
	out, err = runCLI(Tailwind{CLI: echo, NodePath: "/given/node_modules", Timeout: time.Minute}, "in.css", dir)
	if err != nil || !strings.HasSuffix(string(out), "|/given/node_modules|") {
		t.Errorf("given node path: %q, %v", out, err)
	}
	fail := bdFakeCLI(t, "fail 'Cannot apply unknown utility class `bg-nosuch`'")
	out, err = runCLI(Tailwind{CLI: fail}, "in.css", dir)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || cliMessage(out) != "Cannot apply unknown utility class `bg-nosuch`" {
		t.Errorf("failing CLI: %q, %v", out, err)
	}
	slow := bdFakeCLI(t, "exec sleep 10")
	start := time.Now()
	_, err = runCLI(Tailwind{CLI: slow, Timeout: 100 * time.Millisecond}, "in.css", dir)
	if err == nil || err.Error() != "timed out after 100ms: signal: killed" || errors.As(err, &exit) || time.Since(start) > 5*time.Second {
		t.Errorf("slow CLI: %v after %s", err, time.Since(start))
	}
	_, err = runCLI(Tailwind{CLI: filepath.Join(dir, "missing")}, "in.css", dir)
	if err == nil || errors.As(err, &exit) {
		t.Errorf("missing CLI: %v", err)
	}
}
