//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what registryFunc — rule·do·무효 함수의 종류와, 읽히는 Usage의 in/out 이름(UsageKnown)·깨진 Usage(UsageKnown false)를 가른다
package tangdown

import (
	"slices"
	"testing"

	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestRegistryFunc(t *testing.T) {
	rule := func(tangine.Context, tangine.Backing) (float64, any) { return 1, nil }
	boolRule := func(tangine.Context, tangine.Backing) (bool, any) { return true, nil } // deprecated, removed at the next cleanup
	do := func(tangine.Context, tangine.Backing) error { return nil }
	value := func(tangine.Context, tangine.Backing) (any, error) { return nil, nil }
	cases := []struct {
		e     tangine.FuncEntry
		kind  custom.Kind
		known bool
		in    []string
		out   []string
	}{
		{tangine.FuncEntry{Fn: rule, Usage: "in:\n  user: string\n"}, custom.KindRule, true, []string{"user"}, nil},
		{tangine.FuncEntry{Fn: boolRule}, custom.KindRule, true, nil, nil},
		{tangine.FuncEntry{Fn: do, Usage: "in:\n  amount: int64\n  memo: string\nout:\n  receipt: string\n"}, custom.KindDo, true, []string{"amount", "memo"}, []string{"receipt"}},
		{tangine.FuncEntry{Fn: value, Usage: "in: ["}, "", false, nil, nil},
		{tangine.FuncEntry{Fn: do, Usage: "- not a map\n"}, custom.KindDo, false, nil, nil},
	}
	for i, c := range cases {
		f := registryFunc("F", c.e)
		if f.Name != "F" || f.Kind != c.kind || f.UsageKnown != c.known || !slices.Equal(f.In, c.in) || !slices.Equal(f.Out, c.out) {
			t.Errorf("case %d: registryFunc = %+v", i, f)
		}
	}
}
