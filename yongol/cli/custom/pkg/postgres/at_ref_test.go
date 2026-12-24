//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what atRef — @로 끝나는 연산자에 바로 붙은 식별자·키워드만 @x로 읽고, 나머지는 표기가 아니라고 하는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestAtRef(t *testing.T) {
	cases := []struct {
		name     string
		sql      string
		i        int
		want     sqlcRef
		wantNext int
		wantOK   bool
	}{
		{"bare @", "@id", 0, sqlcRef{style: schema.ParamAt, start: 0, end: 3, name: "id"}, 2, true},
		{"operator ending in @", "a =@user_id", 1, sqlcRef{style: schema.ParamAt, start: 3, end: 11, name: "user_id"}, 3, true},
		{"keyword name", "@select", 0, sqlcRef{style: schema.ParamAt, start: 0, end: 7, name: "select"}, 2, true},
		{"operator not ending in @", "a || b", 1, sqlcRef{}, 2, false},
		{"@ is last token", "a @", 1, sqlcRef{}, 2, false},
		{"space after @", "@ id", 0, sqlcRef{}, 1, false},
		{"number after @", "@1", 0, sqlcRef{}, 1, false},
		{"quoted identifier after @", `@"x"`, 0, sqlcRef{}, 1, false},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		ref, next, ok := atRef(f, tc.i)
		if ref != tc.want || next != tc.wantNext || ok != tc.wantOK {
			t.Errorf("%s: atRef = (%+v, %d, %v), want (%+v, %d, %v)", tc.name, ref, next, ok, tc.want, tc.wantNext, tc.wantOK)
		}
	}
}
