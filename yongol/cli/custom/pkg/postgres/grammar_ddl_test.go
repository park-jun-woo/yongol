//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what GrammarDDL — 문법서의 바른 예(sql ok 블록)를 폴더에 써서 ParseDir 하면 진단이 하나도 없다
package postgres

import "testing"

func TestGrammarDDL(t *testing.T) {
	blocks := okBlocks(GrammarDDL)
	if len(blocks) == 0 {
		t.Fatal("GRAMMAR_DDL.md has no ok block")
	}
	for _, dir := range okBlockDirs(t, blocks) {
		tables, diags := ParseDir(dir)
		if len(tables) == 0 || len(diags) != 0 {
			t.Errorf("%s: %d tables, diagnostics %v", dir, len(tables), diags)
		}
	}
}
