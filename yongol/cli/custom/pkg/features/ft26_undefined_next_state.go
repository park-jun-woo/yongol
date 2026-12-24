//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-018 — 다음 상태가 그 테이블의 상태로 선언되지 않았으면 check
package features

// ft26UndefinedNextState finds a transition to a state the table does not
// declare: the row would land in a value nobody approved.
func ft26UndefinedNextState(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		out = append(out, undefinedNext(key, doc.Tables[key])...)
	}
	return out
}
