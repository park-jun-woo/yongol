//ff:func feature=cli type=test-helper control=sequence
//ff:what auditFixture — 시험용 DDL·모델 쿼리·업무 do 줄로 app 하나, DB main 하나의 Fullstack을 만든다(파싱 진단이 있으면 실패)
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// auditFixture parses ddl, queries and one flow document whose endpoint
// Save holds the statements do into a Fullstack with the app shop and the
// database main.
func auditFixture(t *testing.T, ddl, queries, do string) *yongol.Fullstack {
	t.Helper()
	tables, diags := postgres.ParseFile("schema.sql", []byte(ddl))
	if len(diags) != 0 {
		t.Fatalf("ddl: %v", diags)
	}
	qs, diags := postgres.ParseQueryFile("q.sql", []byte(queries))
	if len(diags) != 0 {
		t.Fatalf("queries: %v", diags)
	}
	src := "# 저장\n\n## tangdown:주제\n- 이 문서는 `x` 의 `Save` 이다\n\n## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n- `남` 은 `consumer/pkg/other` 에서 참조한다\n\n## tangdown:업무\n- `Save` 를 한다면\n" + do
	d, diags := tangdown.Parse("services/x/Save.md", []byte(src), tangdown.KindFlow, "ko")
	if d == nil || d.AST == nil || len(diags) != 0 {
		t.Fatalf("tangdown: %v", diags)
	}
	return &yongol.Fullstack{
		Apps:      map[string]*yongol.App{"shop": {Services: &tangdown.Set{Docs: []*tangdown.Document{d}}}},
		Databases: map[string]*yongol.Database{"main": {Name: "main", Tables: tables, Queries: qs}},
	}
}
