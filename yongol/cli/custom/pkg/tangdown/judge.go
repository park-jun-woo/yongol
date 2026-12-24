//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what judge — 관측값을 진단 사안에 전달해 판정한다
package tangdown

import "github.com/tangine/tangine/go/pkg/tangine"

func judge(check func(tangine.Context, tangine.Backing) (float64, any), facts map[string]any) bool {
	ctx := tangine.NewContext()
	for key, value := range facts {
		ctx.Set(key, value)
	}
	score, _ := check(ctx, nil)
	return score > 0
}
