//ff:func feature=asyncapi type=accessor control=sequence
//ff:what Document.IsSocketClient — 이 app이 바깥 WebSocket 서버에 접속하는 문서인가
package asyncapi

// IsSocketClient reports whether the document declares the ws or wss server
// of someone else, which this app connects to.
func (d *Document) IsSocketClient() bool { return d.Role == RoleSocketClient }
