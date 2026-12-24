//ff:func feature=openapi type=util control=sequence
//ff:what isErrorStatus — 응답 키가 오류 상태(400~599, 4XX·5XX, default)인가
package openapi

import (
	"strconv"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// isErrorStatus reports whether the response key names an error status
// the generated failure() answers with a JSON body: an exact status from
// 400 to 599, the range 4XX or 5XX, or default.
func isErrorStatus(key string) bool {
	n, _ := strconv.Atoi(key)
	ctx := tangine.NewContext()
	ctx.Set("number", n)
	ctx.Set("status", strings.ToUpper(key))
	score, _ := policy.CheckingOAV006Status(ctx, nil)
	return score > 0
}
