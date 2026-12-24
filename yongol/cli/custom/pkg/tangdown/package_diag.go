//ff:func feature=tangdown type=util control=selection
//ff:what packageDiag — tangdown 패키지 검사 진단 하나를 yongol 진단으로(TGP와 yongol이 못 파싱한 문서의 진단은 뺀다)
package tangdown

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// packageDiag converts the package check diagnostic x into a validate
// diagnostic (tangdownDiag, the column from the document's source when tangdown
// gives none) and true. It returns false for a parse diagnostic (TGP-NNN)
// and for any diagnostic of a document of docs that did not parse: Parse
// already reported those, in the language manifest.yaml backend.tangdown
// names, while the package check reads each file in the language of its
// own headers.
func packageDiag(x diagnostic.Diagnostic, docs map[string]*Document) (diagnostic.Diagnostic, bool) {
	d, known := docs[x.File]
	switch {
	case strings.HasPrefix(x.Code, "TGP-"):
		return diagnostic.Diagnostic{}, false
	case known && d.AST == nil:
		return diagnostic.Diagnostic{}, false
	case known:
		return tangdownDiag(x, d.Source, diagnostic.PhaseValidate), true
	default:
		return tangdownDiag(x, nil, diagnostic.PhaseValidate), true
	}
}
