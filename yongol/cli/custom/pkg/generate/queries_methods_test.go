//ff:func feature=generate type=test control=sequence
//ff:what queriesMethods 시험 — *Queries의 공개 메서드만(WithTx, 값 리시버, 다른 타입, 비공개, 함수 제외)
package generate

import (
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestQueriesMethods(t *testing.T) {
	src := "package db\ntype Queries struct{}\ntype Other struct{}\nfunc New() *Queries { return nil }\n" +
		"func (q *Queries) UserFind() {}\nfunc (q *Queries) WithTx() {}\nfunc (q *Queries) hidden() {}\n" +
		"func (q Queries) ByValue() {}\nfunc (o *Other) Find() {}\nfunc (q *x.Queries) Sel() {}\nfunc (q *Queries) UserCreate() {}\n"
	f, err := parser.ParseFile(token.NewFileSet(), "", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := queriesMethods(f); !slices.Equal(got, []string{"UserFind", "UserCreate"}) {
		t.Errorf("got %v", got)
	}
}
