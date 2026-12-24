//ff:func feature=generate type=test control=sequence
//ff:what SQLC 시험 — DB 폴더의 sqlc.yaml로 생성한다(PATH에 sqlc가 없으면 그 부분은 건너뜀), sqlc가 없거나 실패하면 출력과 함께 오류
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSQLC(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"db/users.sql":         "CREATE TABLE users (\n  id bigint PRIMARY KEY,\n  email text NOT NULL\n);\n",
		"db/queries/users.sql": "-- name: UserFindByID :one\nSELECT id, email FROM users WHERE id = @id;\n",
		"db/sqlc.yaml":         "version: \"2\"\nsql:\n  - engine: postgresql\n    schema: users.sql\n    queries: queries\n    gen:\n      go:\n        package: db\n        out: ../out/db\n        sql_package: pgx/v5\n",
		"bad/db/sqlc.yaml":     "version: \"2\"\nsql: nope\n",
		"none/db/users.sql":    "",
	})
	if _, err := exec.LookPath("sqlc"); err == nil {
		if err := SQLC(filepath.Join(dir, "db")); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "out/db/users.sql.go")); err != nil {
			t.Fatal(err)
		}
		if err := SQLC(filepath.Join(dir, "bad", "db")); err == nil {
			t.Fatal("bad sqlc.yaml: want an error")
		}
	} else {
		t.Log("sqlc not on PATH: generation not tried")
	}
	t.Setenv("PATH", "")
	if err := SQLC(filepath.Join(dir, "db")); err == nil {
		t.Fatal("no sqlc on PATH: want an error")
	}
}
