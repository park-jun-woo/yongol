//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.elementEnd — 열·제약 요소의 끝 오프셋(뒤 주석 제외), 빈 요소면 offset 그대로
package postgres

import (
	"strings"
	"testing"
)

func TestSourceFileElementEnd(t *testing.T) {
	sql := "CREATE TABLE t (id int /* c */, name text DEFAULT f(1, 2), CHECK (id > 0)\n)"
	f := testFile(t, sql)
	endOf := func(s string) int { return strings.Index(sql, s) + len(s) }
	cases := []struct {
		name   string
		offset int
		want   int
	}{
		{"column, trailing comment excluded", strings.Index(sql, "id int"), endOf("id int")},
		{"column with call", strings.Index(sql, "name"), endOf("f(1, 2)")},
		{"last element before newline", strings.Index(sql, "CHECK"), endOf("(id > 0)")},
		{"offset on separator", strings.Index(sql, ", name"), strings.Index(sql, ", name")},
		{"past end", len(sql), len(sql)},
	}
	for _, tc := range cases {
		if got := f.elementEnd(tc.offset); got != tc.want {
			t.Errorf("%s: elementEnd(%d) = %d, want %d", tc.name, tc.offset, got, tc.want)
		}
	}
}
