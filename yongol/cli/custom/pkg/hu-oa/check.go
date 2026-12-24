//ff:func feature=huoa type=rule control=sequence
//ff:what Check — app 하나의 Hurl 시험 파일과 같은 app OpenAPI 문서를 교차 규칙(HUOAV-*·HUOAL-*) 표 전체로 검사한다
package huoa

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every Hurl ↔ OpenAPI cross rule over the parsed .hurl files
// of one app (specs/<app>/tests: path order, entries in source order) and
// apis, which maps the app name to its OpenAPI document. A nil
// document or one without a model is skipped; with no file nothing is
// reported. keys says that the project issues API keys (manifest
// backend.auth.api_key). Callers run it only when both SSOTs are free of check-level
// parse and validate diagnostics. The diagnostics are validate-phase,
// their level from the code letter, sorted by position.
func Check(files []hurl.File, apis map[string]*openapi.Document, keys bool) []diagnostic.Diagnostic {
	if len(files) == 0 {
		return nil
	}
	in := newInput(files, apis)
	in.Keys = keys
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
