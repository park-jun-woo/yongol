//ff:func feature=tgmo type=rule control=iteration dimension=2
//ff:what TGMOV-010 — yongol/model do 인자의 값 꼴이 쿼리 매개변수 꼴(DDL에서 sqlc가 끌어낸 형)에 안 맞음(위치: 인자 값)
package tgmo

// tgmov010KindMismatch finds model do arguments whose value, traced to
// its source (OpenAPI field, manifest claim, client, model result column
// or literal), cannot be fitted to the parameter's sqlc type by the
// generated convert.Fit, and whole reserved roots passed to any
// parameter. Unknown queries (TGMOV-001), :copyfrom and batch queries,
// and values not traced to the end are skipped.
func tgmov010KindMismatch(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		writers := keyWriters(d)
		for _, c := range d.Calls {
			if c.Query != nil {
				out = append(out, callMismatches(d.Path, c, writers, in)...)
			}
		}
	}
	return out
}
