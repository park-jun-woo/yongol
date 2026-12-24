//ff:func feature=mopg type=rule control=iteration dimension=2
//ff:what MOPGV-001 — 모델 쿼리가 그 DB DDL에 없는 테이블을 부른다(위치: 쿼리 안 테이블 이름)
package mopg

// mopgv001UnknownTable finds table references of model queries that the
// DDL of the query's own database does not create. The table name in the
// query is where it is reported: the query names the table.
func mopgv001UnknownTable(in *input) []finding {
	var out []finding
	for _, db := range in.DBs {
		for _, q := range db.Queries {
			out = append(out, unknownTables(db, q)...)
		}
	}
	return out
}
