//ff:type feature=asyncapi type=model
//ff:what Server — servers의 항목 하나(주소, protocol, 연결 인증 대안)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Server is one entry of servers. Security lists alternatives: a
// connection needs to satisfy one of them, and an empty list means a public
// server. It stays empty in the
// document of another broker.
type Server struct {
	Key         string
	Host        string // documentation only; manifest backend.ws.port is the real port
	Protocol    string // "ws" or "wss" when HasMessages
	Security    []SecurityScheme
	Pos         diagnostic.Pos // the server key
	ProtocolPos diagnostic.Pos // the protocol value
	SecurityPos diagnostic.Pos // the security key; Pos when it is not written
}
