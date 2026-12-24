//ff:func feature=style type=test control=iteration dimension=1
//ff:what Grammar 시험 — 문법서의 ok 블록(블록마다 앱 폴더 하나)이 ParseDir·Check에서 check 진단 0이다
package style

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestGrammar(t *testing.T) {
	groups := grammarGroups(Grammar)
	if len(groups) < 4 {
		t.Fatalf("%d ok block groups in GRAMMAR.md", len(groups))
	}
	for i, files := range groups {
		set, diags := ParseDir(rbWriteSpecs(t, files), Layout{})
		if diagnostic.Generable(diags) {
			diags = append(diags, Check(set)...)
		}
		if !diagnostic.Generable(diags) || testing.Verbose() {
			t.Logf("group %d %v: %v", i, sortedKeys(files), diags)
		}
		if !diagnostic.Generable(diags) {
			t.Errorf("group %d has check diagnostics", i)
		}
	}
}
