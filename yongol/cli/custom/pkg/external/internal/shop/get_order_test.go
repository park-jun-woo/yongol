//ff:func feature=external type=test control=sequence
//ff:what TestGetOrder — 경로 매개변수를 채우고 bearer 토큰을 보낸다. 빈 비밀 환경 변수는 보내기 전에 오류
package shop

import (
	"context"
	"errors"
	tangdownerrors "github.com/tangine/tangstd/go/pkg/errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestGetOrder(t *testing.T) {
	got := fakeShop(t, 200, `{"id": 9}`)
	t.Setenv("SHOP_TEST_TOKEN", "tok")
	backing := tangine.Backing{
		tangine.InSpec{Name: "order-id", Value: int64(9)},
		tangine.InSpec{Name: "bearer-auth-env", Value: "SHOP_TEST_TOKEN"},
		tangine.InSpec{Name: "base-url-env", Value: "SHOP_TEST_BASE"},
	}
	if err := GetOrder(tangine.NewContext(), backing); err != nil {
		t.Fatal(err)
	}
	r := (*got)[0].req
	if r.URL.Path != "/v1/orders/9" || r.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("request %s %v", r.URL, r.Header)
	}
	t.Setenv("SHOP_TEST_TOKEN", "")
	err := GetOrder(tangine.NewContext(), backing)
	if err == nil || !strings.Contains(err.Error(), `"SHOP_TEST_TOKEN" is empty`) || len(*got) != 1 {
		t.Fatalf("err = %v, requests %d", err, len(*got))
	}
}

func TestCredentialTransport(t *testing.T) {
	t.Setenv("TEST_TOKEN", "private")
	r := request{header: http.Header{}, query: url.Values{}, path: "/x"}
	if err := r.credential(param{in: "apikey-query", key: "token"}, "TEST_TOKEN"); err != nil {
		t.Fatal(err)
	}
	op := operation{name: "Read", method: "GET", path: "/x"}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "http://127.0.0.1:1/", 302)
	}))
	defer srv.Close()
	Init(srv.Client())
	defer Init(nil)
	if _, err := r.send(context.Background(), op, "http://127.0.0.1:1"); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatal(err)
	}
	_, err := r.send(context.Background(), op, srv.URL)
	var se *tangdownerrors.ServiceError
	if !errors.As(err, &se) || !strings.Contains(se.Cause.Error(), "status 302") {
		t.Fatalf("redirect %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = r.send(ctx, op, srv.URL)
	if !errors.As(err, &se) || strings.Contains(se.Cause.Error(), "private") {
		t.Errorf("unexpected error: %v", err)
	}
}
