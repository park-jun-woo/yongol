//ff:func feature=features type=util control=iteration dimension=1
//ff:what dataRefs — 모든 op와 구독 처리기를 data·transaction 검사용으로 펼친다(op 다음 처리기, 각각 원문 순서)
package features

// dataRefs lists every op, then every topic handler, in source order, as
// the data and transaction rules see them.
func dataRefs(doc *Document) []dataRef {
	var out []dataRef
	for _, r := range opRefs(doc) {
		out = append(out, dataRef{Path: r.Path, What: "op", Name: r.Op.OperationID, Data: r.Op.Data, Transaction: r.Op.Transaction})
	}
	for _, r := range topicRefs(doc) {
		out = append(out, dataRef{Path: r.Path, What: "handle", Name: r.Topic.Handle, Data: r.Topic.Data, Transaction: r.Topic.Transaction})
	}
	return out
}
