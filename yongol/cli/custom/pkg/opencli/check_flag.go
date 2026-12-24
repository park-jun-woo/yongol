//ff:func feature=opencli type=rule control=iteration dimension=1
//ff:what checkFlag — Cobra 단축 옵션과 지원하는 값 출처를 검사한다
package opencli

import (
	"fmt"

	"github.com/bcdxn/opencli/spec"
	policy "github.com/park-jun-woo/yongol/pkg/opencli/internal/opencli"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func checkFlag(flag spec.FlagItem, short map[string]bool) error {
	ctx := tangine.NewContext()
	ctx.Set("aliases", len(flag.Aliases))
	if score, _ := policy.CheckingOCV001Aliases(ctx, nil); score > 0 {
		return fmt.Errorf("flag %q accepts a single shorthand", flag.Name)
	}
	for _, a := range flag.Aliases {
		ctx := tangine.NewContext()
		ctx.Set("alias", a)
		ctx.Set("seen", short)
		if score, _ := policy.CheckingOCV001Short(ctx, nil); score > 0 {
			return fmt.Errorf("invalid, reserved or duplicate shorthand %q", a)
		}
		short[a] = true
	}
	for _, source := range flag.AltSources {
		ctx := tangine.NewContext()
		ctx.Set("source", source.Type)
		if score, _ := policy.CheckingOCV001Source(ctx, nil); score > 0 {
			return fmt.Errorf("flag %q: only $ENV alternativeSources are supported", flag.Name)
		}
	}
	return nil
}
