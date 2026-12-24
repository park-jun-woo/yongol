//ff:type feature=openapi type=model
//ff:what rule — 버전별 규칙 세트의 단독 검사 규칙 하나(이름, 적재된 문서를 검사하는 함수)
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// rule is one standalone check of a version's rule set (see ruleSets). The
// name identifies the rule inside its set, so a later version's set can
// take an earlier one and replace only the rules whose meaning changed.
type rule struct {
	name  string
	check func(path string, t *openapi3.T) []diagnostic.Diagnostic
}
