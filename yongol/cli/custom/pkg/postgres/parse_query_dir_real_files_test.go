//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what ParseQueryDir·ParseQueryFile — 이 컴퓨터의 실제 프로젝트·예제 쿼리를 진단 없이 읽는다: 새 배치 specs/dbs/<DB>/models는 폴더째, 옛 배치 specs/models·db/queries는 파일 하나씩(없으면 건너뜀)
package postgres

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseQueryDirRealFiles(t *testing.T) {
	home, _ := os.UserHomeDir()
	var paths []string
	for _, pattern := range []string{
		// The Models layout: specs/dbs/<db>/models/<featureId>/*.sql, read
		// as a folder.
		filepath.Join(home, "5-repos", "*", "specs", "dbs", "*", "models"),
		filepath.Join(home, "5-repos", "*", "specs", "*", "dbs", "*", "models"),
		// The old layouts specs/models/<featureId>/*.sql and db/queries/*.sql
		// are read file by file, so the query grammar is still checked on them.
		filepath.Join(home, "5-repos", "*", "specs", "models", "*", "*.sql"),
		filepath.Join(home, "5-repos", "*", "specs", "*", "db", "queries", "*.sql"),
		filepath.Join(home, "5-repos", "*", "specs", "db", "queries", "*.sql"),
		filepath.Join("..", "..", "v0.7.56", "examples", "*", "*", "db", "queries", "*.sql"),
		filepath.Join("..", "..", "v0.7.56", "examples", "*", "*", "*", "db", "queries", "*.sql"),
	} {
		m, _ := filepath.Glob(pattern)
		paths = append(paths, m...)
	}
	if len(paths) == 0 {
		t.Skip("no real query files on this machine")
	}
	for _, p := range paths {
		queries, diags := ParseQueryDir(p)
		if strings.HasSuffix(p, ".sql") {
			src, _ := os.ReadFile(p)
			queries, diags = ParseQueryFile(p, src)
		}
		if len(queries) == 0 || len(diags) != 0 {
			t.Errorf("%s: %d queries, diags %v", p, len(queries), diags)
		}
	}
}
