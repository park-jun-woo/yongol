//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what wildcardConflict — 두 경로가 같은 앞부분 뒤 같은 자리에 이름이 다른 {매개변수}를 두는가(그 두 이름)
package openapi

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// wildcardConflict compares two path keys segment by segment from the
// start. While both have the same literal segment, or a whole-segment
// {param} of the same name, it goes on; at the first place where both
// have a whole-segment {param} under different names it returns the two
// names. Paths that part at a literal, or where one has a literal and the
// other a param, do not conflict. Paths that are the same after naming
// every param alike are kin-openapi's "conflicting paths" (OAV-001) and
// are not reported here.
func wildcardConflict(a, b string) (string, string, bool) {
	as, bs := strings.Split(a, "/"), strings.Split(b, "/")
	for i := 0; i < len(as) && i < len(bs); i++ {
		an, aParam := wholeParam(as[i])
		bn, bParam := wholeParam(bs[i])
		if as[i] == bs[i] {
			continue
		}
		ctx := tangine.NewContext()
		ctx.Set("left", an)
		ctx.Set("right", bn)
		ctx.Set("leftParameter", aParam)
		ctx.Set("rightParameter", bParam)
		ctx.Set("sameShape", len(as) == len(bs) && sameShape(as[i+1:], bs[i+1:]))
		if score, _ := policy.CheckingOAV004(ctx, nil); score > 0 {
			return an, bn, true
		}
		return "", "", false
	}
	return "", "", false
}
