//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what AppName — kebab이고 예약 이름이 아니면 "", 아니면 이유
package manifest

import "testing"

func TestAppName(t *testing.T) {
	for name, ok := range map[string]bool{
		"admin": true, "public": true, "back-office": true, "app2": true,
		"Admin": false, "back_office": false, "-a": false, "a--b": false, "2app": false,
		"dbs": false, "internal": false, "backend": false, "frontend": false, "features": false, "metadata": false,
	} {
		if got := AppName(name) == ""; got != ok {
			t.Errorf("AppName(%q) ok = %v, want %v (%q)", name, got, ok, AppName(name))
		}
	}
}
