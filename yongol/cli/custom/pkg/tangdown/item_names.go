//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what itemNames — 객체 인자 값의 필드 이름 집합(객체가 아니면 빈 집합)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// itemNames returns the field names of an object argument value; any
// other value has none.
func itemNames(a ast.DoArg) map[string]bool {
	out := map[string]bool{}
	for _, it := range a.Items {
		if a.Kind == ast.ObjectArg {
			out[it.Name] = true
		}
	}
	return out
}
