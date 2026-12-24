//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what newSourceFile — 경로·본문을 담고 줄 시작 오프셋 표를 바르게 만드는지
package postgres

import (
	"slices"
	"testing"
)

func TestNewSourceFile(t *testing.T) {
	cases := []struct {
		name, text string
		want       []int
	}{
		{"empty", "", []int{0}},
		{"one line", "ab", []int{0}},
		{"trailing newline", "a\nbc\n", []int{0, 2, 5}},
		{"blank lines", "\n\nx", []int{0, 1, 2}},
	}
	for _, tc := range cases {
		f := newSourceFile("d/t.sql", tc.text)
		if f.path != "d/t.sql" || f.text != tc.text || f.tokens != nil || f.diags != nil {
			t.Errorf("%s: fields: %+v", tc.name, f)
		}
		if !slices.Equal(f.lineStarts, tc.want) {
			t.Errorf("%s: lineStarts = %v, want %v", tc.name, f.lineStarts, tc.want)
		}
	}
}
