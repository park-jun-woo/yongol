//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what registryFuncs — Registry 항목마다 registryFunc로 바꿔 이름 순으로 늘어놓고 빈 Registry는 nil
package tangdown

import (
	"slices"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestRegistryFuncs(t *testing.T) {
	if got := registryFuncs(tangine.Registry{}); got != nil {
		t.Errorf("empty registry: %+v", got)
	}
	r := tangine.Registry{
		"Send":  {Fn: func(tangine.Context, tangine.Backing) error { return nil }, Usage: "in:\n  to: string\n"},
		"Check": {Fn: func(tangine.Context, tangine.Backing) (float64, any) { return 1, nil }},
		"Bad":   {Fn: 42},
	}
	got := registryFuncs(r)
	var names []string
	for _, f := range got {
		names = append(names, f.Name)
	}
	if !slices.Equal(names, []string{"Bad", "Check", "Send"}) {
		t.Fatalf("names = %q", names)
	}
	if got[0].Kind != "" || got[1].Kind != "rule" || got[2].Kind != "do" || !slices.Equal(got[2].In, []string{"to"}) {
		t.Errorf("entries = %+v", got)
	}
}
