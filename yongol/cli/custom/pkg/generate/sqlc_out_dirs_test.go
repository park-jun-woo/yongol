//ff:func feature=generate type=test control=sequence
//ff:what sqlcOutDirs 시험 — DB 폴더 기준 출력 폴더, 파일 없음·YAML 오류
package generate

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestSQLCOutDirs(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"ok/sqlc.yaml":  "version: \"2\"\nsql:\n  - gen: {go: {out: ../arts/backend/internal/db}}\n  - gen: {go: {out: x}}\n",
		"bad/sqlc.yaml": "sql: [",
	})
	got, err := sqlcOutDirs(filepath.Join(dir, "ok"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, "arts/backend/internal/db"), filepath.Join(dir, "ok/x")}
	if !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
	if _, err := sqlcOutDirs(filepath.Join(dir, "bad")); err == nil {
		t.Error("bad yaml: want an error")
	}
	if _, err := sqlcOutDirs(filepath.Join(dir, "none")); err == nil {
		t.Error("no sqlc.yaml: want an error")
	}
}
