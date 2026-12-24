//ff:func feature=stoa type=rule control=sequence
//ff:what handlesSuccess — 이동이 없는 action의 명시적인 성공 처리 면제
package stoa

import (
	"github.com/park-jun-woo/stml"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func handlesSuccess(el *stml.Element, sc *scope) bool {
	ctx := tangine.NewContext()
	ctx.Set("writes", writesSession(el.Out))
	ctx.Set("invalidations", len(el.Invalidates))
	ctx.Set("reads", componentReadsResult(sc, el.Out))
	score, _ := check.CheckingSuccessunhandled(ctx, nil)
	return score <= 0
}
