//ff:type feature=manifest type=model
//ff:what WS — backend.ws(WebSocket 리스너의 포트와 TLS)
package manifest

// WS is backend.ws, the listener of the AsyncAPI WebSocket server. It is
// apart from backend.http: the port has no default.
type WS struct {
	Port int  `yaml:"port"`
	TLS  *TLS `yaml:"tls"`
}
