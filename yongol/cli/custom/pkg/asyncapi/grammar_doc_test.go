//ff:func feature=asyncapi type=test-helper control=sequence
//ff:what grammarDoc — 문법서의 ok 블록 하나를 ParseFile로 읽은 문서(진단이 있으면 실패)
package asyncapi

import (
	"os"
	"path/filepath"
	"testing"
)

func grammarDoc(t *testing.T, name string) *Document {
	t.Helper()
	src, ok := okBlocks(Grammar)[name]
	if !ok {
		t.Fatalf("GRAMMAR.md has no ok block %s", name)
	}
	path := filepath.Join(t.TempDir(), "asyncapi.yaml")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	doc, ds := ParseFile(path)
	if doc == nil || len(ds) != 0 {
		t.Fatalf("%s: %v", name, ds)
	}
	return doc
}
