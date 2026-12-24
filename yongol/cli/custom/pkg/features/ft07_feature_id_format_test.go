//ff:func feature=features type=test control=sequence
//ff:what FTV-006 — snake_case가 아닌 feature id(대문자, 하이픈, 숫자 시작)를 찾는다, 빈 id와 맞는 id는 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt07FeatureIDFormat(t *testing.T) {
	doc := mustParse(t, `features:
  - id: post_image2
  - id: ""
  - id: Post
  - id: post-image
  - id: 2post
`)
	got := ft07FeatureIDFormat(doc)
	expectFindings(t, got, "features[2].id", "features[3].id", "features[4].id")
	if !strings.Contains(got[0].Message, `"Post"`) {
		t.Errorf("message: %q", got[0].Message)
	}
}
