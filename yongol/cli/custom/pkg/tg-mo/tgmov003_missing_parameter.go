//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-003 — yongol/model do가 쿼리 매개변수(narg 아님)에 인자를 주지 않음(쿼리를 모르면 건너뜀)
package tgmo

// tgmov003MissingParameter finds query parameters that the generated
// model do would fill with a zero value: no argument supplies them.
// Calls of an unknown query are TGMOV-001's.
func tgmov003MissingParameter(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		for _, c := range d.Calls {
			if c.Query != nil {
				out = append(out, missingParams(d.Path, c)...)
			}
		}
	}
	return out
}
