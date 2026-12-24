//ff:func feature=mopg type=rule control=iteration dimension=3
//ff:what MOPGV-002 — 모델 쿼리 결과 열 t.col(INSERT RETURNING col)이 그 DDL 테이블에 없다(위치: 결과 열)
package mopg

// mopgv002UnknownResultColumn finds result columns of model query
// statements (main and WITH members) that name a column their DDL table
// does not have. The result column is where it is reported.
func mopgv002UnknownResultColumn(in *input) []finding {
	var out []finding
	for _, db := range in.DBs {
		for _, q := range db.Queries {
			for _, st := range queryStmts(q) {
				out = append(out, unknownResultColumns(db, q, st)...)
			}
		}
	}
	return out
}
