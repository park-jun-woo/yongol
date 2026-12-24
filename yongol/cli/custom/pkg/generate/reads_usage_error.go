//ff:func feature=generate type=util control=iteration dimension=2
//ff:what readsUsageError — 사용법 오류를 명시적으로 받는 도움말 업무만 호출한다
package generate

import "github.com/park-jun-woo/yongol/pkg/tangdown"

func readsUsageError(s *tangdown.Set, name string) bool {
	for _, r := range s.References() {
		if r.Doc == name && r.Kind == tangdown.KindFlow && len(r.Steps) >= 2 && r.Steps[0] == "request" && r.Steps[1] == "usage-error" {
			return true
		}
	}
	return false
}
