//ff:func feature=features type=test control=iteration dimension=1
//ff:what isYAMLFile — .yaml만 참, .yml·대문자 확장자·다른 확장자·확장자 없음은 거짓
package features

import "testing"

func TestIsYAMLFile(t *testing.T) {
	for name, want := range map[string]bool{"a.yaml": true, "b.yml": false, "c.YAML": false, "d.json": false, "e": false, "f.yaml.bak": false} {
		if got := isYAMLFile(name); got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
