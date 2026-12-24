//ff:func feature=opencli type=rule control=iteration dimension=1
//ff:what Command.checkNames — 형제 명령과 별칭은 겹칠 수 없다
package opencli

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/opencli/internal/opencli"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func (cmd Command) checkNames(seen map[string]bool) error {
	prefix := strings.TrimSuffix(cmd.CommandLine, cmd.Segment)
	for _, name := range append([]string{cmd.Segment}, cmd.Aliases...) {
		ctx := tangine.NewContext()
		ctx.Set("seen", seen)
		ctx.Set("path", prefix+name)
		ctx.Set("name", name)
		if score, _ := policy.CheckingOCV001Name(ctx, nil); score > 0 {
			return fmt.Errorf("invalid or duplicate command %q", prefix+name)
		}
		seen[prefix+name] = true
	}
	return nil
}
