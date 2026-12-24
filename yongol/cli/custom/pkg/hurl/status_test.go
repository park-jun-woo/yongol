//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what status — 상태 코드 숫자와 "*", 숫자가 아니거나 앞자리 0·uint64 넘침은 시작 위치에서 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestStatus(t *testing.T) {
	const bad = "fatal Parsing status code: HTTP status code is not valid"
	cases := []struct {
		text string
		want string // code any|error|cursor
	}{
		{"200\n", "200 false||1:4"},
		{"0", "0 false||1:2"},
		{"*", "0 true||1:2"},
		{"*200", "0 true||1:2"},
		{"abc", "0 false|1:1 " + bad + "|1:2"},
		{"", "0 false|1:1 " + bad + "|1:1"},
		{"-1", "0 false|1:1 " + bad + "|1:2"},
		{"0200", "0 false|1:1 " + bad + "|1:5"},
		{"99999999999999999999", "0 false|1:1 " + bad + "|1:21"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		code, any, err := status(r)
		got := fmt.Sprintf("%d %t|%s|%d:%d", code, any, describeError(err), r.here().Line, r.here().Col)
		if got != c.want {
			t.Errorf("status(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
