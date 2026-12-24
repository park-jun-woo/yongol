//ff:func feature=huoa type=util control=sequence
//ff:what needsCredential — 요청이 보호 op를 부르고 401을 기대하지 않는다(401 기대는 인증 없이 부르는 시험)
package huoa

import (
	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func needsCredential(c call, signedIn, bearer bool) bool {
	status, anyStatus := 0, false
	if r := c.Entry.Response; r != nil {
		status, anyStatus = r.Status, r.StatusAny
	}
	ctx := tangine.NewContext()
	ctx.Set("status", status)
	ctx.Set("statusAny", anyStatus)
	ctx.Set("protected", c.Op != nil && c.Op.Protected)
	ctx.Set("credential", hasCredential(c.Entry.Request))
	ctx.Set("signedIn", signedIn)
	ctx.Set("bearer", bearer)
	score, _ := policy.CheckingHUOAL002(ctx, nil)
	return score > 0
}
