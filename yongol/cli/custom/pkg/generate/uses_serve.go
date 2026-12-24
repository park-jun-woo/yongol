//ff:func feature=generate type=util control=iteration dimension=1
//ff:what usesServe — app의 TANGDOWN 문서가 yongol/serve의 함수를 부르는지(명령 진입점이 업무 구현을 넘겨준다)
package generate

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// usesServe reports whether a document of s calls the package yongol/serve.
func usesServe(s *tangdown.Set) bool {
	if s == nil {
		return false
	}
	for _, r := range s.HostRefs() {
		if r.Package == tangdown.PathServe {
			return true
		}
	}
	return false
}
