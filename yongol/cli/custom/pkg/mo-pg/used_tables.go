//ff:func feature=mopg type=util control=iteration dimension=2
//ff:what usedTables — DB 모델 쿼리 전부가 부르는 테이블 키 집합
package mopg

// usedTables returns the refKey of every table reference of the queries
// of db.
func usedTables(db database) map[string]bool {
	used := map[string]bool{}
	for _, q := range db.Queries {
		for _, r := range q.Tables {
			used[refKey(r)] = true
		}
	}
	return used
}
