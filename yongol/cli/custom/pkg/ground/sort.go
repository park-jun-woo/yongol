//ff:func feature=cli type=engine control=sequence
//ff:what Sort diagnostics for a rule batch.
package ground

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func Sort(ctx tangine.Context, b tangine.Backing) error {
	out, err := tangine.Arg[*[]diagnostic.Diagnostic](ctx, b, "output")
	if err != nil {
		return err
	}
	diagnostic.Sort(*out)
	return nil
}
