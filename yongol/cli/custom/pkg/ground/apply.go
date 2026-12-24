//ff:func feature=cli type=engine control=sequence
//ff:what Apply executes the typed host operation bound by a check workflow.
package ground

import "github.com/tangine/tangine/go/pkg/tangine"

func Apply(ctx tangine.Context, b tangine.Backing) error {
	action, err := tangine.Arg[func() error](ctx, b, "action")
	if err != nil {
		return err
	}
	return action()
}
