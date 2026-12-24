//ff:func feature=asyncapi type=accessor control=sequence
//ff:what Document.HasMessages — 메시지까지 읽고 코드를 생성하는 문서인가(ws·wss의 서버와 클라이언트). 문서가 없거나 그 밖의 중개자면 거짓
package asyncapi

// HasMessages reports whether d was read down to its messages: a document
// of ws or wss, on either side. Yongol compares it with the other SSOTs and
// generates code from it. The document of any other broker, and a nil one,
// has none.
func (d *Document) HasMessages() bool { return d != nil && (d.IsServer() || d.IsSocketClient()) }
