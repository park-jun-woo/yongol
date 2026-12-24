//ff:func feature=mopg type=test control=sequence
//ff:what Check — nil 맵이면 없음, 한쪽 맵에만 있는 DB는 건너뛰고, 쿼리는 자기 DB DDL에만 대며, 진단은 위치 순·validate·수준은 코드 글자
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheck(t *testing.T) {
	if d := Check(nil, map[string][]schema.Query{}); d != nil {
		t.Fatalf("nil tables: %v", d)
	}
	if d := Check(map[string][]schema.Table{}, nil); d != nil {
		t.Fatalf("nil queries: %v", d)
	}
	posts := parseTables(t, "dbs/main/posts.sql", "CREATE TABLE posts (id BIGINT PRIMARY KEY, title TEXT NOT NULL);\n")
	logs := parseTables(t, "dbs/log/logs.sql", "CREATE TABLE logs (id BIGINT PRIMARY KEY);\n")
	qs := parseQueries(t, "dbs/main/models/post/posts.sql", "-- name: PostList :many\nSELECT p.id, p.body FROM posts AS p LIMIT 10;\n\n-- name: LogList :many\nSELECT id FROM logs LIMIT 10;\n")
	d := Check(map[string][]schema.Table{"main": posts, "log": logs, "only": posts}, map[string][]schema.Query{"main": qs, "other": qs})
	if len(d) != 2 || d[0].Code != CodeMOPGV002 || d[1].Code != CodeMOPGV001 || d[0].Line != 2 || d[1].Line != 5 || d[0].Phase != diagnostic.PhaseValidate || d[0].Level != diagnostic.LevelCheck {
		t.Fatalf("main: %v", d)
	}
	d = Check(map[string][]schema.Table{"log": logs}, map[string][]schema.Query{"log": nil})
	if len(d) != 1 || d[0].Code != CodeMOPGL002 || d[0].Level != diagnostic.LevelLint || d[0].File != "dbs/log/logs.sql" {
		t.Fatalf("unused: %v", d)
	}
}
