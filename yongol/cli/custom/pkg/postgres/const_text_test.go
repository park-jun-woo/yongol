//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what constText — 문자열·정수·실수 상수는 값 문자열로, 불리언·비트열·NULL·nil은 실패로
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestConstText(t *testing.T) {
	cases := []struct {
		name   string
		c      *pg.A_Const
		want   string
		wantOK bool
	}{
		{"string", &pg.A_Const{Val: &pg.A_Const_Sval{Sval: &pg.String{Sval: "it's"}}}, "it's", true},
		{"empty string", &pg.A_Const{Val: &pg.A_Const_Sval{Sval: &pg.String{}}}, "", true},
		{"integer", &pg.A_Const{Val: &pg.A_Const_Ival{Ival: &pg.Integer{Ival: -42}}}, "-42", true},
		{"numeric", &pg.A_Const{Val: &pg.A_Const_Fval{Fval: &pg.Float{Fval: "1.50"}}}, "1.50", true},
		{"boolean", &pg.A_Const{Val: &pg.A_Const_Boolval{Boolval: &pg.Boolean{Boolval: true}}}, "", false},
		{"bit string", &pg.A_Const{Val: &pg.A_Const_Bsval{Bsval: &pg.BitString{Bsval: "b101"}}}, "", false},
		{"NULL", &pg.A_Const{Isnull: true}, "", false},
		{"not a constant", nil, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got, ok := constText(tc.c); got != tc.want || ok != tc.wantOK {
				t.Errorf("constText = %q, %v; want %q, %v", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}
