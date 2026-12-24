//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what receiveKeys — ws·wss 문서의 receive 오퍼레이션 이름(적힌 순서). 문서가 없거나 다른 중개자의 문서면 없음
package asyncapi

func receiveKeys(doc *Document) []string {
	if !doc.HasMessages() {
		return nil
	}
	var out []string
	for _, o := range doc.Receives() {
		out = append(out, o.Key)
	}
	return out
}
