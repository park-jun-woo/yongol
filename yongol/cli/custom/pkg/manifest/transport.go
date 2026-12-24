//ff:type feature=manifest type=model
//ff:what Transport — 인증 토큰이 오가는 전송 방식 하나(백엔드 전역 또는 app)
package manifest

// Transport is the effective auth mode of the backend or of one app.
type Transport struct {
	Path string // manifest key path that decides it
	Mode string // cookie | bearer | hybrid, or an unknown declared value
}
