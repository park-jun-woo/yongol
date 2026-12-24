//ff:type feature=generate type=model
//ff:what asyncData — internal/async 템플릿 값: 모듈, app과 그 Go 패키지, 채널, send 오퍼레이션
package generate

// asyncData fills templates/async_app.go.tmpl, one package per app. The
// shared runtime (the other async templates) reads only Module.
type asyncData struct {
	Module   string // manifest backend.module
	App      string // the app's folder
	Pkg      string // its Go package name (appPkg)
	Channels []asyncChannelData
	Sends    []asyncOperationData // Name and Message only
}
