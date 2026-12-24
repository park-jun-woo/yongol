//ff:func feature=generate type=test control=iteration dimension=1
//ff:what appPkg 시험 — 한 단어는 그대로, kebab은 '-'를 뺀다
package generate

import "testing"

func TestAppPkg(t *testing.T) {
	for in, want := range map[string]string{"admin": "admin", "public-site": "publicsite", "a-b-c2": "abc2"} {
		if got := appPkg(in); got != want {
			t.Errorf("appPkg(%q) = %q, want %q", in, got, want)
		}
	}
}
