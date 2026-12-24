//ff:func feature=generate type=test control=sequence
//ff:what sqlcEntries 시험 — sql 항목마다 schema·queries(문자열 또는 목록)와 sql_package를 읽고, 파일이 없거나 YAML이 틀리면 오류
package generate

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSQLCEntries(t *testing.T) {
	dir := t.TempDir()
	if _, err := sqlcEntries(dir); err == nil {
		t.Fatal("no sqlc.yaml: want an error")
	}
	body := "version: \"2\"\nsql:\n  - schema: .\n    queries: [models/a, models/b]\n    gen:\n      go:\n        sql_package: pgx/v5\n  - schema: [x.sql, .]\n    queries: models\n"
	if err := os.WriteFile(filepath.Join(dir, "sqlc.yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := sqlcEntries(dir)
	want := []sqlcEntry{
		{Schema: []string{"."}, Queries: []string{"models/a", "models/b"}, SQLPackage: "pgx/v5"},
		{Schema: []string{"x.sql", "."}, Queries: []string{"models"}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sqlc.yaml"), []byte("sql: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlcEntries(dir); err == nil {
		t.Fatal("bad YAML: want an error")
	}
}
