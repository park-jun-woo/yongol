//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.readShape — 역할에 맞게 문서의 꼴을 읽는다: 클라이언트 선언은 참조만, 서버 문서는 부분집합 규칙까지
package asyncapi

func (r *reader) readShape() {
	if r.doc.Role == RoleClient {
		r.checkRefs(r.root, false)
		r.readClientChannels()
		r.readClientOperations()
		return
	}
	r.checkFields(r.root, "document")
	r.checkFields(find(r.root, "info").val, "info")
	r.checkContentType(find(r.root, "defaultContentType").val)
	r.readComponents()
	r.checkServer()
	r.readChannels()
	r.readOperations()
}
