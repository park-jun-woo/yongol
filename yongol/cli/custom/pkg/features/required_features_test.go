//ff:func feature=features type=test control=sequence
//ff:what requiredFeatures — feature마다 빈 id·name·desc를 순서대로 찾는다, 다 적힌 feature는 발견 0
package features

import "testing"

func TestRequiredFeatures(t *testing.T) {
	doc := mustParse(t, `features:
  - id: post
    name: 판매글
    desc: 올린다
  - name: 계정
  - id: draft
`)
	got := requiredFeatures(doc)
	expectFindings(t, got, "features[1].id", "features[1].desc", "features[2].name", "features[2].desc")
	if got[0].Message != "feature id is required" {
		t.Errorf("message: %q", got[0].Message)
	}
}
