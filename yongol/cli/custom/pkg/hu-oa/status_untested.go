//ff:func feature=huoa type=util control=sequence
//ff:what statusUntested — 응답 키가 세 자리 숫자이고 5xx가 아니면 참(범위·default·5xx는 시험으로 재현하기 어렵다)
package huoa

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// statusUntested reports whether no request expects this three-digit
// status below 500: ranges (4XX), default and 5xx are not expected to be
// reproduced by a test.
func statusUntested(key string, statuses map[string]bool) bool {
	n, err := strconv.Atoi(key)
	ctx := tangine.NewContext()
	ctx.Set("expected", statuses[key])
	ctx.Set("called", statuses != nil)
	ctx.Set("statusLength", len(key))
	ctx.Set("numeric", err == nil)
	ctx.Set("statusNumber", n)
	score, _ := policy.CheckingHUOAL001(ctx, nil)
	return score > 0
}
