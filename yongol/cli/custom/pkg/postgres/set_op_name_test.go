//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what setOpName — UNION·INTERSECT·EXCEPT는 이름, 집합 연산이 아니면 ""
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSetOpName(t *testing.T) {
	cases := []struct {
		op   pg.SetOperation
		want string
	}{
		{pg.SetOperation_SETOP_UNION, "union"},
		{pg.SetOperation_SETOP_INTERSECT, "intersect"},
		{pg.SetOperation_SETOP_EXCEPT, "except"},
		{pg.SetOperation_SETOP_NONE, ""},
		{pg.SetOperation_SET_OPERATION_UNDEFINED, ""},
	}
	for _, tc := range cases {
		if got := setOpName(tc.op); got != tc.want {
			t.Errorf("setOpName(%v) = %q, want %q", tc.op, got, tc.want)
		}
	}
}
