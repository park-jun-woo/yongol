//ff:type feature=generate type=model
//ff:what mainApp — 생성 main의 app 라우트 그룹 하나(Go 패키지, 경로 접두사, 호스트·역할 목록 Go 식)
package generate

// mainApp is one app's route group in templates/main.go.tmpl: its Go
// package name (its api package is imported as api<Pkg>), its route prefix
// ("" = root), and the Go expressions of its host names (manifest
// <app>.domains) and allowed roles (<app>.roles), "" when it declares
// none.
type mainApp struct {
	Pkg    string
	Prefix string
	Hosts  string
	Roles  string
}
