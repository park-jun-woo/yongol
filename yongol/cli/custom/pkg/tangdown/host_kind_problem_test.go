//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what hostKindProblem — 모델 함수 종류를 가르고 그 밖의 패키지(Funcs는 YGV-034 몫)는 넘긴다
package tangdown

import (
	"strings"
	"testing"
)

func TestHostKindProblem(t *testing.T) {
	cases := []struct {
		ref  HostRef
		want string
	}{
		{HostRef{Package: pathModel, Name: "GetX", Kind: HostRule}, "the database is reached only through do"},
		{HostRef{Package: pathModel, Name: "GetX", Kind: HostDo}, ""},
		{HostRef{Package: "pkg/ext", Name: "F", Kind: HostRule}, ""},
		{HostRef{Package: pathQueue, Name: "Teapot", Kind: HostRule}, ""},
	}
	for _, c := range cases {
		got := hostKindProblem(c.ref)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("hostKindProblem(%+v) = %q, want %q", c.ref, got, c.want)
		}
	}
}
