//ff:func feature=tangdown type=test-helper control=iteration dimension=1
//ff:what pairDocs — 두 표면의 Set이 문서 수가 같고 문서마다 AST(위치 빼고, tangeul.EqualIgnoringLine)와 주제 줄이 같은지 본다
package tangdown

import (
	"github.com/tangine/tangcore/go/pkg/tangeul"
	"testing"
)

// pairDocs fails t unless ko and en hold the same number of documents and
// each pair has an equal AST apart from its path and source positions
// (tangeul.EqualIgnoringLine: the surfaces differ in columns) and the same
// subject line.
func pairDocs(t *testing.T, ko, en *Set) {
	t.Helper()
	if len(ko.Docs) == 0 || len(ko.Docs) != len(en.Docs) {
		t.Fatalf("%d ko docs, %d en docs", len(ko.Docs), len(en.Docs))
	}
	for i := range ko.Docs {
		a, b := *ko.Docs[i].AST, *en.Docs[i].AST
		a.Path, b.Path = "", ""
		if !tangeul.EqualIgnoringLine(&a, &b) || ko.Docs[i].AST.SubjectSpan.Line != en.Docs[i].AST.SubjectSpan.Line {
			t.Errorf("%s parses differently in en", ko.Docs[i].Path)
		}
	}
}
