//ff:func feature=cli type=util control=sequence
//ff:what tgmoSources — TGMOV-010이 값 꼴을 따라갈 DDL 테이블·OpenAPI·클레임. 각 SSOT에 check 수준 단독 진단이 있으면 nil
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// tgmoSources returns the further sources tg-mo traces argument value
// kinds through (TGMOV-010): the DDL tables, the OpenAPI documents and the
// manifest claims of fs. Each is nil when its SSOT (PG, OA, MF) has a
// check-level single diagnostic, so tg-mo reads only what parsed cleanly
// and leaves the rest untraced.
func tgmoSources(fs *yongol.Fullstack, single []diagnostic.Diagnostic, tables map[string][]schema.Table, apis map[string]*openapi.Document) (map[string][]schema.Table, map[string]*openapi.Document, map[string]manifest.Claim) {
	if !generableFor(single, "PG") {
		tables = nil
	}
	if !generableFor(single, "OA") {
		apis = nil
	}
	var claims map[string]manifest.Claim
	if generableFor(single, "MF") {
		claims = manifestClaims(fs)
	}
	return tables, apis, claims
}
