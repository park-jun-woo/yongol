//ff:func feature=asyncapi type=accessor control=sequence
//ff:what Document.IsServer — 이 app이 WebSocket 서버인 문서인가(아니면 바깥 서버나 중개자의 클라이언트 선언)
package asyncapi

// IsServer reports whether the document declares this app as a WebSocket
// server.
func (d *Document) IsServer() bool { return d.Role == RoleServer }
