//ff:func feature=features type=util control=iteration dimension=1
//ff:what canonTables — 테이블을 키 순서로 해시용 꼴로(only가 nil이면 전부, 아니면 그 집합에 든 것만)
package features

// canonTables normalizes the tables of doc in key order: all of them when
// only is nil, otherwise those whose key is in only.
func canonTables(doc *Document, only map[string]bool) []canonTable {
	out := []canonTable{}
	for _, key := range sortedKeys(doc.Tables) {
		if only == nil || only[key] {
			out = append(out, canonTableOf(key, doc.Tables[key]))
		}
	}
	return out
}
