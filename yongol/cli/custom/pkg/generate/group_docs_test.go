//ff:func feature=generate type=test control=sequence
//ff:what groupDocs 시험 — services 기준 디렉터리(루트 ".")별 묶음, services 밖 상대 경로는 오류
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestGroupDocs(t *testing.T) {
	a, b, c := &tangdown.Document{Path: "/s/services/users.md"}, &tangdown.Document{Path: "/s/services/account/GetMe.md"}, &tangdown.Document{Path: "/s/services/account/DeleteMe.md"}
	groups, err := groupDocs([]*tangdown.Document{a, b, c}, "/s/services")
	if err != nil || len(groups) != 2 || groups["."][0] != a || len(groups["account"]) != 2 {
		t.Errorf("%v %v", groups, err)
	}
	if _, err := groupDocs([]*tangdown.Document{{Path: "x.md"}}, "/s/services"); err == nil {
		t.Error("relative path: want an error")
	}
}
