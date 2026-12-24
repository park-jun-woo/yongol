//ff:type feature=hurl type=model
//ff:what Placeholder — {{변수}} 또는 {{함수}} 자리표시자
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Placeholder is "{{ expr }}". In Hurl 6.0.0 the expression is a variable
// name or one of the functions newDate and newUuid (Function true). Pos is
// the start of the expression.
type Placeholder struct {
	diagnostic.Pos
	Name     string
	Function bool
}
