//ff:type feature=generate type=model
//ff:what wsData — 생성 WebSocket 리스너의 값(포트, TLS, 프레임 상한, app마다의 채널)
package generate

// wsData is the WebSocket listener of the generated servers (manifest
// backend.ws): its default port, its TLS, the largest frame in bytes, the
// apps with an AsyncAPI server document in name order and whether any of
// them checks its host.
type wsData struct {
	Port  int
	TLS   *tlsData
	Limit int64
	Apps  []wsApp
	Hosts bool
}
