//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.readPayloads — 메시지 정의마다(components의 것은 원문 순서로) payload를 풀고 검사한다
package asyncapi

func (r *reader) readPayloads() {
	if r.doc.Role == RoleClient {
		return
	}
	for _, e := range entries(find(find(r.root, "components").val, "messages").val) {
		r.readPayload(r.messages[e.key.Value])
	}
	for _, m := range r.inline {
		r.readPayload(m)
	}
}
