//ff:func feature=cli type=util control=sequence
//ff:what Evaluate the single-source gate before calling its validator.
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func inspectSource(diags []diagnostic.Diagnostic, validate func() []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	ctx := tangine.NewContext()
	ctx.Set("generable", diagnostic.Generable(diags))
	ctx.Set("validate", func() error { diags = append(diags, validate()...); return nil })
	if err := check.InspectSource(ctx, nil); err != nil {
		panic(err)
	}
	return diags
}
