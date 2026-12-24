//ff:type feature=external type=model
//ff:what templateFS — 생성 파일 틀(templates/*.tmpl): funcs.go, client.go, operation마다 do 파일
package external

import "embed"

// templateFS holds the templates of the generated package (text/template):
// funcs.go (package doc and Funcs), client.go (the shared HTTP client) and
// op.go (one do).
//
//go:embed templates/*.tmpl
var templateFS embed.FS
