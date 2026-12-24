//ff:func feature=features type=test control=sequence
//ff:what FTL-001 — 앞 feature와 같은 이름을 쓰는 feature를 찾고, 빈 이름의 되풀이는 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt21DuplicateFeatureName(t *testing.T) {
	doc := mustParse(t, `features:
  - id: post
    name: 판매글
  - id: account
    name: 계정
  - id: post_admin
    name: 판매글
  - id: blank1
  - id: blank2
`)
	got := ft21DuplicateFeatureName(doc)
	expectFindings(t, got, "features[2].name")
	if !strings.Contains(got[0].Message, `feature name "판매글" is also used by feature "post"`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
