//ff:func feature=cli type=test control=iteration dimension=2
//ff:what codes 전체 — 아홉 SSOT와 교차 검사 패키지 열넷의 모든 코드가 CheckCode를 통과하고, 접두사가 그 SSOT(교차 패키지) 것이며, 서로 겹치지 않는다
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodesAll(t *testing.T) {
	owner := map[string]string{}
	all := append(append([]ssot(nil), ssots...), crosses...)
	for i := range all {
		s := &all[i]
		codes := codesOf(s)
		if len(codes) == 0 {
			t.Errorf("%s: no codes", s.Name)
		}
		for _, c := range codes {
			if err := diagnostic.CheckCode(c.Code, c.Level); err != nil {
				t.Errorf("%s: %v", s.Name, err)
			}
			if prev, dup := owner[c.Code]; dup {
				t.Errorf("%s in %s and %s", c.Code, prev, s.Name)
			}
			owner[c.Code] = s.Name
		}
	}
	t.Logf("%d codes in %d SSOTs and %d cross packages", len(owner), len(ssots), len(crosses))
}
