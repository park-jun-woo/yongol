//ff:func feature=style type=test control=iteration dimension=1
//ff:what cliBasis 시험 — 오류 원문 다음에 색 코드를 뗀 출력 전체, 빈 출력은 뺀다
package style

import (
	"errors"
	"slices"
	"testing"
)

func TestCLIBasis(t *testing.T) {
	cases := []struct {
		out  string
		want []string
	}{
		{"≈ tailwindcss\n\x1b[31mError:\x1b[39m bad\n", []string{"exit status 1", "≈ tailwindcss\nError: bad"}},
		{"  \x1b[2m\x1b[22m\n", []string{"exit status 1"}},
		{"", []string{"exit status 1"}},
	}
	for _, tc := range cases {
		if got := cliBasis(errors.New("exit status 1"), []byte(tc.out)); !slices.Equal(got, tc.want) {
			t.Errorf("cliBasis(%q) = %q, want %q", tc.out, got, tc.want)
		}
	}
}
