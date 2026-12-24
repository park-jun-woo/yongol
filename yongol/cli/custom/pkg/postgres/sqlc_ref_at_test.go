//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sqlcRefAt — PARAM·연산자 @·sqlc 낱말·그 밖 토큰을 갈라 표기와 다음 토큰 번호를 돌려주는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestSqlcRefAt(t *testing.T) {
	cases := []struct {
		name     string
		sql      string
		i        int
		want     sqlcRef
		wantNext int
		wantOK   bool
	}{
		{"positional", "$3", 0, sqlcRef{style: schema.ParamPositional, start: 0, end: 2, number: 3}, 1, true},
		{"at operator", "@id", 0, sqlcRef{style: schema.ParamAt, start: 0, end: 3, name: "id"}, 2, true},
		{"sqlc word any case", "SQLC.arg(x)", 0, sqlcRef{style: schema.ParamArg, start: 0, end: 11, name: "x", ident: "x"}, 6, true},
		{"other word", "select", 0, sqlcRef{}, 1, false},
		{"not a word", "1", 0, sqlcRef{}, 1, false},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		ref, next, ok := sqlcRefAt(f, tc.i)
		if ref != tc.want || next != tc.wantNext || ok != tc.wantOK {
			t.Errorf("%s: sqlcRefAt = (%+v, %d, %v), want (%+v, %d, %v)", tc.name, ref, next, ok, tc.want, tc.wantNext, tc.wantOK)
		}
	}
}
