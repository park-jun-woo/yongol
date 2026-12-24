//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what writesResponse — do 문장이 출력을 맥락["response"]에 쓰는지
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// writesResponse reports whether e writes an output to the response root.
func writesResponse(e ast.Exec) bool {
	for _, o := range e.Outputs {
		if o.Key == "response" {
			return true
		}
	}
	return false
}
