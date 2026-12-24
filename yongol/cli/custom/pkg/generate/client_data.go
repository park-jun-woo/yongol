//ff:type feature=generate type=model
//ff:what clientData — WebSocket 클라이언트인 app 하나(Go 패키지와 받는 오퍼레이션)
package generate

// clientData is one app that is a WebSocket client: its Go package name and
// the operations whose messages it takes.
type clientData struct {
	Pkg      string
	Receives []wsReceive
}
