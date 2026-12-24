//ff:func feature=features type=rule control=sequence
//ff:what FTV-008 — 필수 값 검사(feature id·name·desc, op op·path·desc와 진단, 발행 topic, 구독 topic·handle, table name, 목록 항목, 상태 이름)
package features

// ft09Required finds a required value that is missing or empty: a
// feature's id, name and desc, an op's op, path and desc, a publish's
// topic, a subscription's topic and handle, a table's name, any item of
// has_many or belongs_to, a state name and any next state.
func ft09Required(doc *Document) []finding {
	out := requiredFeatures(doc)
	out = append(out, requiredOps(doc)...)
	out = append(out, requiredTopics(doc)...)
	return append(out, requiredTables(doc)...)
}
