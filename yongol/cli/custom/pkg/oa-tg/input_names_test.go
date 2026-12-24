//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what inputNames — 매개변수 전부와 객체 본문 속성, 배열 본문은 body, 본문 없으면 매개변수만
package oatg

import (
	"slices"
	"testing"
)

func TestInputNames(t *testing.T) {
	ops := testOps(t)
	cases := []struct {
		i    int
		want []string
	}{
		{0, []string{"tag"}},
		{1, []string{"body_text", "title"}},
		{2, []string{"id"}},
		{3, []string{"id", "X-Request-Id", "body"}},
	}
	for _, c := range cases {
		if got := inputNames(ops[c.i]); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", ops[c.i].Op.OperationID, got, c.want)
		}
	}
}
