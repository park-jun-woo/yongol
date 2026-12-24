//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what Document.gateUseProblem — 관문 사안이 맞는 상태 코드(일반 공유 판정은 아무 상태)의 거절 do의 부정 조건으로 쓰이지 않으면 문구
package tangdown

import "fmt"

// gateUseProblem returns why gate case name is not used as a gate, or
// "": it must be the negated condition (`가 아니면`, the document's own
// case: a do condition `별칭`.`name` is another case) of at least one
// rejection, and every such rejection refuses with code. An empty code
// (a gate on a general shared case) takes any status.
func (d *Document) gateUseProblem(name, code string) string {
	uses := 0
	for _, e := range d.execs() {
		if e.Node != name || e.NodeAlias != "" || !e.Unless || !d.isReject(e) {
			continue
		}
		uses++
		if got := rejectStatus(e); !validGateStatus(code, got) {
			return fmt.Sprintf("case %q refuses with code %q, want %s or 400", name, got, code)
		}
	}
	shown := code
	if shown == "" {
		shown = "<status>"
	}
	if uses == 0 {
		return fmt.Sprintf("case %q is not the negated condition of a rejection: write `%s` 이 아니면 {code: %s, message: \"…\"} 로 `error`.`Response` 한다", name, name, shown)
	}
	return ""
}
