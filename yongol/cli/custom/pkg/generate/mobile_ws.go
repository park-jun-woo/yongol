//ff:type feature=generate type=model
//ff:what mobileWS — 모바일 앱이 주고받는 WebSocket 메시지 하나(접속 경로, 모바일 관점의 방향, 메시지와 답의 키, 접속 인증)
package generate

// mobileWS is one AsyncAPI operation as the app sees it: Action is send
// when the app sends Message and receive when it takes it in. Reply is the
// message that answers it, "" without one. Auth is bearer, X509 or "" (a
// public server).
type mobileWS struct {
	ID      string
	Path    string
	Action  string
	Message string
	Reply   string
	Auth    string
}
