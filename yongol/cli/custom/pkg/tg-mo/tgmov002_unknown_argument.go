//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-002 — yongol/model do 인자가 쿼리의 어느 매개변수와도 맞지 않음(쿼리를 모르면 건너뜀)
package tgmo

// tgmov002UnknownArgument finds do arguments that the generated model do
// would drop: they match no parameter of the called query. Calls of an
// unknown query are TGMOV-001's.
func tgmov002UnknownArgument(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		for _, c := range d.Calls {
			if c.Query != nil {
				out = append(out, unmatchedArgs(d.Path, c)...)
			}
		}
	}
	return out
}
