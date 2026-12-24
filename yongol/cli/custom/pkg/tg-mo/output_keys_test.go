//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what outputKeys — 아는 쿼리의 result를 최상위 키에 쓸 때만 키를 안다
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestOutputKeys(t *testing.T) {
	c := call{Model: true, Query: &schema.Query{Cmd: schema.CmdMany}}
	if _, ok := outputKeys(c, ast.DoOutput{Key: "k", Name: "result"}); !ok {
		t.Error("result")
	}
	for _, o := range []ast.DoOutput{{Key: "k", Name: "rows"}, {Key: "k", Sub: "s", Name: "result"}} {
		if _, ok := outputKeys(c, o); ok {
			t.Errorf("unknown: %+v", o)
		}
	}
	if _, ok := outputKeys(call{Model: true}, ast.DoOutput{Key: "k", Name: "result"}); ok {
		t.Error("unknown query")
	}
}
