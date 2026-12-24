//ff:func feature=features type=test control=sequence
//ff:what FTV-001 — 다른 feature에서 같은 op를 다시 적으면 둘째 자리에서 찾고 첫 줄 번호(폴더면 다른 파일:줄)를 알린다, 빈 op는 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestFt01DuplicateOp(t *testing.T) {
	doc := mustParse(t, `features:
  - id: a
    ops:
      - op: CreatePost
      - op: ""
      - op: ""
  - id: b
    ops:
      - op: ListPosts
      - op: CreatePost
      - op: CreatePost
`)
	got := ft01DuplicateOp(doc)
	expectFindings(t, got, "features[1].ops[1].op", "features[1].ops[2].op")
	if got[1].Message != got[0].Message {
		t.Fatalf("third occurrence lost the first declaration: %s", got[1].Message)
	}
	if !strings.Contains(got[0].Message, `"CreatePost"`) || !strings.Contains(got[0].Message, "first at line 4") {
		t.Errorf("message: %q", got[0].Message)
	}
	expectFindings(t, ft01DuplicateOp(mustParse(t, exampleFeatures())))

	// across the files of a folder, the message names the other file
	folder, _ := ParsePath(writeFiles(t, map[string]string{"a.yaml": "features:\n  - id: a\n    ops:\n      - op: CreatePost\n", "b.yaml": "features:\n  - id: b\n    ops:\n      - op: CreatePost\n"}))
	got = ft01DuplicateOp(folder)
	expectFindings(t, got, "features[1].ops[0].op")
	if !strings.Contains(got[0].Message, "a.yaml:4)") {
		t.Errorf("message: %q", got[0].Message)
	}
}
