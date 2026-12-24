//ff:type feature=openapi type=model
//ff:what Diagnostic — 위치·코드·수준·메시지를 가진 OpenAPI 진단
package openapi

// Diagnostic reports one problem in an OpenAPI file. It has the shape of
// manifest.Diagnostic and hurl.Diagnostic (position, code, level, message).
type Diagnostic struct {
	Pos
	Code    string // one of the Code* constants
	Level   Level
	Message string
}
