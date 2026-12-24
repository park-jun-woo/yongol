//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what sqlcSpecs — 시험용 specs(DB 폴더 dbs/main: users 표, 쿼리 둘, sqlc.yaml 출력 = <dir>/arts/backend/internal/db)
package generate

import "testing"

// sqlcSpecs writes a specs folder whose sqlc.yaml generates into
// <dir>/arts/backend/internal/db, plus extra files, and returns dir.
func sqlcSpecs(t *testing.T, extra map[string]string) string {
	t.Helper()
	files := map[string]string{
		"specs/dbs/main/users.sql":             "CREATE TABLE users (\n  id bigint PRIMARY KEY,\n  email text NOT NULL\n);\n",
		"specs/dbs/main/models/user/users.sql": "-- name: UserFindByID :one\nSELECT id, email FROM users WHERE id = @id;\n\n-- name: UserCreate :exec\nINSERT INTO users (id, email) VALUES (@id, @email);\n",
		"specs/dbs/main/sqlc.yaml":             "version: \"2\"\nsql:\n  - engine: postgresql\n    schema: .\n    queries: [models/user]\n    gen:\n      go:\n        package: db\n        out: ../../../arts/backend/internal/db\n        sql_package: pgx/v5\n",
	}
	for k, v := range extra {
		files[k] = v
	}
	return writeTree(t, files)
}
