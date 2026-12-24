//ff:func feature=external type=test control=sequence
//ff:what TestListOrders — query(배열 포함)·header·API 키를 보내고, JSON 배열 답을 kebab 키·int64로 result에 쓴다
package shop

import (
	"reflect"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestListOrders(t *testing.T) {
	got := fakeShop(t, 200, `[{"order_id": 7, "total_price": 1.5}]`)
	t.Setenv("SHOP_TEST_KEY", "k-123")
	ctx := tangine.NewContext()
	err := ListOrders(ctx, tangine.Backing{
		tangine.InSpec{Name: "customer-id", Value: int64(42)},
		tangine.InSpec{Name: "status", Value: []any{"open", "paid"}},
		tangine.InSpec{Name: "x-request-id", Value: "r1"},
		tangine.InSpec{Name: "api-key-env", Value: "SHOP_TEST_KEY"},
		tangine.InSpec{Name: "base-url-env", Value: "SHOP_TEST_BASE"},
		tangine.OutSpec{Name: "result", Path: []string{"orders"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := (*got)[0].req
	if r.Method != "GET" || r.URL.Path != "/v1/orders" || r.URL.Query().Get("customer_id") != "42" ||
		!reflect.DeepEqual(r.URL.Query()["status"], []string{"open", "paid"}) {
		t.Fatalf("request %s %s", r.Method, r.URL)
	}
	if r.Header.Get("X-Request-ID") != "r1" || r.Header.Get("X-Api-Key") != "k-123" || r.Header.Get("Accept") != "application/json" {
		t.Fatalf("headers %v", r.Header)
	}
	orders, _ := ctx.Get("orders")
	want := []any{map[string]any{"order-id": int64(7), "total-price": 1.5}}
	if !reflect.DeepEqual(orders, want) {
		t.Fatalf("result = %#v", orders)
	}
}
