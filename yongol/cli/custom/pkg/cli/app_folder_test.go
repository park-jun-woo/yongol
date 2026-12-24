//ff:func feature=cli type=test control=iteration dimension=1
//ff:what appFolder — specs 아래 app 폴더 안 경로는 그 app 폴더, specs 바로 아래 파일·specs 없음은 ""
package cli

import (
	"path/filepath"
	"testing"
)

func TestAppFolder(t *testing.T) {
	specs := writeTree(t, map[string]string{"manifest.yaml": goodManifest, "shop/catalog/a.yaml": ""})
	loose := writeTree(t, map[string]string{"cat/a.yaml": ""})
	shop := filepath.Join(specs, "shop")
	for _, c := range []struct{ path, want string }{
		{filepath.Join(shop, "features.yaml"), shop},
		{filepath.Join(shop, "catalog", "a.yaml"), shop},
		{filepath.Join(specs, "features.yaml"), ""},
		{filepath.Join(loose, "cat", "a.yaml"), ""},
	} {
		if got := appFolder(c.path); got != c.want {
			t.Errorf("%s: %q, want %q", c.path, got, c.want)
		}
	}
}
