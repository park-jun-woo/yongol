//ff:func feature=cli type=util control=sequence
//ff:what CheckSSOT — 개별 명세의 진단과 오류 수를 반환한다
package cli

import (
	"fmt"
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func CheckSSOT(ctx tangine.Context, b tangine.Backing) error {
	s, err := targetSSOT(ctx, b)
	if err != nil {
		return err
	}
	opt, err := options(ctx, b)
	if err != nil {
		return err
	}
	paths, err := paths(ctx, b)
	if err != nil {
		return err
	}
	if len(paths) != 1 {
		return usageErr(CodeArguments, fmt.Sprintf("yongl %s check: want one PATH, got %d (yongl %s help)", s.Name, len(paths), s.Name))
	}
	var diags []diagnostic.Diagnostic
	if info, err := os.Stat(paths[0]); err != nil {
		diags = []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: paths[0]}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: s.ReadCode, Message: err.Error()}}
	} else {
		diags = s.Check(paths[0], info.IsDir(), opt)
	}
	printDiagnostics(os.Stdout, diags, opt.JSON)
	check, _ := countLevels(diags)
	return b.Set(ctx, "checks", int64(check))
}
