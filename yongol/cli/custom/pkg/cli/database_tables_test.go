//ff:func feature=cli type=test control=sequence
//ff:what databaseTables — 테이블이 있는 DB만 DB 폴더 이름으로 담고, 하나도 없으면 nil
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestDatabaseTables(t *testing.T) {
	got := databaseTables(&yongol.Fullstack{Databases: map[string]*yongol.Database{
		"main": {Name: "main", Tables: []schema.Table{{Name: "users"}}},
		"logs": {Name: "logs"},
		"x":    nil,
	}})
	if len(got) != 1 || len(got["main"]) != 1 {
		t.Errorf("got %v", got)
	}
	if got := databaseTables(&yongol.Fullstack{}); got != nil {
		t.Errorf("no table: %v", got)
	}
}
