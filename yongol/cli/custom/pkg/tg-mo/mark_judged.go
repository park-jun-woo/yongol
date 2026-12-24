//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what markJudged — 결과를 쓰는 모델 do마다 뒤의 거절이 그 키를 판정하는지 적는다
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// markJudged sets Judged on every model call of d that writes its result
// to a context key a later rejection of its body judges (judgedAfter).
func markJudged(cs caseScope, d *tangdown.Document, calls []call) {
	for i, c := range calls {
		o, ok := resultOutput(c.Exec)
		if !c.Model || !ok {
			continue
		}
		calls[i].Judged = judgedAfter(cs, d, c, o.Key)
	}
}
