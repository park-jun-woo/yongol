//ff:func feature=external type=test control=sequence
//ff:what TestCreateOrder — 입력을 원래 속성 이름의 JSON 본문으로 보내고(빠진 선택 입력은 뺀다), int64 입력도 number로 받는다
package shop

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestCreateOrder(t *testing.T) {
	got := fakeShop(t, 201, `{"id": 9}`)
	ctx := tangine.NewContext()
	err := CreateOrder(ctx, tangine.Backing{
		tangine.InSpec{Name: "customer-id", Value: int64(42)},
		tangine.InSpec{Name: "items", Value: []any{map[string]any{"sku": "a"}}},
		tangine.InSpec{Name: "price", Value: int64(3)},
		tangine.InSpec{Name: "base-url-env", Value: "SHOP_TEST_BASE"},
		tangine.OutSpec{Name: "result", Path: []string{"order"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := (*got)[0]
	if s.req.Method != "POST" || s.req.URL.Path != "/v1/orders" || s.req.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("request %s %s %v", s.req.Method, s.req.URL, s.req.Header)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(s.body), &body); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"customerId": 42.0, "items": []any{map[string]any{"sku": "a"}}, "price": 3.0}
	if !reflect.DeepEqual(body, want) {
		t.Fatalf("body = %s", s.body)
	}
	if order, _ := ctx.Get("order"); !reflect.DeepEqual(order, map[string]any{"id": int64(9)}) {
		t.Fatalf("result = %#v", order)
	}
}
