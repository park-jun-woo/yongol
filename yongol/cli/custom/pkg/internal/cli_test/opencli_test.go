//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestOpenCLI — OpenCLI 프로젝트 선택, 교차 진단 및 매뉴얼 출력 동작
package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenCLI(t *testing.T) {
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

	delete(specs, "dbs/main/models/user/users.sql")
	specs["shop/features.yaml"] = strings.Replace(specs["shop/features.yaml"], "path: shop health", "path: shop health\n        diagnostics: [{code: G1, severity: guidance, summary: Guide}]", 1)
	good := writeTree(t, specs)
	specs["shop/api/opencli.yaml"] = strings.Replace(contract, "x-tangdown: Login", "x-tangdown: Absent", 1)
	wrong := writeTree(t, specs)
	specs["shop/api/opencli.yaml"] = contract
	specs["manifest.yaml"] = strings.Replace(specs["manifest.yaml"], "enabled: false", "enabled: true", 1)
	frontend := writeTree(t, specs)
	mockTidy(t, false)
	arts := t.TempDir()
	manual := filepath.Join(t.TempDir(), "docs", "manual.md")
	for _, c := range []struct {
		args []string
		code int
		out  string
	}{
		{[]string{"opencli", "check", good}, exitOK, "check 0, lint 0"},
		{[]string{"opencli", "check", filepath.Join(good, "shop", "api", "opencli.yaml")}, exitOK, "check 0, lint 0"},
		{[]string{"check", wrong}, exitCheck, "OCTGV-001"},
		{[]string{"check", frontend}, exitCheck, "MFV-076"},
		{[]string{"gen", good, arts, "--out", manual}, exitOK, "check 0, lint 0"},
	} {
		var stdout, stderr bytes.Buffer
		code := run(t, c.args, &stdout, &stderr)
		if code != c.code || !strings.Contains(stdout.String(), c.out) || stderr.Len() != 0 {
			t.Errorf("%v: %d %s %s", c.args, code, stdout.String(), stderr.String())
		}
	}
	md, err := os.ReadFile(manual)
	if err != nil || !bytes.Contains(md, []byte("G1")) {
		t.Errorf("manual: %q %v", md, err)
	}
	original, err := os.ReadFile(filepath.Join(arts, "shop-manual.md"))
	if err != nil || !bytes.Equal(original, md) {
		t.Errorf("export: %v", err)
	}
}
