//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-011 — 자원 전이(A → B)를 판정한 흐름 문서의 model do가 그 테이블 상태 열에 B가 아닌 문자열 리터럴을 씀(위치: 인자 값)
package tgmo

// tgmov011StateLiteral finds model dos of a flow document that judges a
// transition "A → B" of a resource table and whose UPDATE query sets
// that table's state column from a string literal argument other than
// every judged B. Arguments that are not string literals, tables whose
// transitions name no state column, and non-UPDATE queries are not
// judged.
func tgmov011StateLiteral(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		tos := movesTo(d.Moves)
		for _, c := range d.Calls {
			if c.Query != nil && len(tos) > 0 {
				out = append(out, stateLiterals(d.Path, c, tos, in.StateColumns)...)
			}
		}
	}
	return out
}
