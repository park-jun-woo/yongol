//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what receiveKeys — 서버 문서의 receive 오퍼레이션 이름(적힌 순서). 문서가 없거나 클라이언트 문서면 없음
package asyncapi

func receiveKeys(doc *Document) []string {
	if doc == nil || !doc.IsServer() {
		return nil
	}
	var out []string
	for _, o := range doc.Receives() {
		out = append(out, o.Key)
	}
	return out
}
