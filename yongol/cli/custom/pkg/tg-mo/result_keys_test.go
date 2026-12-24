//ff:func feature=tgmo type=test control=sequence
//ff:what resultKeys — :many는 빈 집합, :one은 열 키, 그 밖은 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestResultKeys(t *testing.T) {
	cols := schema.QueryStmt{Columns: []schema.ResultColumn{{Column: "id"}, {Column: "title"}}}
	if keys, ok := resultKeys(&schema.Query{Cmd: schema.CmdMany, Stmt: cols}); !ok || len(keys) != 0 {
		t.Errorf("many: %v %v", keys, ok)
	}
	if keys, ok := resultKeys(&schema.Query{Cmd: schema.CmdOne, Stmt: cols}); !ok || len(keys) != 2 {
		t.Errorf("one: %v %v", keys, ok)
	}
	if _, ok := resultKeys(&schema.Query{Cmd: schema.CmdExecRows, Stmt: cols}); ok {
		t.Error("execrows")
	}
}
