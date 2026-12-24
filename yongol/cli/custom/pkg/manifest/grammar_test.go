//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what Grammar — 문법서의 바른 예(ok 블록)마다 CLI와 같은 경로(specs 폴더에 써서 ParseDir, 진단 없으면 Check)에서 진단이 하나도 없다(check·lint 모두)
package manifest

import "testing"

func TestGrammar(t *testing.T) {
	blocks := okBlocks(Grammar)
	if len(blocks) < 3 {
		t.Fatalf("GRAMMAR.md has %d ok blocks, want at least 3", len(blocks))
	}
	for i, src := range blocks {
		if diags := specsDiags(t, src); len(diags) != 0 {
			t.Errorf("ok block %d: %v", i, diags)
		}
	}
}
