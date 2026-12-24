//ff:type feature=generate type=model
//ff:what corsData — main의 CORS 설정(manifest backend.cors, Go 식으로)
package generate

// corsData is manifest backend.cors with the lists already written as Go
// expressions for templates/main.go.tmpl.
type corsData struct {
	AllowOrigins     string
	AllowMethods     string
	AllowHeaders     string
	ExposeHeaders    string
	AllowCredentials bool
	MaxAge           string
}
