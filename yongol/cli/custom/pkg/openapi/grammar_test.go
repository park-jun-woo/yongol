//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what Grammar — 문법서의 바른 예(ok 블록)가 모두 진단 없이 읽힌다(경로 없는 블록은 Parse, 경로 있는 블록은 임시 폴더에 써서 루트 문서를 ParseFile)
package openapi

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestGrammar(t *testing.T) {
	blocks := okBlocks(Grammar)
	if len(blocks) == 0 {
		t.Fatal("GRAMMAR.md has no ok block")
	}
	dir := t.TempDir()
	var roots []string
	for i, b := range blocks {
		if b[0] == "" {
			_, ds := Parse("api/openapi.yaml", []byte(b[1]))
			expectNoDiags(t, fmt.Sprintf("ok block %d", i+1), ds)
			continue
		}
		writeFile(t, dir, b[0], b[1])
		if strings.HasPrefix(b[1], "openapi:") {
			roots = append(roots, filepath.Join(dir, b[0]))
		}
	}
	if len(roots) == 0 {
		t.Fatal("GRAMMAR.md has no ok root document with a path")
	}
	for _, p := range roots {
		_, ds := ParseFile(p)
		expectNoDiags(t, p, ds)
	}
}
