//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what callFnRef — arg·narg·slice는 매개변수 표기로, embed는 embed로, 그 밖은 err로 시작하는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCallFnRef(t *testing.T) {
	cases := []struct {
		fn   string
		want sqlcRef
	}{
		{"arg", sqlcRef{style: schema.ParamArg}},
		{"narg", sqlcRef{style: schema.ParamNarg}},
		{"slice", sqlcRef{style: schema.ParamSlice}},
		{"embed", sqlcRef{embed: true}},
		{"Arg", sqlcRef{err: "unknown function sqlc.Arg: sqlc knows sqlc.arg, sqlc.narg, sqlc.slice and sqlc.embed"}},
	}
	for _, tc := range cases {
		if got := callFnRef(tc.fn); got != tc.want {
			t.Errorf("callFnRef(%q) = %+v, want %+v", tc.fn, got, tc.want)
		}
	}
}
