//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isHurlFile — .hurl 확장자(대소문자 무시)만 참, 다른 확장자·확장자 없는 이름은 거짓
package hurl

import "testing"

func TestIsHurlFile(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"a.hurl", true},
		{"A.HURL", true},
		{"a.Hurl", true},
		{".hurl", true},
		{"dir/a.b.hurl", true},
		{"a.hurl.bak", false},
		{"a.hur", false},
		{"hurl", false},
		{"ahurl", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isHurlFile(c.name); got != c.want {
			t.Errorf("isHurlFile(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}
