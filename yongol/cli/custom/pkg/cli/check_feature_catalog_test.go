//ff:func feature=cli type=test control=iteration dimension=1
//ff:what checkFeatureCatalog — app 폴더 밖 카탈로그는 Check만(잠금 무시), app 폴더 카탈로그는 그 app 폴더 잠금 대조, 파싱 실패는 그 진단만
package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestCheckFeatureCatalog(t *testing.T) {
	good, err := os.ReadFile(featuresTestdata)
	if err != nil {
		t.Fatal(err)
	}
	loose := writeTree(t, map[string]string{"features.yaml": string(good), ".yongol": "x: ["})
	app := writeTree(t, map[string]string{"manifest.yaml": goodManifest, "shop/features.yaml": string(good), "shop/.yongol": "hashes:\n  features.yaml: x\n"})
	broken := writeTree(t, map[string]string{"features.yaml": "x: ["})
	for _, c := range []struct {
		path  string
		isDir bool
		code  string
	}{
		{filepath.Join(loose, "features.yaml"), false, ""},
		{filepath.Join(app, "shop"), true, features.CodeLockUnapproved},
		{filepath.Join(app, "shop", "features.yaml"), false, features.CodeLockUnapproved},
		{filepath.Join(broken, "features.yaml"), false, features.CodeSyntax},
	} {
		if got := firstCheck(checkFeatureCatalog(c.path, c.isDir)); got != c.code {
			t.Errorf("%s: %q, want %q", c.path, got, c.code)
		}
	}
}
