//ff:func feature=mopg type=rule control=iteration dimension=2
//ff:what MOPGL-001 — 모델 쿼리 결과 *가 DDL @sensitive 열을 싣는다(-- +allow-sensitive 면제, 위치: *)
package mopg

// mopgl001StarSensitive finds stars in the result of model queries that
// expand a DDL table with @sensitive columns, unless the query carries
// the comment -- +allow-sensitive. The star is where it is reported.
func mopgl001StarSensitive(in *input) []finding {
	var out []finding
	for _, db := range in.DBs {
		for _, q := range db.Queries {
			out = append(out, sensitiveStars(db, q)...)
		}
	}
	return out
}
