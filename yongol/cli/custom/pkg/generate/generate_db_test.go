//ff:func feature=generate type=test control=iteration dimension=1
//ff:what generateDB 시험 — DB 폴더·sqlc.yaml 없음, 출력 자리 오류, 그 DB DDL에 없는 테이블(sqlc 오류), sqlc 실행·쿼리 읽기·model 쓰기 실패, 성공
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateDB(t *testing.T) {
	if db, err := generateDB(t.TempDir(), t.TempDir(), "m", false); db || err != nil {
		t.Errorf("no sqlc.yaml: %v, %v", db, err)
	}
	if db, err := generateDB("", t.TempDir(), "m", false); db || err != nil {
		t.Errorf("no database: %v, %v", db, err)
	}
	dir := sqlcSpecs(t, nil)
	specs, backend := filepath.Join(dir, "specs", "dbs", "main"), filepath.Join(dir, "arts", "backend")
	if _, err := generateDB(specs, t.TempDir(), "m", false); err == nil {
		t.Error("output elsewhere: want an error")
	}
	if _, err := exec.LookPath("sqlc"); err != nil {
		t.Skip("sqlc not on PATH")
	}
	db, err := generateDB(specs, backend, "m", false)
	if err != nil || !db {
		t.Fatalf("%v, %v", db, err)
	}
	src, _ := os.ReadFile(filepath.Join(backend, "internal", "model", "model.go"))
	for _, want := range []string{"func UserCreate(ctx tangine.Context", "queries(goCtx).UserFindByID", `db "m/internal/db"`, "fn(queue.WithTx(WithQueries(ctx, defaultQueries.WithTx(tx)), tx))"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("model.go: missing %q\n%s", want, src)
		}
	}

	// A query reading a table its database's DDL does not define (one
	// only another database has) is caught by sqlc.
	other := sqlcSpecs(t, map[string]string{"specs/dbs/main/models/user/logs.sql": "-- name: LogList :many\nSELECT id FROM logs;\n"})
	if _, err := generateDB(filepath.Join(other, "specs", "dbs", "main"), filepath.Join(other, "arts", "backend"), "m", false); err == nil || !strings.Contains(err.Error(), `relation "logs" does not exist`) {
		t.Errorf("table of another database: %v", err)
	}
	blocked := sqlcSpecs(t, map[string]string{"arts/backend/internal/model": "x"})
	if _, err := generateDB(filepath.Join(blocked, "specs", "dbs", "main"), filepath.Join(blocked, "arts", "backend"), "m", false); err == nil {
		t.Error("model is a file: want an error")
	}
	bad := sqlcSpecs(t, map[string]string{"arts/backend/internal/db/zz.go": "package"})
	if _, err := generateDB(filepath.Join(bad, "specs", "dbs", "main"), filepath.Join(bad, "arts", "backend"), "m", false); err == nil {
		t.Error("unparsable db package: want an error")
	}
	t.Setenv("PATH", "")
	if _, err := generateDB(specs, backend, "m", false); err == nil {
		t.Error("no sqlc: want an error")
	}
}
