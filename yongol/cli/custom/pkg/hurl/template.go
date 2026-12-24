//ff:type feature=hurl type=model
//ff:what Template — 리터럴 조각과 {{자리표시자}}가 섞인 문자열
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Template is a string that may hold placeholders. Parts keep source
// order; literal parts carry the decoded text (escapes resolved). Pos is the
// start of the token, its opening quote or backtick included.
type Template struct {
	diagnostic.Pos
	Parts []TemplatePart
}
