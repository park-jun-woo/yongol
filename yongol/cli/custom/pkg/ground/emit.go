//ff:func feature=cli type=engine control=sequence
//ff:what Emit diagnostics for a rule batch.
package ground

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func Emit(ctx tangine.Context, b tangine.Backing) error {
	item, err := tangine.Arg[diagnostic.Diagnostic](ctx, b, "finding")
	if err != nil {
		return err
	}
	out, err := tangine.Arg[*[]diagnostic.Diagnostic](ctx, b, "output")
	if err != nil {
		return err
	}
	*out = append(*out, item)
	return nil
}
