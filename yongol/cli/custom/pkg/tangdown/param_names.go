//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what paramNames — tangine Usage 매개변수 목록의 이름들(소스 순서)
package tangdown

import "github.com/tangine/tangine/go/pkg/tangine"

// paramNames returns the names of params in order (nil for none).
func paramNames(params []tangine.Param) []string {
	var out []string
	for _, p := range params {
		out = append(out, p.Name)
	}
	return out
}
