//ff:func feature=cli type=test-helper control=sequence
//ff:what trioServer.request — HTTP 요청 하나의 상태와 본문을 want("200 {…}" 꼴)와 비교한다. 본문을 적지 않으면 상태만 본다
package cli_test

import (
	"crypto/tls"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// request makes one HTTP request, over TLS when conf is not nil, and
// compares it with want: the status and, when want has one, the body.
func (s *trioServer) request(t *testing.T, conf *tls.Config, token, target, body, want string) {
	t.Helper()
	method, path, _ := strings.Cut(target, " ")
	url := "http://" + s.http + path
	if conf != nil {
		url = "https://" + s.http + path
	}
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: conf, DisableKeepAlives: true}}
	resp, err := client.Do(req)
	if err != nil {
		t.Errorf("%s: %v", target, err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	got := strconv.Itoa(resp.StatusCode)
	if strings.Contains(want, " ") {
		got += " " + strings.TrimSpace(string(b))
	}
	if got != want {
		t.Errorf("%s: got %q, want %q", target, got, want)
	}
}
