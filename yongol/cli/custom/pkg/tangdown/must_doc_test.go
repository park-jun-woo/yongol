//ff:func feature=tangdown type=test-helper control=sequence
//ff:what mustDoc — 한국어 TANGDOWN 원문을 파싱해 Document를 돌려준다(파싱 진단이 있으면 시험 실패)
package tangdown

import "testing"

// mustDoc parses src as a document of kind at path and fails the test on
// any parse diagnostic.
func mustDoc(t *testing.T, path string, kind Kind, src string) *Document {
	t.Helper()
	d, diags := Parse(path, []byte(src), kind, "ko")
	if len(diags) > 0 || d.AST == nil {
		t.Fatalf("parse %s: %v", path, diags)
	}
	return d
}
