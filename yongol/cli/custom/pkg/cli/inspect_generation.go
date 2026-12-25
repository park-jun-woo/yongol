//ff:func feature=cli type=util control=sequence
//ff:what InspectGeneration — 생성이나 감사 전에 전체 명세와 생성기 제약을 검사한다. command는 gen이 아닌 명령의 이름(선택)
package cli

import (
	"fmt"
	"os"

	"github.com/park-jun-woo/yongol/pkg/generate"
	"github.com/park-jun-woo/yongol/pkg/internal/check/gate"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func InspectGeneration(ctx tangine.Context, b tangine.Backing) error {
	paths, err := paths(ctx, b)
	if err != nil {
		return err
	}
	command, err := tangine.OptArg[string](ctx, b, "command")
	if err != nil {
		return err
	}
	if len(paths) != 2 && command != "" {
		return usageErr(CodeArguments, fmt.Sprintf("%s: want two PATHs (the specs directory holding manifest.yaml, the root directory to audit), got %d", command, len(paths)))
	}
	if len(paths) != 2 {
		return usageErr(CodeArguments, fmt.Sprintf("yongl gen: want two PATHs (the specs directory holding manifest.yaml, the artifacts directory), got %d", len(paths)))
	}
	fs := yongol.ParseAll(paths[0])
	diags := append(checkAll(fs, os.Getenv(tailwindEnv)), generate.Check(fs)...)
	printDiagnostics(os.Stdout, diags, false)
	checks, lints := countLevels(diags)
	if err := b.Set(ctx, "checks", int64(checks)); err != nil {
		return err
	}
	if err := b.Set(ctx, "lints", int64(lints)); err != nil {
		return err
	}
	// Only a clean inspection produces input for the writer. The TANGDOWN
	// workflow decides whether and how to report a refusal.
	inspection := tangine.NewContext()
	inspection.Set("checks", checks)
	inspection.Set("lints", lints)
	if v, _ := gate.CheckingCleanProject(inspection, nil); v <= 0 {
		return b.Set(ctx, "project", nil)
	}
	return b.Set(ctx, "project", fs)
}
