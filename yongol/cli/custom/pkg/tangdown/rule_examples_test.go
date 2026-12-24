//ff:func feature=tangdown type=test-helper control=iteration dimension=2
//ff:what ruleExamples — testdata 정상 예제(자원·흐름 문서)를 모두 읽어 Document로 돌려준다
package tangdown

import (
	"os"
	"testing"
)

// ruleExamples parses every example document under testdata: resource
// documents at services/<table>.md, flow documents at services/<feature>/<Op>.md.
// All of them are clean profile documents.
func ruleExamples(t *testing.T) []*Document {
	t.Helper()
	layouts := []struct {
		pattern string
		kind    Kind
	}{
		{"testdata/*/services/*.md", KindResource},
		{"testdata/*/services/*/*.md", KindFlow},
	}
	var out []*Document
	for _, l := range layouts {
		files := ruleGlob(t, l.pattern)
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, mustDoc(t, f, l.kind, string(src)))
		}
	}
	return out
}
