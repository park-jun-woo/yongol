//ff:func feature=cli type=engine control=sequence
//ff:what Detect diagnostics for a rule batch.
package ground

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func Detect(ctx tangine.Context, b tangine.Backing) error {
	detector, err := tangine.Arg[func() []diagnostic.Diagnostic](ctx, b, "detector")
	if err != nil {
		return err
	}
	return b.Set(ctx, "findings", detector())
}
