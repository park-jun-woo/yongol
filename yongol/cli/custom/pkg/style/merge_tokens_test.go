//ff:func feature=style type=test control=iteration dimension=1
//ff:what mergeTokens — 같은 이름은 첫 자리에서 덮어쓰고(마지막 선언이 이김) 입력을 바꾸지 않는가
package style

import (
	"slices"
	"testing"
)

func TestMergeTokens(t *testing.T) {
	tok := func(name, value string) Token { return Token{Name: name, Value: value} }
	in := []Token{tok("--color-a", "#111"), tok("--color-b", "#222"), tok("--color-c", "#444"), tok("--color-b", "#555")}
	cases := []struct {
		name string
		in   []Token
		want []Token
	}{
		{"last declaration wins in place", in, []Token{tok("--color-a", "#111"), tok("--color-b", "#555"), tok("--color-c", "#444")}},
		{"no duplicates", in[:2], in[:2]},
		{"nothing to merge", nil, nil},
	}
	for _, tc := range cases {
		if got := mergeTokens(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	if in[1].Value != "#222" {
		t.Errorf("input changed: %v", in)
	}
}
