//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what checkQueryPositional — $N 출현마다 MOV-006, 이름 매개변수(@x·sqlc.arg·sqlc.narg·sqlc.slice)는 두는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCheckQueryPositional(t *testing.T) {
	cases := []struct {
		params []schema.QueryParam
		want   int
	}{
		{[]schema.QueryParam{{Style: schema.ParamPositional, Number: 1, Text: "$1"}}, 1},
		{[]schema.QueryParam{{Style: schema.ParamAt, Name: "id", Text: "@id"}, {Style: schema.ParamPositional, Number: 1, Text: "$1"}, {Style: schema.ParamPositional, Number: 2, Text: "$2"}}, 2},
		{[]schema.QueryParam{{Style: schema.ParamAt, Name: "id"}, {Style: schema.ParamArg, Name: "lim"}, {Style: schema.ParamNarg, Name: "q"}, {Style: schema.ParamSlice, Name: "ids"}}, 0},
		{nil, 0},
	}
	for _, c := range cases {
		got := checkQueryPositional(schema.Query{Name: "UserFindByID", Params: c.params})
		if len(got) != c.want {
			t.Errorf("%+v: %v", c.params, got)
			continue
		}
		for _, d := range got {
			if d.Code != schema.CodeQueryPositional {
				t.Errorf("%+v: code %s", c.params, d.Code)
			}
		}
	}
}
