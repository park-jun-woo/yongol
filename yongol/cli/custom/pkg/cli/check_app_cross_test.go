//ff:func feature=cli type=test control=sequence
//ff:what checkAppCross — 바른 app은 교차 진단 0, 그 app의 hurl·features 어긋남은 그 app에서만 나오고, 범위에 OA check 진단이 있으면 OA가 낀 간선을 건너뛴다
package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/ft-oa"
	"github.com/park-jun-woo/yongol/pkg/hu-oa"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckAppCross(t *testing.T) {
	good := yongol.ParseAll(writeTree(t, goodSpecs))
	tables, queries := databaseTables(good), databaseQueries(good)
	if got := checkAppCross(good, "shop", good.ParseDiagnostics, tables, queries); len(got) != 0 {
		t.Fatalf("good: %v", got)
	}
	bad := yongol.ParseAll(writeTree(t, specsWith(map[string]string{
		"manifest.yaml":          offFrontendManifest + "admin:\n  route_prefix: /admin\n",
		"admin/api/openapi.yaml": goodOpenAPI,
		"shop/tests/smoke.hurl":  "GET {{host}}/health\nHTTP 201\n",
		"shop/features.yaml":     strings.Replace(goodFeatures, "public: true", "public: false", 1),
	})))
	tables, queries = databaseTables(bad), databaseQueries(bad)
	// admin has no features.yaml (FTP-001 in admin/): shop's scope drops it.
	apps := []string{"admin", "shop"}
	shopScope := appScope(bad.ParseDiagnostics, bad.SpecsDir, "shop", apps)
	got := codesText(checkAppCross(bad, "shop", shopScope, tables, queries))
	if !strings.Contains(got, huoa.CodeHUOAV002) || !strings.Contains(got, ftoa.CodeFTOAV003) {
		t.Errorf("shop: want HUOAV-002 and FTOAV-003 in %s", got)
	}
	if got := checkAppCross(bad, "admin", appScope(bad.ParseDiagnostics, bad.SpecsDir, "admin", apps), tables, queries); len(got) != 0 {
		t.Errorf("admin: %v", got)
	}
	gate := append(shopScope, diagnostic.Diagnostic{Level: diagnostic.LevelCheck, Code: openapi.CodeSpec})
	if got := codesText(checkAppCross(bad, "shop", gate, tables, queries)); strings.Contains(got, "HUOA") || strings.Contains(got, "FTOA") {
		t.Errorf("OpenAPI broken: hu-oa and ft-oa skipped: %s", got)
	}
}
