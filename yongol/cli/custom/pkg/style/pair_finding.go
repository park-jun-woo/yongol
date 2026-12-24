//ff:func feature=style type=rule control=sequence
//ff:what pairFinding — 맥락 하나의 배경·글자색을 풀어 대비가 기준 미만이면 위반 하나
package style

import (
	"fmt"
)

// pairFinding resolves the background and text color of one context and
// reports a contrast below the WCAG AA minimum. A disabled context, a
// missing side or a color it cannot compute (translucent, lab(), color())
// is not judged.
func pairFinding(th theme, c Component, ctx string, bg, fg map[string]Utility) (finding, bool) {
	b, okB := resolve(bg, ctx)
	f, okF := resolve(fg, ctx)
	if !okB || !okF {
		return finding{}, false
	}
	colors := tokenValues(th.Tokens, "color")
	bv, fv := colors[b.Base[len("bg-"):]], colors[f.Base[len("text-"):]]
	bl, okB := parseColor(bv)
	fl, okF := parseColor(fv)
	if !okB || !okF {
		return finding{}, false
	}
	ratio := contrast(bl, fl)
	px, weight := textMetrics(c, ctx, th.Tokens)
	if !lowContrast(ctx, ratio, px, weight) {
		return finding{}, false
	}
	// Ask the same case which minimum to print at the large-text boundary.
	least := 3.0
	if lowContrast(ctx, least, px, weight) {
		least = 4.5
	}
	msg := fmt.Sprintf(".%s%s: %s (%s) on %s (%s) has contrast %.2f:1, below %.1f:1", c.Name, ctxLabel(ctx), f.Text, fv, b.Text, bv, ratio, least)
	return finding{Pos: f.Pos, Message: msg, Advice: "pick text and background tokens that reach WCAG AA (4.5:1, 3:1 for text 24px or 18.66px bold and larger)"}, true
}
