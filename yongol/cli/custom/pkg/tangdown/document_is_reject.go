//ff:func feature=tangdown type=util control=sequence
//ff:what Document.isReject — do 문장이 거절(tangine errors의 `error`.`Response`)인가
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// isReject reports whether e is a rejection: a do of Response from the
// package whose See path is tangstd's errors (pathErrors).
func (d *Document) isReject(e ast.Exec) bool {
	if e.Func == nil || e.Func.Name != rejectFunc {
		return false
	}
	p, _ := d.seePath(e.Func.Alias)
	return p == pathErrors
}
