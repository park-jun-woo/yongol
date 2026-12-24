//ff:func feature=external type=test control=sequence
//ff:what TestCancelOrder — 4xx 답은 502 ServiceError(upstream_error), 원인에 상태만. 출력 없는 do는 2xx 답을 쓰지 않는다
package shop

import (
	"errors"
	"strings"
	"testing"

	tangdownerrors "github.com/tangine/tangstd/go/pkg/errors"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestCancelOrder(t *testing.T) {
	fakeShop(t, 404, `{"error": "no such order"}`)
	backing := tangine.Backing{
		tangine.InSpec{Name: "order-id", Value: int64(9)},
		tangine.InSpec{Name: "base-url-env", Value: "SHOP_TEST_BASE"},
	}
	err := CancelOrder(tangine.NewContext(), backing)
	var se *tangdownerrors.ServiceError
	if !errors.As(err, &se) || se.Status != 502 || se.Code != "upstream_error" {
		t.Fatalf("err = %#v", err)
	}
	if c := se.Cause.Error(); !strings.Contains(c, "DELETE /orders/") || !strings.Contains(c, "status 404") || strings.Contains(c, "no such order") {
		t.Fatalf("cause = %v", c)
	}
	fakeShop(t, 204, ``)
	if err := CancelOrder(tangine.NewContext(), backing); err != nil {
		t.Fatal(err)
	}
}
