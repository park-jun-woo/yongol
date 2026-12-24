//ff:func feature=tangdown type=util control=sequence
//ff:what execOwner — do 문장이 부르는 함수 이름("별칭.함수", 함수가 없으면 "")
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// execOwner names the function a do statement calls, "alias.Func" ("" for
// a statement without a function).
func execOwner(e ast.Exec) string {
	if e.Func == nil {
		return ""
	}
	return e.Func.Alias + "." + e.Func.Name
}
