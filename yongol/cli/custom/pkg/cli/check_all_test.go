//ff:func feature=cli type=test control=sequence
//ff:what checkAll — 바른 백엔드 specs는 check 0, 프런트엔드가 켜지면 app마다 Style 검사·빌드(CSL-007)와 STML 검사, 파싱이 깨진 SSOT는 단독 검사를 건너뛴다, TANGDOWN 교차 진단(YGV-033)이 있어도 SSOT 짝 교차 검사(hu-oa)는 돈다, app 둘은 app마다 검사한다
package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hu-oa"
	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckAll(t *testing.T) {
	if diags := checkAll(yongol.ParseAll(writeTree(t, goodSpecs)), ""); !diagnostic.Generable(diags) {
		t.Fatalf("good: %v", diags)
	}
	noLang := specsWith(map[string]string{"manifest.yaml": strings.Replace(offFrontendManifest, "  tangdown: ko\n", "", 1)})
	if got := codesText(checkAll(yongol.ParseAll(writeTree(t, noLang)), "")); !strings.Contains(got, "MFV-060") || strings.Contains(got, "TG") || strings.Contains(got, "YGV-033") {
		t.Fatalf("no backend.tangdown: MFV-060, no TANGDOWN read or cross-checked: %s", got)
	}
	on := yongol.ParseAll(writeTree(t, specsWith(map[string]string{
		"manifest.yaml":            goodManifest,
		"shop/style.css":           "@import \"tailwindcss\";\n",
		"shop/frontend/index.html": "<main data-route=\"/\"><section data-component=\"greeting\"></section></main>\n",
	})))
	got := codesText(checkAll(on, ""))
	if !strings.Contains(got, style.CodeBuildSkipped) || !strings.Contains(got, "STV-052") {
		t.Fatalf("frontend on: %s", got)
	}
	cross := yongol.ParseAll(writeTree(t, specsWith(map[string]string{
		"shop/services/health/Health.md": strings.Replace(goodHealth, "## tangdown:규칙", "- `상태` 은 `internal/probe` 에서 참조한다\n\n## tangdown:규칙", 1),
		"shop/services/x/Extra.md":       strings.ReplaceAll(goodHealth, "Health", "Extra"),
		"shop/tests/smoke.hurl":          "GET {{host}}/health\nHTTP 201\n",
	})))
	if got := codesText(checkAll(cross, "")); strings.Contains(got, tangdown.CodeOpDocument) || strings.Count(got, tangdown.CodeFuncs) != 1 || !strings.Contains(got, huoa.CodeHUOAV002) {
		t.Fatalf("cross: %s", got)
	}
	badCode := yongol.ParseAll(writeTree(t, specsWith(map[string]string{
		"shop/services/health/Health.md": strings.Replace(goodHealth, "## tangdown:규칙", "- `상태` 은 `internal/probe` 에서 참조한다\n\n## tangdown:규칙", 1),
		"internal/probe/probe.go":        "package probe\n\nfunc (\n",
	})))
	if got := codesText(checkAll(badCode, "")); strings.Contains(got, tangdown.CodeFuncs) {
		t.Fatalf("custom broken: %s", got)
	}
	broken := yongol.ParseAll(writeTree(t, specsWith(map[string]string{"shop/features.yaml": "features: [\n", "manifest.yaml": "kind: [\n"})))
	broken.Manifest = nil
	for _, a := range broken.Apps {
		a.Features = nil
	}
	if got := codesText(checkAll(broken, "")); strings.Contains(got, "FTV") || strings.Contains(got, "MFV") {
		t.Fatalf("broken: %s", got)
	}
	two := map[string]string{"manifest.yaml": offFrontendManifest}
	for k, v := range goodSpecs {
		if strings.HasPrefix(k, "shop/") {
			two[k] = v
			two["admin/"+strings.TrimPrefix(k, "shop/")] = strings.ReplaceAll(strings.ReplaceAll(v, "Health", "AdminHealth"), "/health", "/admin/health")
		}
	}
	two["admin/services/health/AdminHealth.md"] = two["admin/services/health/Health.md"]
	delete(two, "admin/services/health/Health.md")
	two["manifest.yaml"] = offFrontendManifest + "admin:\n  route_prefix: /admin\n"
	if got := codesText(checkAll(yongol.ParseAll(writeTree(t, two)), "")); strings.Contains(got, "check") {
		t.Fatalf("two apps: %s", got)
	}
}
