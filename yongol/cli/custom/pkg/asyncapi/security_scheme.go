//ff:type feature=asyncapi type=model
//ff:what SecurityScheme — 서버가 받는 인증 방식 하나(http bearer, httpApiKey 또는 X509)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// SecurityScheme is one alternative of a server's security: Type "http"
// with Scheme "bearer", Type "httpApiKey" with the header Name the key is
// read from, or Type "X509".
type SecurityScheme struct {
	Key    string // name in components.securitySchemes; "" when written in place
	Type   string
	Scheme string
	Name   string
	Pos    diagnostic.Pos // the item in the server's security list
}
