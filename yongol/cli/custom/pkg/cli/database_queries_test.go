//ff:func feature=cli type=test control=sequence
//ff:what databaseQueries — 모델 쿼리가 있는 DB만 DB 폴더 이름으로 담고(models 없는 DB는 뺀다), 하나도 없으면 nil
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestDatabaseQueries(t *testing.T) {
	got := databaseQueries(&yongol.Fullstack{Databases: map[string]*yongol.Database{
		"main": {Name: "main", Queries: []schema.Query{{Name: "GetUser"}}},
		"logs": {Name: "logs", Tables: []schema.Table{{Name: "events"}}},
		"x":    nil,
	}})
	if len(got) != 1 || len(got["main"]) != 1 {
		t.Errorf("got %v", got)
	}
	if got := databaseQueries(&yongol.Fullstack{}); got != nil {
		t.Errorf("no query: %v", got)
	}
}
