//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what requiredRoleProblem — 역할 id 꼴(예약 signed·admin 포함)은 "", "*"는 signed 안내, guest는 로그인하지 않는다는 까닭, 그 밖의 꼴은 역할 id가 아니라는 까닭
package manifest

import (
	"strings"
	"testing"
)

func TestRequiredRoleProblem(t *testing.T) {
	for in, want := range map[string]string{
		"signed":     "",
		"admin":      "",
		"shop_owner": "",
		"*":          "write signed",
		"guest":      "not signed in",
		"Admin":      `"Admin" is not a role id`,
		"":           `"" is not a role id`,
	} {
		got := requiredRoleProblem(in)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
