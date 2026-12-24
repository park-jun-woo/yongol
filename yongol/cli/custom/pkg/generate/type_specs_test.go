//ff:func feature=generate type=test control=iteration dimension=1
//ff:what typeSpecs 시험 — 묶은 type과 단독 type을 순서대로, 다른 선언은 뺀다
package generate

import (
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestTypeSpecs(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "", "package p\nimport \"fmt\"\nvar v = fmt.Sprint\nfunc g() {}\ntype (\n\tA int\n\tB struct{}\n)\ntype C interface{}\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, ts := range typeSpecs(f) {
		names = append(names, ts.Name.Name)
	}
	if !slices.Equal(names, []string{"A", "B", "C"}) {
		t.Errorf("got %v", names)
	}
}
