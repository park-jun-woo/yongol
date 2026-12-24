//ff:func feature=orchestrator type=test control=sequence
//ff:what ParseAll 다른 DB 테이블 참조 — 쿼리는 자기 폴더의 DB에 붙고, 다른 DB에만 있는 테이블을 읽어도 파싱 진단은 없다(DDL↔쿼리 테이블 대조는 아직 없다; 생성 때 sqlc가 잡는다)
package yongol

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestParseAllCrossDatabaseTable(t *testing.T) {
	fs := ParseAll(writeTree(t, withFiles(map[string]string{
		"dbs/logs/logs.sql":              "CREATE TABLE logs (\n  id bigint PRIMARY KEY\n);\n",
		"dbs/logs/models/audit/logs.sql": "-- name: LogUsers :many\nSELECT id, email FROM users LIMIT 10;\n",
	})))
	if len(fs.ParseDiagnostics) != 0 {
		t.Fatalf("diagnostics: %v", fs.ParseDiagnostics)
	}
	logs := fs.Databases["logs"]
	hasUsers := slices.ContainsFunc(logs.Tables, func(tb schema.Table) bool { return tb.Name == "users" })
	if len(logs.Queries) != 1 || logs.Queries[0].Name != "LogUsers" || hasUsers || len(fs.Databases["main"].Queries) != 1 {
		t.Fatalf("logs %+v, main %+v", logs, fs.Databases["main"])
	}
}
