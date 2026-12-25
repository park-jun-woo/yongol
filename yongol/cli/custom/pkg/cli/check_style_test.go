//ff:func feature=cli type=test control=sequence
//ff:what checkStyle — 파싱 실패면 검사 생략, 파싱되면 Check와 Build(CLI 없으면 CSL-007 lint, 잘못된 CLI는 CSV-012). specs 폴더면 app 폴더마다, app 폴더면 그 app만. frontend.enabled: false면 깨진 시트가 있어도 진단 0
package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckStyle(t *testing.T) {
	bad := writeTree(t, map[string]string{"style.css": "@media x {}\n"})
	if diags := checkStyle(filepath.Join(bad, "style.css"), false, checkOptions{}); len(diags) != 1 || diags[0].Code != style.CodeStatement {
		t.Errorf("parse: %v", diags)
	}
	sheet := "@import \"tailwindcss\";\n"
	specs := writeTree(t, map[string]string{"manifest.yaml": appsManifest, "admin/style.css": sheet, "admin/frontend/index.html": "<main></main>\n", "shop/style.css": sheet, "shop/frontend/index.html": "<main></main>\n"})
	diags := checkStyle(specs, true, checkOptions{})
	if !diagnostic.Generable(diags) || strings.Count(codesText(diags), style.CodeBuildSkipped) != 2 {
		t.Errorf("specs, no CLI: %v", diags)
	}
	diags = checkStyle(filepath.Join(specs, "admin"), true, checkOptions{})
	if !diagnostic.Generable(diags) || strings.Count(codesText(diags), style.CodeBuildSkipped) != 1 {
		t.Errorf("app folder, no CLI: %v", diags)
	}
	diags = checkStyle(specs, true, checkOptions{Tailwind: filepath.Join(bad, "no-such-cli")})
	if diagnostic.Generable(diags) {
		t.Errorf("bad CLI: %v", diags)
	}
	off := writeTree(t, map[string]string{"manifest.yaml": offManifest, "shop/style.css": "@media x {}\n"})
	mixed := writeTree(t, map[string]string{
		"manifest.yaml":          strings.Replace(goodManifest, "backend:", "backend:\n  controller: [opencli, openapi]", 1),
		"shop/api/openapi.yaml":  "openapi: 3.0.0\n",
		"shop/style.css":         sheet,
		"tools/api/opencli.yaml": "opencliVersion: 1.0.0-alpha.16\n",
	})
	if ds := checkStyle(mixed, true, checkOptions{}); !diagnostic.Generable(ds) || strings.Count(codesText(ds), style.CodeBuildSkipped) != 1 {
		t.Errorf("only the HTTP app needs a sheet: %v", ds)
	}
	if diags := checkStyle(off, true, checkOptions{}); len(diags) != 0 {
		t.Errorf("frontend off: %v", diags)
	}
}
