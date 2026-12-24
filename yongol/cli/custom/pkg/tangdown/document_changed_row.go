//ff:func feature=tangdown type=util control=sequence
//ff:what Document.changedRow — 출력 없는 yongol/model do가 앞서 쓴 행 키의 id로 행을 바꾸면 그 키(아니면 "")
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// changedRow returns the row key k when e is a yongol/model do with no
// output whose id argument is 맥락[k]["id"] and k was written by an
// earlier do output (written): an update or delete of that row whose
// result does not reach the context. Anything else gives "".
func (d *Document) changedRow(e ast.Exec, written map[string]bool) string {
	if e.Func == nil || len(e.Outputs) != 0 {
		return ""
	}
	p, _ := d.seePath(e.Func.Alias)
	id, ok := execArg(e, "id")
	if p != pathModel || !ok || id.Kind != ast.CtxArg || id.Sub != "id" || !written[id.Value] {
		return ""
	}
	return id.Value
}
