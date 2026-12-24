//ff:type feature=asyncapi type=model
//ff:what SecurityScheme — 서버가 받는 인증 방식 하나(http bearer 또는 X509)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// SecurityScheme is one alternative of a server's security: Type "http"
// with Scheme "bearer", or Type "X509" with an empty Scheme.
type SecurityScheme struct {
	Key    string // name in components.securitySchemes; "" when written in place
	Type   string
	Scheme string
	Pos    diagnostic.Pos // the item in the server's security list
}
