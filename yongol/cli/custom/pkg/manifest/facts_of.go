//ff:func feature=manifest type=rule control=sequence
//ff:what factsOf — tangine 문맥에서 *Facts를 꺼낸다(없으면 빈 사실)
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// factsOf returns the *Facts stored in ctx, or empty facts.
func factsOf(ctx tangine.Context) *Facts {
	v, _ := ctx.Get(factsKey)
	if f, ok := v.(*Facts); ok {
		return f
	}
	return &Facts{}
}
