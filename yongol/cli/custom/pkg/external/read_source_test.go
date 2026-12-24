//ff:func feature=external type=test control=sequence
//ff:what readSource 시험 — URL은 GET, 4xx는 본문 앞부분을 한 줄로 담은 오류, 없는 파일은 오류
package external

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadSource(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/large" {
			for range 17 {
				_, _ = io.WriteString(w, strings.Repeat("x", 1<<20))
			}
			return
		}
		if r.URL.Path == "/missing" {
			w.WriteHeader(404)
			_, _ = w.Write([]byte("not\nhere " + strings.Repeat("x", 2000)))
			return
		}
		_, _ = w.Write([]byte("openapi: 3.0.3"))
	}))
	defer srv.Close()
	if _, err := readSource(srv.URL + "/large"); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("size limit: %v", err)
	}
	if _, err := readSource(srv.URL + "/missing?key=private"); err == nil || strings.Contains(err.Error(), "private") {
		t.Fatalf("unsafe fetch error: %v", err)
	}
	if data, err := readSource(srv.URL + "/doc.yaml"); err != nil || string(data) != "openapi: 3.0.3" {
		t.Errorf("readSource = %q, %v", data, err)
	}
	_, err := readSource(srv.URL + "/missing")
	if err == nil || !strings.Contains(err.Error(), "status 404: not here x") || !strings.HasSuffix(err.Error(), "...") {
		t.Errorf("err = %v", err)
	}
	if _, err := readSource("testdata/none.yaml"); err == nil {
		t.Error("missing file: no error")
	}
}
