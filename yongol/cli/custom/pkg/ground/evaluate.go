//ff:func feature=cli type=engine control=iteration dimension=1
//ff:what Bind each typed detector to a fresh rule workflow.
package ground

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func Evaluate[R any](run func(tangine.Context, tangine.Backing) error, rules []R, ordered bool, detect func(R) []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	ctx := tangine.NewContext()
	detectors := make([]func() []diagnostic.Diagnostic, len(rules))
	for i, r := range rules {
		detectors[i] = func() []diagnostic.Diagnostic { return detect(r) }
	}
	var out []diagnostic.Diagnostic
	ctx.Set("detectors", detectors)
	ctx.Set("output", &out)
	ctx.Set("ordered", ordered)
	if err := run(ctx, nil); err != nil {
		panic(err)
	}
	return out
}
