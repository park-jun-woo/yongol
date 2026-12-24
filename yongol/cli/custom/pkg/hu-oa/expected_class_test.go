//ff:func feature=huoa type=test control=sequence
//ff:what expectedClass — 기대 상태의 백의 자리, 응답 줄이 없거나 HTTP *이면 0
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

func TestExpectedClass(t *testing.T) {
	with := func(r *hurl.Response) call { return call{Entry: hurl.Entry{Response: r}} }
	if got := expectedClass(with(&hurl.Response{Status: 201})); got != 2 {
		t.Fatalf("201: %d", got)
	}
	if got := expectedClass(with(&hurl.Response{StatusAny: true})); got != 0 {
		t.Fatalf("any: %d", got)
	}
	if got := expectedClass(with(nil)); got != 0 {
		t.Fatalf("none: %d", got)
	}
}
