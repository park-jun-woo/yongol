//ff:func feature=style type=util control=iteration dimension=1
//ff:what firstStatement — 위치가 시트의 모든 토큰·컴포넌트·다크 변형보다 앞인가
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// firstStatement reports whether p comes before every token, component
// and the dark variant of s (CSS ignores an @import after other rules).
func firstStatement(s *Sheet, p diagnostic.Pos) bool {
	var later []diagnostic.Pos
	for _, t := range s.Tokens {
		later = append(later, t.Pos)
	}
	for _, c := range s.Components {
		later = append(later, c.Pos)
	}
	if s.Dark != nil {
		later = append(later, s.Dark.Pos)
	}
	for _, q := range later {
		if !before(p, q) {
			return false
		}
	}
	return true
}
