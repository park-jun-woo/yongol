//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what matchRoute — segment 수가 같고 글자는 같아야, 매개변수는 무엇이든, 자리표시자 segment는 매개변수에만 맞고 맞은 글자 수를 센다
package huoa

import "testing"

func TestMatchRoute(t *testing.T) {
	cases := []struct {
		route, path string
		n           int
		ok          bool
	}{
		{"/posts/{id}", "/posts/42", 1, true},
		{"/posts/{id}", "/posts/{{id}}", 1, true},
		{"/posts/latest", "/posts/latest", 2, true},
		{"/posts/latest", "/posts/{{id}}", 0, false},
		{"/posts/latest", "/posts/u-{{id}}", 0, false},
		{"/posts/{id}", "/posts", 0, false},
		{"/posts", "/post", 0, false},
		{"/", "", 0, true},
	}
	for _, c := range cases {
		n, ok := matchRoute(c.route, splitPath(c.path))
		if n != c.n || ok != c.ok {
			t.Errorf("%s %s: %d %v", c.route, c.path, n, ok)
		}
	}
}
