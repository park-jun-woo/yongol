//ff:func feature=manifest type=helper control=iteration dimension=1
//ff:what manifestCase — 관측 대상마다 새 맥락으로 생성된 사안 하나를 판정한다
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// manifestCase isolates rule memoization and judgments per observation.
// Cross-rule exemptions, waivers and precedence still operate on Findings.
func manifestCase(evaluate func(tangine.Context, tangine.Backing) (float64, any), observations map[string]any) bool {
	ctx := tangine.NewContext()
	for name, value := range observations {
		ctx.Set(name, value)
	}
	score, _ := evaluate(ctx, nil)
	return score > 0
}
