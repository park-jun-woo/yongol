//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what sameRoute — 글자 마디와 이름 같은 매개변수 마디만 같고, 마지막 슬래시·이름·꼴이 다르면 다르다
package oatg

import "testing"

func TestSameRoute(t *testing.T) {
	for _, c := range []struct {
		page, api string
		want      bool
	}{
		{"/", "/", true},
		{"/post", "/post", true},
		{"/post/:id", "/post/{id}", true},
		{"/post/:id", "/post/{postId}", false},
		{"/post/:id", "/post/:id", false},
		{"/post/{id}", "/post/{id}", false},
		{"/post/id", "/post/{id}", false},
		{"/post/", "/post", false},
		{"/post", "/post/", false},
		{"/post/", "/post/", true},
		{"/Post", "/post", false},
		{"/api/post", "/post", false},
	} {
		if got := sameRoute(c.page, c.api); got != c.want {
			t.Errorf("%s %s: %v", c.page, c.api, got)
		}
	}
}
