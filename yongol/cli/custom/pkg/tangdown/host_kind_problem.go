//ff:func feature=tangdown type=util control=sequence
//ff:what hostKindProblem — host 참조 하나가 yongol/model을 do 아닌 종류로 쓰면 문구
package tangdown

import "fmt"

// hostKindProblem returns why r breaks the host kinds, or "":
// yongol/model is do only (DB access only through do). Names and kinds
// of Funcs packages are YGV-034's.
func hostKindProblem(r HostRef) string {
	if r.Package == pathModel && r.Kind != HostDo {
		return fmt.Sprintf("model function %q is used as %s; the database is reached only through do", r.Name, r.Kind)
	}
	return ""
}
