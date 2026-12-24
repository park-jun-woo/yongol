//ff:func feature=tgpg type=rule control=iteration dimension=2
//ff:what TGPGV-002 — 전이 "A → B"의 상태가 상태 열 enum CHECK 값 밖(열·테이블·CHECK를 모르면 건너뜀, 위치: 사안 이름)
package tgpg

import (
	"fmt"
	"strings"
)

// tgpgv002TransitionState finds transition states that the enum CHECK
// of the state column does not allow. A transition whose column is
// unknown (TANGDOWN YGV-015), whose table is not in the DDL (TGPGV-001) or
// whose column has no enum CHECK is skipped.
func tgpgv002TransitionState(in *input) []finding {
	var out []finding
	for _, tr := range in.Transitions {
		allowed, ok := stateValues(in.Tables[tr.Table], tr.Column)

		for _, s := range missingStates(tr, allowed, ok) {
			out = append(out, finding{Pos: tr.Pos, Message: fmt.Sprintf("transition %s → %s of %s names state %q, which the CHECK of column %s does not allow (%s)", tr.From, tr.To, tr.Table, s, tr.Column, strings.Join(sortedKeys(allowed), ", ")), Advice: "Name a state the CHECK (col IN (...)) allows, or add it to the CHECK"})
		}
	}
	return out
}
