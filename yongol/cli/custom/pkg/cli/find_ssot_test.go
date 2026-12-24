//ff:func feature=cli type=test control=iteration dimension=1
//ff:what findSSOT — 열 이름 모두 찾고 모르는 이름은 nil
package cli

import "testing"

func TestFindSSOT(t *testing.T) {
	for _, name := range []string{"features", "manifest", "hurl", "style", "stml", "openapi", "opencli", "asyncapi", "tangdown", "ddl", "models"} {
		if s := findSSOT(name); s == nil || s.Name != name {
			t.Errorf("%s: %v", name, s)
		}
	}
	if len(ssots) != 11 || findSSOT("ssac") != nil {
		t.Errorf("%d ssots", len(ssots))
	}
}
