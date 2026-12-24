//ff:func feature=cli type=util control=sequence
//ff:what ExportManual — 생성한 매뉴얼을 요청한 경로에도 쓴다
package cli

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

func ExportManual(ctx tangine.Context, b tangine.Backing) error {
	paths, err := paths(ctx, b)
	if err != nil {
		return err
	}
	if len(paths) != 2 {
		return usageErr(CodeArguments, "yongl gen: want two PATHs")
	}
	out, err := tangine.Arg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	return exportManual(paths[1], out)
}
