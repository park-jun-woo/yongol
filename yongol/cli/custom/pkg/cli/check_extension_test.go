//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckExtension — 단독 검사가 상속한 사안과 앱 계약을 사용하고 다른 명세 진단은 섞지 않는다
package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckExtension(t *testing.T) {
	cli := strings.Replace(offFrontendManifest, "backend:", "backend:\n  controller: opencli", 1)
	const api = "base/shop/api/opencli.yaml"
	const features = "base/shop/features.yaml"
	const gate = "base/shop/services/health/Gate.md"
	const md = "app/shop/services/health/Health.md"
	files := map[string]string{
		"app/manifest.yaml": cli + "extends: ../base\n",
		gate:                "## tangdown:주제\n- 이 문서는 `health` 의 `Gate` 이다\n\n## tangdown:사안\n- `살아 있음` 의 경우를 정하라\n",
		md:                  goodHealth,
		api:                 "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Base, binary: base, version: \"1.0.0\"}\ncommands:\n  base health: {kind: action}\n",
		features:            strings.NewReplacer("GET /health", "base health", "POST /login", "base sign-in").Replace(goodFeatures),
	}
	opt := checkOptions{}
	root := filepath.Join(writeTree(t, files), "app")
	for _, path := range []string{root, filepath.Join(root, "shop")} {
		if ds := checkFeatures(path, true, opt); !diagnostic.Generable(ds) {
			t.Errorf("features %s: %v", path, ds)
		}
		if ds := checkOpenCLI(path, true, opt); !diagnostic.Generable(ds) {
			t.Errorf("opencli %s: %v", path, ds)
		}
		if ds := checkTangdown(path, true, opt); !diagnostic.Generable(ds) {
			t.Errorf("tangdown %s: %v", path, ds)
		}
	}
	files[gate] = strings.Replace(files[gate], "살아 있음", "미구현", 1)
	root = filepath.Join(writeTree(t, files), "app")
	if ds := checkTangdown(root, true, opt); !strings.Contains(codesText(ds), "TGV-009") {
		t.Errorf("missing implementation: %v", ds)
	}
	if ds := checkFeatures(root, true, opt); !diagnostic.Generable(ds) {
		t.Errorf("unrelated tangdown: %v", ds)
	}
	files[features] = "features: ["
	files[api] = "invalid: ["
	root = filepath.Join(writeTree(t, files), "app")
	if ds := checkFeatures(root, true, opt); codePrefix(firstCheck(ds)) != "FT" {
		t.Errorf("broken features: %v", ds)
	}
	if ds := checkOpenCLI(root, true, opt); codePrefix(firstCheck(ds)) != "OC" {
		t.Errorf("broken opencli: %v", ds)
	}
	if ds := checkTangdown(root, true, opt); !strings.Contains(codesText(ds), "TGV-009") || strings.Contains(codesText(ds), "OCP-") {
		t.Errorf("tangdown with other invalid specs: %v", ds)
	}
	files["app/manifest.yaml"] = cli + "extends: ../missing\n"
	root = filepath.Join(writeTree(t, files), "app")
	if ds := checkTangdown(filepath.Join(root, "shop/services/health/Health.md"), false, opt); firstCheck(ds) != manifest.CodeRead {
		t.Errorf("bad mount: %v", ds)
	}
	level := strings.Replace(goodHealth, "일반 규칙이다", "일반 규칙이다\n  2. `막힘` 은 실패를 보고하는 반박 규칙이다", 1)
	for _, manifest := range []string{cli, offFrontendManifest} {
		root := writeTree(t, map[string]string{"manifest.yaml": manifest, "shop/services/health/Health.md": level})
		ds := codesText(checkTangdown(root, true, opt))
		if strings.Contains(ds, "YGV-007") || !strings.Contains(ds, "TGV-027") {
			t.Errorf("expected only native graph validation: %s", ds)
		}
	}
}
