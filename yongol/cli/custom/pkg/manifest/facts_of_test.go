//ff:func feature=manifest type=test control=sequence
//ff:what factsOf — 문맥의 *Facts, 없거나 다른 값이면 빈 사실
package manifest

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestFactsOf(t *testing.T) {
	ctx := tangine.NewContext()
	if f := factsOf(ctx); f == nil || f.Findings != nil {
		t.Errorf("empty ctx: %+v", f)
	}
	want := &Facts{}
	ctx.Set(factsKey, want)
	if factsOf(ctx) != want {
		t.Error("factsOf must return the stored facts")
	}
}
