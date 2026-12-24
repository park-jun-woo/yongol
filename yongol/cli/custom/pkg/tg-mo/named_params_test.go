//ff:func feature=tgmo type=test control=sequence
//ff:what namedParams — 같은 이름은 하나로 처음 순, narg 출현이 하나라도 있으면 nullable, $N은 뺌
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestNamedParams(t *testing.T) {
	q := &schema.Query{Params: []schema.QueryParam{{Style: schema.ParamAt, Name: "a"}, {Style: schema.ParamPositional, Number: 1}, {Style: schema.ParamSlice, Name: "b"}, {Style: schema.ParamNarg, Name: "a"}}}
	got := namedParams(q)
	if len(got) != 2 || got[0] != (queryParam{Name: "a", Nullable: true}) || got[1] != (queryParam{Name: "b"}) {
		t.Fatalf("params: %+v", got)
	}
}
