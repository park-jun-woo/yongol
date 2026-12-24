//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what positionalRef — $N 토큰의 번호와 바이트 구간을 읽는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestPositionalRef(t *testing.T) {
	cases := []struct {
		sql  string
		i    int
		want sqlcRef
	}{
		{"$1", 0, sqlcRef{style: schema.ParamPositional, start: 0, end: 2, number: 1}},
		{"a = $12", 2, sqlcRef{style: schema.ParamPositional, start: 4, end: 7, number: 12}},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		if got := positionalRef(f, f.tokens[tc.i]); got != tc.want {
			t.Errorf("%q: positionalRef = %+v, want %+v", tc.sql, got, tc.want)
		}
	}
}
