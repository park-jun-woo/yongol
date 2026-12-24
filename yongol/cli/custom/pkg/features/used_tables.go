//ff:func feature=features type=util control=iteration dimension=2
//ff:what usedTables — 어떤 op·구독 처리기의 data에든 나오는 테이블 키의 집합
package features

// usedTables is the set of table keys that appear in the data of any op
// or topic handler.
func usedTables(doc *Document) map[string]bool {
	used := map[string]bool{}
	for _, r := range dataRefs(doc) {
		for table := range r.Data {
			used[table] = true
		}
	}
	return used
}
