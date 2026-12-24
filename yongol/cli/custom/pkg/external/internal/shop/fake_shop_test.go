//ff:func feature=external type=test-helper control=sequence
//ff:what fakeShop — 시험용 상점 API: 받은 요청과 본문을 적어 두고 status·answer로 답한다. base-url-env가 가리킬 환경 변수를 설정한다
package shop

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// seen is one request the fake shop received, with its body.
type seen struct {
	req  *http.Request
	body string
}

// fakeShop starts an httptest server answering every request with status
// and answer (JSON), points SHOP_TEST_BASE at it and returns the requests
// it receives.
func fakeShop(t *testing.T, status int, answer string) *[]seen {
	t.Helper()
	var got []seen
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, seen{req: r, body: string(body)})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(srv.Close)
	Init(srv.Client())
	t.Cleanup(func() { Init(nil) })
	t.Setenv("SHOP_TEST_BASE", srv.URL+"/v1/")
	return &got
}
