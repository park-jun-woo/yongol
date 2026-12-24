//ff:func feature=cli type=util control=sequence
//ff:what CheckProject — 전체 명세 진단을 출력하고 오류 수를 반환한다
package cli

import (
	"fmt"
	"os"

	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func CheckProject(ctx tangine.Context, b tangine.Backing) error {
	opt, err := options(ctx, b)
	if err != nil {
		return err
	}
	paths, err := paths(ctx, b)
	if err != nil {
		return err
	}
	if len(paths) != 1 {
		return usageErr(CodeArguments, fmt.Sprintf("yongl check: want one PATH (the specs directory holding manifest.yaml), got %d", len(paths)))
	}
	diags := checkAll(yongol.ParseAll(paths[0]), opt.Tailwind)
	printDiagnostics(os.Stdout, diags, opt.JSON)
	check, _ := countLevels(diags)
	return b.Set(ctx, "checks", int64(check))
}
