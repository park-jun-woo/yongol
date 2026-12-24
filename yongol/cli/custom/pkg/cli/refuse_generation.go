//ff:func feature=cli type=util control=sequence
//ff:what RefuseGeneration — 진단 집계를 포함한 생성 거부 사유를 반환한다
package cli

import (
	"fmt"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func RefuseGeneration(ctx tangine.Context, b tangine.Backing) error {
	checks, err := tangine.Arg[int64](ctx, b, "checks")
	if err != nil {
		return err
	}
	lints, err := tangine.Arg[int64](ctx, b, "lints")
	if err != nil {
		return err
	}
	return fmt.Errorf("yongl gen: generate refused: %d check and %d lint diagnostics must be resolved first", checks, lints)
}
