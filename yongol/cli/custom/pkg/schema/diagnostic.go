//ff:type feature=schema type=model
//ff:what Diagnostic — 위치가 있는 DDL·쿼리 파싱 진단(파일, 줄, 열, 코드, 메시지)
package schema

// Diagnostic reports DDL or query input a parser could not read or could
// not place.
// Every diagnostic is an error: parsers never drop input silently.
//
// It is deliberately minimal (position, code, message) so it can be
// mapped one-to-one onto a shared diagnostic type later.
type Diagnostic struct {
	Pos
	Code    string // one of the Code* constants
	Message string
}
