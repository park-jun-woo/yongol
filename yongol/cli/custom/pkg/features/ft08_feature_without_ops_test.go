//ff:func feature=features type=test control=sequence
//ff:what FTV-007 — ops가 없거나 빈 feature를 찾고 id를 메시지에 싣는다, op가 있는 feature는 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt08FeatureWithoutOps(t *testing.T) {
	doc := mustParse(t, `features:
  - id: post
    ops:
      - op: CreatePost
  - id: draft
  - id: empty
    ops: []
`)
	got := ft08FeatureWithoutOps(doc)
	expectFindings(t, got, "features[1]", "features[2]")
	if !strings.Contains(got[0].Message, `feature "draft" has no ops`) {
		t.Errorf("message: %q", got[0].Message)
	}
}
