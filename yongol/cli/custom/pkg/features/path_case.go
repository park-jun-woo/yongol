//ff:func feature=features type=rule control=iteration dimension=1
//ff:what pathCase — 메서드, 경로 조각과 변수의 선행 출현을 FTV-004에 전달한다
package features

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

func pathCase(path string, cli bool) bool {
	method, route, _ := SplitPath(path)
	var previous []string
	for _, s := range strings.Split(strings.TrimPrefix(route, "/"), "/") {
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
