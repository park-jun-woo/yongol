//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isFeatureFile — .feature(대소문자 무시)만 참
package hurl

import "testing"

func TestIsFeatureFile(t *testing.T) {
	for name, want := range map[string]bool{"login.feature": true, "LOGIN.Feature": true, "login.hurl": false, "feature": false, "a.features": false} {
		if got := isFeatureFile(name); got != want {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
}
