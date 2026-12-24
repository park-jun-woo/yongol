//ff:func feature=features type=test control=iteration dimension=1
//ff:what movedPath — features[i]는 번호를 밀고, 버린 테이블 아래 경로는 false, 그 밖은 그대로
package features

import "testing"

func TestMovedPath(t *testing.T) {
	dups := map[string]bool{"posts": true}
	for _, c := range []struct {
		in   string
		want string
		ok   bool
	}{
		{"features[0]", "features[3]", true},
		{"features[12].ops[1].data.posts", "features[15].ops[1].data.posts", true},
		{"features", "features", true},
		{"tables.posts", "tables.posts", false},
		{"tables.posts.states[0]", "tables.posts.states[0]", false},
		{"tables.users.name", "tables.users.name", true},
		{"tables", "tables", true},
		{"", "", true},
	} {
		if got, ok := movedPath(c.in, 3, dups); got != c.want || ok != c.ok {
			t.Errorf("%q: %q %v", c.in, got, ok)
		}
	}
}
