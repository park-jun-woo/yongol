//ff:type feature=hurl type=parser
//ff:what templatizer — 글자열에서 {{...}}를 찾는 상태 기계의 상태
package hurl

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Templatizer states (hurl_core template.rs).
const (
	stString = iota
	stFirstOpen
	stTemplate
	stFirstClose
)

// templatizer splits template characters into literal text and
// placeholders. value collects decoded text, encoded the source text of the
// current run (the expression source inside "{{...}}", as hurl_core builds
// it), raw the source text between "{{" and the closing "}}".
type templatizer struct {
	r         *reader
	state     int
	parts     []TemplatePart
	value     strings.Builder
	encoded   strings.Builder
	raw       strings.Builder
	exprStart *diagnostic.Pos
}
