//ff:type feature=asyncapi type=model
//ff:what Role — servers의 protocol이 정하는 이 app의 역할(WebSocket 서버 또는 바깥 중개자의 클라이언트)
package asyncapi

// Role says which side of the connection the app is. The protocol of the
// servers decides it.
type Role string

// Roles of a document.
const (
	RoleServer Role = "server" // ws, wss: this app accepts the WebSocket connections
	RoleClient Role = "client" // any other protocol: this app connects to an outside broker
)
