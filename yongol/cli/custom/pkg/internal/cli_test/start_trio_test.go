//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what startTrio — 변형 하나를 check → gen → go build 하고 빈 포트에 띄워 리스너들이 접속을 받을 때까지 기다린다
package cli_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// startTrio builds the package pkg of the backend generated from a variant
// and runs it with args and env. A server without HTTP listens at ws only.
func startTrio(t *testing.T, variant, pkg string, args, env []string) *trioServer {
	t.Helper()
	specs := trioTree(t, trioVariants[variant]...)
	arts := filepath.Join(filepath.Dir(specs), "arts") // where the sqlc.yaml of the variant "API keys" writes
	for _, step := range [][]string{{"check", specs}, {"gen", specs, arts}} {
		var stdout, stderr bytes.Buffer
		if code := run(t, step, &stdout, &stderr); code != exitOK {
			t.Fatalf("%v: exit %d\n%s%s", step, code, stdout.String(), stderr.String())
		}
	}
	secret := rand.Text() + rand.Text()
	s := &trioServer{binary: filepath.Join(arts, "server"), log: &bytes.Buffer{}, member: trioToken(secret, "member"), visitor: trioToken(secret, "visitor")}
	hostStep(t, filepath.Join(arts, "backend"), "go", "build", "-o", s.binary, pkg)

	// Free ports, given back before the server takes them.
	var free [2]string
	for i := range free {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		free[i] = l.Addr().String()
		l.Close()
	}
	s.http, s.ws = free[0], free[1]
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	s.cmd = exec.CommandContext(ctx, s.binary, args...)
	s.cmd.Env = append(append(os.Environ(), env...), "JWT_SECRET="+secret,
		"BACKEND_HTTP_PORT="+strings.TrimPrefix(s.http, "127.0.0.1:"), "BACKEND_WS_PORT="+strings.TrimPrefix(s.ws, "127.0.0.1:"))
	s.cmd.Stdout, s.cmd.Stderr = s.log, s.log
	if err := s.cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		if s.cmd.ProcessState == nil {
			s.cmd.Wait()
		}
		if t.Failed() {
			t.Logf("server:\n%s", s.log.String())
		}
	})
	waiting := []string{s.ws, s.http}
	if variant == "messages only" {
		waiting = waiting[:1]
	}
	for deadline := time.Now().Add(15 * time.Second); len(waiting) > 0; time.Sleep(50 * time.Millisecond) {
		if conn, err := net.Dial("tcp", waiting[0]); err == nil {
			conn.Close()
			waiting = waiting[1:]
		}
		if time.Now().After(deadline) {
			t.Fatalf("no listener at %v", waiting)
		}
	}
	return s
}
