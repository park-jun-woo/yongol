//ff:func feature=opencli type=rule control=iteration dimension=1
//ff:what Command.checkFlags — 위치 인자, 전역·지역 옵션의 맥락 키와 단축 옵션 충돌을 검사한다
package opencli

import (
	"fmt"
	"slices"

	"github.com/bcdxn/opencli/spec"
	policy "github.com/park-jun-woo/yongol/pkg/opencli/internal/opencli"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func (cmd Command) checkFlags(global []spec.FlagItem) error {
	keys := map[string]bool{}
	for _, arg := range cmd.Args {
		ctx := tangine.NewContext()
		ctx.Set("name", arg.Name)
		ctx.Set("seen", keys)
		if score, _ := policy.CheckingOCV001Argument(ctx, nil); score > 0 {
			return fmt.Errorf("invalid or duplicate argument %q", arg.Name)
		}
		keys[arg.Name] = true
	}
	keys["help"], keys["version"] = true, true
	short := map[string]bool{"h": true, "v": true}
	for _, f := range slices.Concat(global, cmd.Flags) {
		ctx := tangine.NewContext()
		ctx.Set("seen", keys)
		ctx.Set("name", f.Name)
		if score, _ := policy.CheckingOCV001Flag(ctx, nil); score > 0 {
			return fmt.Errorf("invalid, reserved or duplicate flag %q", f.Name)
		}
		keys[f.Name] = true
		if err := checkFlag(f, short); err != nil {
			return err
		}
	}
	return nil
}
