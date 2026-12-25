//ff:func feature=features type=rule control=iteration dimension=1
//ff:what pathCase — 메서드, 경로 조각과 변수의 선행 출현을 FTV-004에 전달한다(끝의 / 하나는 조각을 만들지 않는다)
package features

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// pathCase reports whether FTV-004 rejects path. One trailing "/" is part
// of the route and makes no segment, so "/front/" has the segment "front"
// and "/front//" still has an empty one.
func pathCase(path string, cli bool) bool {
	method, route, _ := SplitPath(path)
	var previous []string
	for _, s := range strings.Split(strings.TrimPrefix(strings.TrimSuffix(route, "/"), "/"), "/") {
		if featureVerdict(policy.CheckingFTV004, map[string]any{
			"path":     path,
			"method":   method,
			"openCLI":  cli,
			"slash":    strings.HasPrefix(route, "/"),
			"segment":  s,
			"previous": previous,
		}) {
			return true
		}
		previous = append(previous, s)
	}
	return false
}
