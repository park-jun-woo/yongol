//ff:func feature=external type=test control=sequence
//ff:what TestInputs — 필수 입력이 없거나 종류가 틀리면 요청을 보내지 않고 오류, 기본 주소는 문서의 첫 server
package shop

import (
	"strings"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestInputs(t *testing.T) {
	got := fakeShop(t, 200, `[]`)
	base := tangine.InSpec{Name: "base-url-env", Value: "SHOP_TEST_BASE"}
	if err := ListOrders(tangine.NewContext(), tangine.Backing{base}); err == nil || !strings.Contains(err.Error(), "customer-id") {
		t.Fatalf("missing input: err = %v", err)
	}
	wrong := tangine.Backing{tangine.InSpec{Name: "customer-id", Value: "42"}, base}
	if err := ListOrders(tangine.NewContext(), wrong); err == nil || !strings.Contains(err.Error(), "want integer, got string") {
		t.Fatalf("wrong kind: err = %v", err)
	}
	if len(*got) != 0 {
		t.Fatalf("%d requests sent", len(*got))
	}
	if defaultBaseURL != "https://api.shop.example.com/v1" {
		t.Fatalf("defaultBaseURL = %q", defaultBaseURL)
	}
}
