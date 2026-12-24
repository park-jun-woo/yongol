//ff:func feature=generate type=test control=sequence
//ff:what sqlcQueries 시험 — 폴더의 파일들에서 정렬해 모으고, 파싱 실패·폴더 없음은 오류
package generate

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestSQLCQueries(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"ok/users.sql.go": "package db\nfunc (q *Queries) UserFind() {}\n",
		"ok/posts.sql.go": "package db\nfunc (q *Queries) PostCreate() {}\n",
		"ok/db.go":        "package db\ntype Queries struct{}\n",
		"bad/x.go":        "package",
	})
	got, err := sqlcQueries(filepath.Join(dir, "ok"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"PostCreate", "UserFind"}) {
		t.Errorf("got %v", got)
	}
	if _, err := sqlcQueries(filepath.Join(dir, "bad")); err == nil {
		t.Error("bad source: want an error")
	}
	if _, err := sqlcQueries(filepath.Join(dir, "none")); err == nil {
		t.Error("no folder: want an error")
	}
}
