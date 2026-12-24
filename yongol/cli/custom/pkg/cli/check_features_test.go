//ff:func feature=cli type=test control=iteration dimension=1
//ff:what checkFeatures — 파일, specs 폴더(app마다), app 폴더, manifest가 지정한 카탈로그 폴더(잠금은 app 폴더), 파싱 실패, manifest 없으면 잠금 없음, manifest 없는 폴더는 features 폴더(sqlc.yaml이 문법 위반), 옛 roles 키, 검사 진단이 있으면 잠금 생략, 잠금 파싱 실패, 잠금 대조
package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestCheckFeatures(t *testing.T) {
	good, err := os.ReadFile(featuresTestdata)
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := features.Parse("f", good)
	lock := string(features.MarshalLock(features.Hash(doc)))
	twice := "tables: {}\nfeatures:\n  - {id: a, name: A, desc: d, ops: [{op: A, path: GET /a, desc: d}]}\n  - {id: a, name: B, desc: d, ops: [{op: B, path: GET /b, desc: d}]}\n"
	for _, c := range []struct {
		name   string
		files  map[string]string
		target string // path below the tree root; "" is the root
		dir    bool
		code   string // first code, "" for none
	}{
		{"file", map[string]string{"features.yaml": string(good)}, "features.yaml", false, ""},
		{"specs dir", map[string]string{"manifest.yaml": goodManifest, "shop/features.yaml": string(good)}, "", true, ""},
		{"specs dir, one app broken", map[string]string{"manifest.yaml": goodManifest, "admin/features.yaml": "x: [", "shop/features.yaml": string(good)}, "", true, features.CodeSyntax},
		{"app dir", map[string]string{"manifest.yaml": goodManifest, "shop/features.yaml": string(good)}, "shop", true, ""},
		{"parse", map[string]string{"features.yaml": "x: ["}, "features.yaml", false, features.CodeSyntax},
		{"roles key", map[string]string{"features.yaml": "roles: []\n" + string(good)}, "features.yaml", false, features.CodeUnknownKey},
		{"no specs, no lock", map[string]string{"features.yaml": string(good), ".yongol": "x: ["}, "features.yaml", false, ""},
		{"folder without manifest", map[string]string{"features.yaml": string(good), "sqlc.yaml": "version: \"2\"\n"}, "", true, features.CodeUnknownKey},
		{"check skips lock", map[string]string{"manifest.yaml": goodManifest, "shop/features.yaml": twice, "shop/.yongol": "bad"}, "shop/features.yaml", false, features.CodeFTV005},
		{"lock parse", map[string]string{"manifest.yaml": goodManifest, "shop/features.yaml": string(good), "shop/.yongol": "x: ["}, "shop/features.yaml", false, features.CodeSyntax},
		{"lock ok", map[string]string{"manifest.yaml": goodManifest, "shop/features.yaml": string(good), "shop/.yongol": lock}, "", true, ""},
		{"lock changed", map[string]string{"manifest.yaml": goodManifest, "shop/features.yaml": string(good), "shop/.yongol": "hashes:\n  features.yaml: x\n"}, "", true, features.CodeLockUnapproved},
		{"manifest folder", map[string]string{"manifest.yaml": goodManifest + "features: catalog/\n", "shop/catalog/all.yaml": string(good), "shop/.yongol": lock, "shop/tests/a.hurl": "GET /\n"}, "", true, ""},
		{"manifest folder missing", map[string]string{"manifest.yaml": goodManifest + "features: catalog/\n", "shop/tests/a.hurl": "GET /\n"}, "", true, features.CodeRead},
	} {
		dir := writeTree(t, c.files)
		path := filepath.Join(dir, c.target)
		diags := checkFeatures(path, c.dir, checkOptions{})
		if got := firstCheck(diags); got != c.code {
			t.Errorf("%s: %v", c.name, diags)
		}
	}
}
