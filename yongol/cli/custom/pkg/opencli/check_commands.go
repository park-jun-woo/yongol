//ff:func feature=opencli type=rule control=iteration dimension=1
//ff:what Document.checkCommands — 출력 경로와 Cobra의 명령 및 옵션 이름이 충돌하지 않는지 확인
package opencli

import (
	"fmt"
	"regexp"

	"github.com/bcdxn/opencli/spec"
	policy "github.com/park-jun-woo/yongol/pkg/opencli/internal/opencli"
	"github.com/tangine/tangine/go/pkg/tangine"
)

var operationID = regexp.MustCompile(`^[A-Z][a-zA-Z0-9]*$`)

func (doc *Document) checkCommands() error {
	ctx := tangine.NewContext()
	ctx.Set("binary", doc.Info.Binary)
	if score, _ := policy.CheckingOCV001(ctx, nil); score > 0 {
		return fmt.Errorf("unsafe info.binary %q", doc.Info.Binary)
	}
	var globals []spec.FlagItem
	if doc.Global != nil {
		globals = doc.Global.Flags
		if err := checkExits(doc.Global.ExitCodes); err != nil {
			return fmt.Errorf("global: %w", err)
		}
	}
	names := map[string]bool{}
	actions := 0
	for _, cmd := range doc.Commands {
		if cmd.OperationID != "" {
			actions++
		}
		if err := cmd.checkNames(names); err != nil {
			return err
		}
		if err := checkExits(cmd.ExitCodes); err != nil {
			return fmt.Errorf("%s: %w", cmd.CommandLine, err)
		}
		if err := cmd.checkFlags(globals); err != nil {
			return fmt.Errorf("%s: %w", cmd.CommandLine, err)
		}
	}
	tree := tangine.NewContext()
	tree.Set("actions", actions)
	if score, _ := policy.CheckingOCV001Action(tree, nil); score > 0 {
		return fmt.Errorf("commands must include a runnable action")
	}
	return nil
}
