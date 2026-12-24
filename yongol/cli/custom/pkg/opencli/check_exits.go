//ff:func feature=opencli type=rule control=iteration dimension=1
//ff:what checkExits — 생성 CLI의 성공·실패 구분과 종료 값 범위를 확인한다
package opencli

import (
	"fmt"

	"github.com/bcdxn/opencli/spec"
	policy "github.com/park-jun-woo/yongol/pkg/opencli/internal/opencli"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func checkExits(exits []spec.ExitCode) error {
	seen := make(map[string]bool)
	for _, e := range exits {
		ctx := tangine.NewContext()
		ctx.Set("seen", seen)
		ctx.Set("status", e.Status)
		if score, _ := policy.CheckingOCV001Status(ctx, nil); score > 0 {
			return fmt.Errorf("duplicate exit status %q", e.Status)
		}
		seen[e.Status] = true
		exit := tangine.NewContext()
		exit.Set("status", e.Status)
		exit.Set("code", e.Code)
		if score, _ := policy.CheckingOCV001Exit(exit, nil); score > 0 {
			return fmt.Errorf("invalid exit code %d for %s: OK requires 0, failures require 1..255", e.Code, e.Status)
		}
	}
	return nil
}
