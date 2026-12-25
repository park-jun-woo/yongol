//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what pathCovers — 같은 글자나 {변수} 자리의 한 조각이면 참, 빈 조각·여러 조각·끝의 /·대소문자가 다르면 거짓
package openapi

import "testing"

func TestPathCovers(t *testing.T) {
	for _, c := range []struct {
		key, path string
		want      bool
	}{
		{"/", "/", true},
		{"/a", "/a", true},
		{"/a", "/a/", false},
		{"/a", "/A", false},
		{"/a.b", "/axb", false},
		{"/{id}", "/", false},
		{"/{id}", "/a", true},
		{"/{id}", "/a/b", false},
		{"/{id}/", "/a/", true},
		{"/a/{id}/c/{n}", "/a/b/c/d", true},
		{"/f/{name}.json", "/f/a.json", true},
		{"/f/{name}.json", "/f/.json", false},
	} {
		if got := pathCovers(c.key, c.path); got != c.want {
			t.Errorf("pathCovers(%s, %s) = %v", c.key, c.path, got)
		}
	}
}
