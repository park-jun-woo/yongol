//ff:type feature=generate type=model
//ff:what mainData — 생성 main 템플릿(main.go.tmpl)에 넣는 값
package generate

// mainData fills templates/main.go.tmpl: the module, whether a database
// and auth exist, CORS, rate limits, the default port and trusted proxies
// (a Go expression), whether the queue runs with which subscriptions (of
// every app), the route group of every app in name order and whether any
// group checks its host. TLS is that of the HTTP listener (nil: plain text) and
// WS the WebSocket listener (nil: none); Apps is empty without an HTTP
// server. Tongmun is nil unless the server takes the user from the headers
// of Tongmun; Auth is nil then.
type mainData struct {
	MemorySession bool
	Policy        httpPolicy

	Module         string
	DB             bool
	LocalFileRoot  string
	Auth           *authData
	Tongmun        *tongmunData
	CORS           *corsData
	RateLimits     []rateData
	Port           int
	TrustedProxies string
	Queue          bool
	Subscribes     []subscribeData
	Apps           []mainApp
	Hosts          bool
	TLS            *tlsData
	WS             *wsData
}
