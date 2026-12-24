//ff:func feature=features type=test control=sequence
//ff:what FTV-005 — 같은 feature id를 다시 쓰면 둘째 자리에서 찾고 첫 줄 번호(폴더면 다른 파일:줄)를 알린다, 빈 id는 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt06DuplicateFeatureID(t *testing.T) {
	doc := mustParse(t, `features:
  - id: ""
  - id: post
  - id: ""
  - id: account
  - id: post
`)
	got := ft06DuplicateFeatureID(doc)
	expectFindings(t, got, "features[4].id")
	if !strings.Contains(got[0].Message, `"post"`) || !strings.Contains(got[0].Message, "first at line 3") {
		t.Errorf("message: %q", got[0].Message)
	}

	// across the files of a folder, the message names the other file
	folder, _ := ParsePath(writeFiles(t, map[string]string{"a.yaml": "features:\n  - id: post\n", "b/c.yaml": "features:\n  - id: post\n"}))
	got = ft06DuplicateFeatureID(folder)
	expectFindings(t, got, "features[1].id")
	if !strings.Contains(got[0].Message, "a.yaml:2)") {
		t.Errorf("message: %q", got[0].Message)
	}
}
