//ff:func feature=cli type=test control=iteration dimension=1
//ff:what readFeatures — app 폴더(부모에 manifest.yaml)는 manifest features 지정(없으면 features.yaml)을, 그 밖의 폴더·파일은 그 자체를 카탈로그로 읽고 잠금 자리(app 폴더, 없으면 "")를 정한다
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadFeatures(t *testing.T) {
	good, err := os.ReadFile(featuresTestdata)
	if err != nil {
		t.Fatal(err)
	}
	split := writeTree(t, map[string]string{"manifest.yaml": goodManifest + "features: catalog/\n", "shop/catalog/all.yaml": string(good)})
	specsDefault := writeTree(t, map[string]string{"manifest.yaml": goodManifest, "shop/features.yaml": string(good)})
	legacy := writeTree(t, map[string]string{"features.yaml": string(good)})
	loose := writeTree(t, map[string]string{"cat/a.yaml": string(good)})
	splitApp, defaultApp := filepath.Join(split, "shop"), filepath.Join(specsDefault, "shop")
	for _, c := range []struct {
		path string
		dir  bool
		app  string
	}{
		{splitApp, true, splitApp},
		{filepath.Join(splitApp, "catalog"), true, splitApp},
		{filepath.Join(splitApp, "catalog", "all.yaml"), false, splitApp},
		{defaultApp, true, defaultApp},
		{filepath.Join(defaultApp, "features.yaml"), false, defaultApp},
		{legacy, true, ""},
		{filepath.Join(legacy, "features.yaml"), false, ""},
		{filepath.Join(loose, "cat"), true, ""},
	} {
		doc, diags, app := readFeatures(c.path, c.dir)
		if len(diags) != 0 || doc == nil || len(doc.Features) == 0 || app != c.app {
			t.Errorf("%s: %v %q", c.path, diags, app)
		}
	}
}
