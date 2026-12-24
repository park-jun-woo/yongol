//ff:func feature=cli type=test control=iteration dimension=1
//ff:what checkCross — 바른 specs는 교차 진단 0, 간선마다(프런트엔드가 켜지면 cs-st도) 진단이 나오고 한 간선의 진단이 다른 간선을 막지 않으며, 한쪽 SSOT에 check 진단이 있으면 그 SSOT가 낀 간선만 건너뛴다
package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/cs-st"
	"github.com/park-jun-woo/yongol/pkg/ft-oa"
	"github.com/park-jun-woo/yongol/pkg/hu-oa"
	"github.com/park-jun-woo/yongol/pkg/mo-pg"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckCross(t *testing.T) {
	good := yongol.ParseAll(writeTree(t, goodSpecs))
	if got := checkCross(good, good.ParseDiagnostics); len(got) != 0 {
		t.Fatalf("good: %v", got)
	}
	bad := yongol.ParseAll(writeTree(t, specsWith(map[string]string{
		"shop/tests/smoke.hurl":      "GET {{host}}/health\nHTTP 200\nGET {{host}}/health\nHTTP 201\n",
		"shop/features.yaml":         strings.Replace(goodFeatures, "public: true", "public: false", 1),
		"dbs/main/models/user/x.sql": "-- name: ListThings :many\nSELECT id FROM things;\n",
	})))
	got := codesText(checkCross(bad, bad.ParseDiagnostics))
	for _, code := range []string{huoa.CodeHUOAV002, ftoa.CodeFTOAV003, mopg.CodeMOPGV001} {
		if !strings.Contains(got, code) {
			t.Errorf("bad: want %s in %s", code, got)
		}
	}
	oaBroken := append(bad.ParseDiagnostics, diagnostic.Diagnostic{Level: diagnostic.LevelCheck, Code: openapi.CodeSpec})
	got = codesText(checkCross(bad, oaBroken))
	if strings.Contains(got, "HUOA") || strings.Contains(got, "FTOA") || !strings.Contains(got, mopg.CodeMOPGV001) {
		t.Errorf("OpenAPI broken: hu-oa and ft-oa skipped, mo-pg kept: %s", got)
	}
	moBroken := append(bad.ParseDiagnostics, diagnostic.Diagnostic{Level: diagnostic.LevelCheck, Code: schema.CodeQueryDuplicate})
	if got := codesText(checkCross(bad, moBroken)); strings.Contains(got, "MOPG") || !strings.Contains(got, huoa.CodeHUOAV002) {
		t.Errorf("Models broken: mo-pg skipped, hu-oa kept: %s", got)
	}
	on := yongol.ParseAll(writeTree(t, specsWith(map[string]string{
		"manifest.yaml":            goodManifest,
		"shop/style.css":           "@import \"tailwindcss\";\n@layer components {\n  .page { @apply px-4; }\n}\n",
		"shop/frontend/index.html": "<main data-route=\"/\" class=\"page\">\n  <section class=\"lead\"></section>\n</main>\n",
	})))
	if got := codesText(checkCross(on, on.ParseDiagnostics)); !strings.Contains(got, csst.CodeCSSTV001) {
		t.Errorf("frontend on: want %s in %s (%v)", csst.CodeCSSTV001, got, on.ParseDiagnostics)
	}
	// Two apps: a broken hurl file of admin does not hold back shop's edges,
	// and the same operationId in both apps is OAV-008.
	two := yongol.ParseAll(writeTree(t, specsWith(map[string]string{
		"manifest.yaml":          offFrontendManifest + "admin:\n  route_prefix: /admin\n",
		"admin/api/openapi.yaml": goodOpenAPI,
		"admin/tests/a.hurl":     "GET\n",
		"shop/tests/smoke.hurl":  "GET {{host}}/health\nHTTP 201\n",
	})))
	got = codesText(checkCross(two, two.ParseDiagnostics))
	if !strings.Contains(got, huoa.CodeHUOAV002) || !strings.Contains(got, "OAV-008") {
		t.Errorf("two apps: want shop's HUOAV-002 and OAV-008 in %s", got)
	}
	if got := checkCross(&yongol.Fullstack{}, nil); got != nil {
		t.Errorf("nothing read: %v", got)
	}
}
