//ff:func feature=generate type=test control=iteration dimension=1
//ff:what pathCovered 시험 — 같은 경로, 위 폴더, "./"·끝 "/" 표기는 덮고 이름만 앞이 같은 폴더는 덮지 않는지
package generate

import "testing"

func TestPathCovered(t *testing.T) {
	cases := []struct {
		paths []string
		want  bool
	}{
		{[]string{"models/auth"}, true},
		{[]string{"./models/auth/"}, true},
		{[]string{"models"}, true},
		{[]string{"."}, true},
		{[]string{"models/aut"}, false},
		{[]string{"models/account"}, false},
		{nil, false},
		{[]string{"models/auth/sub"}, false},
		{[]string{"models/x/.."}, true},
		{[]string{"models/aut", "./models/auth"}, true},
	}
	if !pathCovered("models/auth/internal", []string{"models"}) {
		t.Fatal("missing ancestor")
	}
	for _, c := range cases {
		if got := pathCovered("models/auth", c.paths); got != c.want {
			t.Errorf("%q: %v, want %v", c.paths, got, c.want)
		}
	}
}
