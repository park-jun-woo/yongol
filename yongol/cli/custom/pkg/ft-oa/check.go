//ff:func feature=ftoa type=rule control=sequence
//ff:what Check — app 하나의 features 카탈로그와 같은 app OpenAPI 문서를 교차 규칙(FTOAV-*) 표 전체로 검사한다
package ftoa

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every Features ↔ OpenAPI cross rule and returns the
// diagnostics in position order. f is the features catalog of one app
// (specs/<app>/features.yaml); apis maps the app name to its OpenAPI
// document (specs/<app>/api/openapi.yaml). Both must come from parses
// without check-level diagnostics; a nil document, or one without a
// model, is skipped. A nil f gives no diagnostics.
func Check(f *features.Document, apis map[string]*openapi.Document) []diagnostic.Diagnostic {
	if f == nil {
		return nil
	}
	in := newInput(f, apis)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
