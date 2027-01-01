//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioDoor — 프로젝트가 접속을 판정하는 서버: 같은 실행 파일이 wss+인증서와 루프백 ws+토큰으로 뜨고, 거절은 101 없이 그 상태로 끝나며, 새 접속이 옛 접속을 닫는다. TLS 없는 문은 루프백과 OnUpgrade가 있어야 열리고 WARN을 남긴다. 웹소켓이 될 수 없는 요청은 OnUpgrade 앞에서 426이다
package cli_test

import (
	"bytes"
	"crypto/tls"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestTrioDoor(t *testing.T) {
	pki := newTrioPKI(t)
	s := startTrio(t, "own door", "./cmd/hub", []string{"serve"}, pki.env)
	enter := func(addr string, conf *tls.Config, token, refused string) {
		t.Helper()
		if p, status, err := trioDial(t, addr, conf, refused); p != nil || status != 401 {
			t.Errorf("a client OnUpgrade refuses: status %d, %v", status, err)
		}
		old, _ := trioJoin(t, addr, conf, token, "office")
		p, _ := trioJoin(t, addr, conf, token, "office")
		if reason := old.closed(t, 4000); reason != "Replaced" {
			t.Errorf("the old connection: %q", reason)
		}
		p.ask(t, `[1]`, `{"type":"rejected","status":400,"code":"malformed","message":"Not a JSON object"}`)
		p.ask(t, `{"type":"greet","name":"kim"}`, `{"type":"greeted","hello":"kim"}`)
	}
	enter(s.ws, pki.good, "", "office")
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: pki.good}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for path, want := range map[string]int{"/ws": 426, "/ws/": 404} {
		req, _ := http.NewRequest("GET", "https://"+s.ws+path, nil)
		req.Header.Set("Origin", "https://"+s.ws)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("%s with an origin: %d, want %d", path, res.StatusCode, want)
		}
	}
	client.CloseIdleConnections()

	start := func(env ...string) *exec.Cmd {
		cmd := exec.Command(s.binary, "serve")
		cmd.Env = append(append(os.Environ(), "JWT_SECRET="+s.secret), env...)
		return cmd
	}
	// The same binary without TLS, and without the files of the certificates.
	addr := freeAddress(t)
	plain := start("DOOR_URL=ws://"+addr, "BACKEND_HTTP_PORT="+strings.TrimPrefix(s.http, "127.0.0.1:"))
	var log bytes.Buffer
	plain.Stdout, plain.Stderr = &log, &log
	if err := plain.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		plain.Process.Kill()
		plain.Wait()
		if !strings.Contains(log.String(), `"level":"WARN","event":"ws"`) || !strings.Contains(log.String(), `"reason":"plaintext"`) {
			t.Errorf("no warning that only OnUpgrade decides:\n%s", log.String())
		}
	}()
	awaitListener(t, addr)
	enter(addr, nil, "office", "stranger")
	enter(addr, nil, "office", "")

	for rawReason, env := range map[string][]string{
		"loopback":     {"DOOR_URL=ws://0.0.0.0:1"},
		"no OnUpgrade": {"DOOR_URL=ws://127.0.0.1:1", "DOOR_OPEN=1"},
	} {
		if out, err := start(env...).CombinedOutput(); err == nil || !bytes.Contains(out, []byte(`"reason":"startup_failed"`)) || bytes.Contains(out, []byte(rawReason)) {
			t.Errorf("%v: %v\n%s", env, err, out)
		}
	}
}
