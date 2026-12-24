//ff:func feature=features type=test control=iteration dimension=1
//ff:what Grammar — 문법서의 ok 블록을 CLI와 같은 경로(Parse → Check, .yongol은 ParseLock)로 돌려 진단이 하나도 없는지 본다
package features

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestGrammar(t *testing.T) {
	blocks := okBlocks(Grammar)
	if len(blocks) == 0 {
		t.Fatal("GRAMMAR.md has no ok block")
	}
	for i, b := range blocks {
		var diags []diagnostic.Diagnostic
		switch b[0] {
		case LockName:
			_, diags = ParseLock(b[0], []byte(b[1]))
		case FileName:
			diags = checkSource(b[1])
		default:
			t.Errorf("block %d: unknown path %q", i, b[0])
		}
		if len(diags) != 0 {
			t.Errorf("block %d (%s): %v\n%s", i, b[0], diags, b[1])
		}
	}
}
