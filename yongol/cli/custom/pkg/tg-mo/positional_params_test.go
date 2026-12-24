//ff:func feature=tgmo type=test control=sequence
//ff:what positionalParams — 서로 다른 $N 수
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestPositionalParams(t *testing.T) {
	q := &schema.Query{Params: []schema.QueryParam{{Style: schema.ParamPositional, Number: 1}, {Style: schema.ParamPositional, Number: 2}, {Style: schema.ParamPositional, Number: 1}, {Style: schema.ParamAt, Name: "a"}}}
	if got := positionalParams(q); got != 2 {
		t.Fatalf("count: %d", got)
	}
}
