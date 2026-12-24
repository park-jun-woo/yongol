//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what Grammar — GRAMMAR.md의 바른 예(ok 블록)가 하나 이상이고 모두 Parse에서 진단 없이 항목을 낸다
package hurl

import (
	"cmp"
	"testing"
)

func TestGrammar(t *testing.T) {
	blocks := okBlocks(Grammar)
	if len(blocks) == 0 {
		t.Fatal("GRAMMAR.md has no ok block")
	}
	for i, b := range blocks {
		path := cmp.Or(b[0], "tests/example.hurl")
		f, diags := Parse(path, []byte(b[1]))
		if len(diags) != 0 || len(f.Entries) == 0 {
			t.Errorf("ok block %d (%s): %d entries, diagnostics %v\n%s", i, path, len(f.Entries), diags, b[1])
		}
	}
}
