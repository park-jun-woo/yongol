//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what stateColumns — 자원 문서 전이들에서 테이블 키 → 전이가 보는 상태 열(kebab, 테이블마다 처음 적힌 것)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// stateColumns maps each resource table key to the state column
// (kebab-case) its transitions test: the column of its first transition
// that names one (a table has one state column, YGV-016).
func stateColumns(ts []tangdown.Transition) map[string]string {
	out := map[string]string{}
	for _, t := range ts {
		if _, ok := out[t.Table]; !ok && t.Column != "" {
			out[t.Table] = t.Column
		}
	}
	return out
}
