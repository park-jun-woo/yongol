//ff:type feature=stmf type=model
//ff:what appSite — 프런트가 있는 app 하나(실효 인증 방식, 사이트, 토큰이 드는 호출, 세션 쓰기, 로그인해야 보는 페이지)
package stmf

import (
	"github.com/park-jun-woo/stml"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// appSite is one app with an STML site: its effective auth mode (the app's
// auth_mode or backend.auth.mode, "" without auth), the site, the calls of
// its pages and layouts to operations whose effective OpenAPI security is
// not empty (the generated client sends the token on them), its
// ctx["session"] writes and the positions of its pages whose effective
// access is auth (the generated guard shows them only when signed in), all
// in document order.
type appSite struct {
	Name      string
	Mode      string
	Site      *stml.Site
	Protected []call
	Writes    []sessionWrite
	SignedIn  []diagnostic.Pos
}
