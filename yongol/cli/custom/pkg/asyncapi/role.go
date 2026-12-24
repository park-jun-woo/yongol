//ff:type feature=asyncapi type=model
//ff:what Role — 이 app이 연결의 어느 쪽인지(WebSocket 서버, 바깥 WebSocket 서버의 클라이언트, 그 밖의 중개자에 접속하는 클라이언트)
package asyncapi

// Role says which side of the connection the app is. For ws and wss the
// caller decides it (ParseFile, ParseClientFile), because the protocol is
// the same on both sides; any other protocol is an outside broker's.
type Role string

// Roles of a document.
const (
	RoleServer       Role = "server"        // ws, wss: this app accepts the WebSocket connections
	RoleSocketClient Role = "socket client" // ws, wss: this app connects to an outside WebSocket server
	RoleClient       Role = "client"        // any other protocol: this app connects to an outside broker
)
