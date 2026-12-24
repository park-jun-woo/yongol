//ff:func feature=tgpg type=test control=sequence
//ff:what Check — nil이면 없음, 규칙을 모두 돌려 위치 순·validate·check 수준으로
package tgpg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheck(t *testing.T) {
	if d := Check(nil, map[string][]schema.Table{}); d != nil {
		t.Fatalf("nil set: %v", d)
	}
	if d := Check(&tangdown.Set{}, nil); d != nil {
		t.Fatalf("nil tables: %v", d)
	}
	ddl := parseTables(t, "dbs/main/posts.sql", "CREATE TABLE posts (id BIGINT PRIMARY KEY, status TEXT NOT NULL CHECK (status IN ('draft', 'published')), public BOOLEAN NOT NULL);\n")
	set := &tangdown.Set{Docs: []*tangdown.Document{parseDoc(t, "services/posts.md", resourceDoc("posts", "posts", "is-public", "draft", "gone"))}}
	d := Check(set, map[string][]schema.Table{"main": ddl})
	if len(d) != 2 || d[0].Code != CodeTGPGV003 || d[1].Code != CodeTGPGV002 || d[0].Line > d[1].Line || d[0].Phase != diagnostic.PhaseValidate || d[0].Level != diagnostic.LevelCheck {
		t.Fatalf("diags: %v", d)
	}
	set = &tangdown.Set{Docs: []*tangdown.Document{parseDoc(t, "services/posts.md", resourceDoc("posts", "posts", "public", "draft", "published"))}}
	if d := Check(set, map[string][]schema.Table{"main": ddl}); len(d) != 0 {
		t.Fatalf("clean: %v", d)
	}
}
