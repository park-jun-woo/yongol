//ff:func feature=cli type=test control=iteration dimension=1
//ff:what specsManifest — manifest 없음·파싱 실패는 빈 Manifest, 있으면 그 결정(features 경로 등)
package cli

import "testing"

func TestSpecsManifest(t *testing.T) {
	for _, dir := range []string{t.TempDir(), writeTree(t, map[string]string{"manifest.yaml": "x: ["})} {
		if m := specsManifest(dir); m.Features != "" || m.Metadata.Name != "" {
			t.Errorf("%s: %+v", dir, m)
		}
	}
	if m := specsManifest(writeTree(t, map[string]string{"manifest.yaml": goodManifest + "features: catalog/\n"})); m.Features != "catalog/" {
		t.Errorf("declared: %+v", m)
	}
}
