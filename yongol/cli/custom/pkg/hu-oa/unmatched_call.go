//ff:func feature=huoa type=util control=sequence
//ff:what unmatchedCall — 404·405를 기대하는 라우터 시험을 제외한 미매칭 요청
package huoa

import (
	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func unmatchedCall(c call) bool {
	status, anyStatus := 0, false
	if r := c.Entry.Response; r != nil {
		status, anyStatus = r.Status, r.StatusAny
	}
	ctx := tangine.NewContext()
	ctx.Set("operationFound", c.Op != nil)
	ctx.Set("status", status)
	ctx.Set("statusAny", anyStatus)
	score, _ := policy.CheckingHUOAV001(ctx, nil)
	return score > 0
}
