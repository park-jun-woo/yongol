//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what unmatchedCall — 404·405 기대만 거짓, 다른 상태·HTTP *·응답 줄 없음은 참
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

func TestUnmatchedCall(t *testing.T) {
	for _, c := range []struct {
		r    *hurl.Response
		want bool
	}{
		{&hurl.Response{Status: 404}, false},
		{&hurl.Response{Status: 405}, false},
		{&hurl.Response{Status: 400}, true},
		{&hurl.Response{StatusAny: true}, true},
		{nil, true},
	} {
		if got := unmatchedCall(call{Entry: hurl.Entry{Response: c.r}}); got != c.want {
			t.Errorf("%+v: %v", c.r, got)
		}
	}
}
