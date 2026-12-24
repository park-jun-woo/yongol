//ff:func feature=tgmo type=util control=sequence
//ff:what funcName — do 문장이 부른 함수를 쓴 그대로(별칭.이름)
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// funcName returns the function of e as the document writes it:
// alias.Name. e.Func must not be nil.
func funcName(e ast.Exec) string {
	return e.Func.Alias + "." + e.Func.Name
}
