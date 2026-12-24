//ff:func feature=cli type=test control=sequence
//ff:what checkOpenCLI — 전체 프로젝트 경로에서 OpenCLI를 선택하고 TANGDOWN·features 연결을 검사
package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckOpenCLI(t *testing.T) {
	const contract = `opencliVersion: 1.0.0-alpha.16
info: {title: Shop, binary: shop, version: "1.0.0"}
commands:
  shop health: {kind: action}
  shop sign-in: {kind: action, x-tangdown: Login}
`
	specs := specsWith(map[string]string{
		"manifest.yaml":         strings.Replace(offFrontendManifest, "backend:", "backend:\n  controller: opencli", 1),
		"shop/api/opencli.yaml": contract,
		"shop/features.yaml":    strings.NewReplacer("GET /health", "shop health", "POST /login", "shop sign-in").Replace(goodFeatures),
		"shop/api/openapi.yaml": "broken: [",
		"shop/tests/smoke.hurl": "not Hurl",
	})
	empty := writeTree(t, map[string]string{"manifest.yaml": specs["manifest.yaml"]})
	if ds := yongol.ParseAll(empty).ParseDiagnostics; len(ds) != 1 || ds[0].Code != opencli.CodeRead {
		t.Fatalf("empty CLI project: %v", ds)
	}
	dir := writeTree(t, specs)
	fs := yongol.ParseAll(dir)
	app := fs.Apps["shop"]
	if app.OpenAPI != nil || app.OpenCLI == nil || len(app.HurlFiles) > 0 || app.Presences[yongol.KindOpenCLI] != yongol.SSOTPopulated {
		t.Fatalf("app=%+v diags=%v", app, fs.ParseDiagnostics)
	}
	if ds := checkAll(fs, ""); len(ds) > 0 {
		t.Fatalf("check: %v", ds)
	}
	if ds := checkOpenCLI(dir, true, checkOptions{}); len(ds) > 0 {
		t.Fatalf("specs: %v", ds)
	}
	if ds := checkOpenCLI(filepath.Join(dir, "shop", "api", "opencli.yaml"), false, checkOptions{}); len(ds) > 0 {
		t.Fatalf("file: %v", ds)
	}
	if ds := checkFeatures(dir, true, checkOptions{}); len(ds) > 0 {
		t.Fatalf("features: %v", ds)
	}
	base := specs["manifest.yaml"]
	specs["manifest.yaml"] = strings.Replace(base, "enabled: false", "enabled: true", 1)
	if ds := checkAll(yongol.ParseAll(writeTree(t, specs)), ""); len(ds) != 1 || ds[0].Code != "MFV-076" {
		t.Fatalf("frontend should have one root error: %v", ds)
	}
	specs["manifest.yaml"] = base
	specs["shop/api/opencli.yaml"] = strings.Replace(contract, "shop health: {kind: action}", "shop health: {kind: action, args: [{name: catalog, type: string}]}", 1)
	if ds := checkAll(yongol.ParseAll(writeTree(t, specs)), ""); len(ds) != 0 {
		t.Fatalf("catalog is a normal input outside diagnostic commands: %v", ds)
	}
	features := specs["shop/features.yaml"]
	specs["shop/features.yaml"] = strings.Replace(features, "path: shop health", "path: shop health\n        diagnostics: [{code: G1, severity: guidance, summary: Guide}]", 1)
	if ds := checkAll(yongol.ParseAll(writeTree(t, specs)), ""); len(ds) != 1 || ds[0].Code != opencli.CodeCommand {
		t.Fatalf("catalog collision: %v", ds)
	}
	specs["shop/features.yaml"] = features
	specs["shop/api/opencli.yaml"] = strings.Replace(contract, "x-tangdown: Login", "x-tangdown: Absent", 1)
	bad := yongol.ParseAll(writeTree(t, specs))
	got := codesText(checkAll(bad, ""))
	if !strings.Contains(got, opencli.CodeFeature) || !strings.Contains(got, opencli.CodeEndpoint) {
		t.Errorf("wrong binding: %s", got)
	}
}
