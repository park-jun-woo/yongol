//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what missingKeys — required 이름 중 JSON 객체 본문의 최상위 키에 없는 것(자리표시자 키가 있으면 판정하지 않는다)
package huoa

import (
	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// missingKeys returns the names of required that are not top-level keys
// of body, in order. Nothing when a key of body holds a placeholder (it
// might be any of them).
func missingKeys(body *hurl.JSONValue, required []string, statusClass int) []string {
	keys, ok := bodyKeys(body)

	var out []string
	for _, n := range required {
		ctx := tangine.NewContext()
		ctx.Set("keyFound", keys[n])
		ctx.Set("statusClass", statusClass)
		ctx.Set("keysKnown", ok)
		if score, _ := policy.CheckingHUOAV005(ctx, nil); score > 0 {
			out = append(out, n)
		}
	}
	return out
}
