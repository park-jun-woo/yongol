//ff:func feature=cli type=util control=iteration dimension=1
//ff:what lookupCode — SSOT 하나의 코드 중 code를 찾는다
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// lookupCode returns the entry of code among the codes of s.
func lookupCode(s *ssot, code string) (diagnostic.CodeInfo, bool) {
	for _, c := range codesOf(s) {
		if c.Code == code {
			return c, true
		}
	}
	return diagnostic.CodeInfo{}, false
}
