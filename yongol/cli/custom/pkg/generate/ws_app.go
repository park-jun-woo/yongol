//ff:type feature=generate type=model
//ff:what wsApp — WebSocket 서버의 app 하나(Go 패키지, 호스트·역할 목록 Go 식, 인증 대안, 채널)
package generate

// wsApp is one app of the WebSocket listener: its Go package name (its
// runtime is internal/async/<Pkg>), the Go expressions of its host names and
// allowed roles ("" when it declares none), the alternatives of its server's
// security (none: public) and its channels.
type wsApp struct {
	Pkg      string
	Hosts    string
	Roles    string
	Cert     bool   // X509
	Bearer   bool   // http bearer
	Keys     string // httpApiKey: Go expression of the key headers ("" without one)
	Channels []wsChannel
}
