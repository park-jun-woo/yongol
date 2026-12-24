//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what hostPath — {{host}}로 시작하면 "?"·"#" 앞 경로(자리표시자는 {{이름}}), 다른 시작·함수·빈 URL은 거짓
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

func TestHostPath(t *testing.T) {
	cases := []struct {
		url, want string
		ok        bool
	}{
		{"{{host}}/posts/{{id}}/x?y={{z}}", "/posts/{{id}}/x", true},
		{"{{host}}/a#frag", "/a", true},
		{"{{host}}", "", true},
		{"http://{{host}}/a", "", false},
		{"{{base}}/a", "", false},
		{"{{newUuid}}/a", "", false},
	}
	for _, c := range cases {
		f := parseHurl(t, "tests/a.hurl", "GET "+c.url+"\n")
		got, ok := hostPath(f.Entries[0].Request.URL)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: %q %v", c.url, got, ok)
		}
	}
	if _, ok := hostPath(hurl.Template{}); ok {
		t.Error("empty url")
	}
}
