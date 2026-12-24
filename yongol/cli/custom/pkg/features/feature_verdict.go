//ff:func feature=features type=engine control=iteration dimension=1
//ff:what featureVerdict — 관측값을 독립 맥락에 넣고 생성한 사안의 판정을 읽는다
package features

import "github.com/tangine/tangine/go/pkg/tangine"

func featureVerdict(judge func(tangine.Context, tangine.Backing) (float64, any), observations map[string]any) bool {
	ctx := tangine.NewContext()
	for key, value := range observations {
		ctx.Set(key, value)
	}
	score, _ := judge(ctx, nil)
	return score > 0
}
