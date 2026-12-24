//ff:func feature=pgmf type=test control=iteration dimension=1
//ff:what API 키 테이블 진단(PGMFV-005·006): 테이블 자리와 sqlc.yaml, 열마다의 꼴, 블록이 없으면 아무것도 보지 않음
package pgmf

import (
	"strings"
	"testing"
)

func TestAPIKeyTable(t *testing.T) {
	good := ""
	for _, c := range CodeInfos() {
		if c.Code == CodePGMFV006 {
			good = c.Example.Good
		}
	}
	const (
		block  = "    api_key: {prefix: shop_, table: api_keys}\n"
		unique = "key_hash TEXT NOT NULL UNIQUE,"
		index  = "=== dbs/main/more.sql\nCREATE TABLE more (id BIGINT PRIMARY KEY);\n=== dbs/main/api_keys.sql\n"
	)
	users, _, _ := strings.Cut(good, "=== dbs/main/users.sql")
	for _, tc := range []struct{ name, src, want string }{
		{"good", good, ""},
		{"no block", strings.NewReplacer(block, "", unique, "key_hash TEXT NOT NULL,").Replace(good), ""},
		{"no DDL", users, CodePGMFV001 + " " + CodePGMFV005},
		{"schema-qualified", strings.Replace(good, "table: api_keys", "table: public.api_keys", 1), ""},
		{"other schema", strings.Replace(good, "table: api_keys", "table: auth.api_keys", 1), CodePGMFV005},
		{"other database", strings.Replace(good, "dbs/main/api_keys", "dbs/keys/api_keys", 1), CodePGMFV005},
		{"no sqlc.yaml", strings.Replace(good, "main/sqlc.yaml", "other/sqlc.yaml", 1), CodePGMFV005},
		{"primary key hash", strings.NewReplacer("api_keys (\n    id BIGINT PRIMARY KEY", "api_keys (\n    id BIGINT NOT NULL", unique, "key_hash VARCHAR(64) PRIMARY KEY,").Replace(good), ""},
		{"short hash", strings.Replace(good, unique, "key_hash VARCHAR(32) NOT NULL UNIQUE,", 1), CodePGMFV006},
		{"NULL hash", strings.Replace(good, unique+" -- @sensitive", "key_hash TEXT UNIQUE, -- @nullable", 1), CodePGMFV006},
		{"unique pair", strings.NewReplacer(unique, "key_hash TEXT NOT NULL,", "-- @nullable\n);", "-- @nullable\n, UNIQUE (user_id, key_hash));").Replace(good), CodePGMFV006},
		{"owner type", strings.Replace(good, "user_id BIGINT", "user_id INTEGER", 1), CodePGMFV006},
		{"NULL owner", strings.Replace(good, "user_id BIGINT NOT NULL REFERENCES users(id),", "user_id BIGINT REFERENCES users(id), -- @nullable", 1), CodePGMFV006},
		{"one scope", strings.Replace(good, "scopes TEXT[] NOT NULL DEFAULT '{}'", "scopes TEXT NOT NULL", 1), CodePGMFV006},
		{"no zone", strings.Replace(good, "expires_at TIMESTAMPTZ", "expires_at TIMESTAMP", 1), CodePGMFV006},
		{"always revoked", strings.Replace(good, "revoked_at TIMESTAMPTZ", "revoked_at TIMESTAMPTZ NOT NULL", 1), CodePGMFV006},
		{"no expiry", strings.Replace(good, "    expires_at TIMESTAMPTZ, -- @nullable\n", "", 1), CodePGMFV006},
		{"no columns", strings.Replace(good, "=== dbs/main/api_keys.sql\nCREATE TABLE api_keys", index+"CREATE TABLE api_keys (id JSONB NOT NULL);\nCREATE TABLE old", 1), strings.TrimSpace(strings.Repeat(CodePGMFV006+" ", 6))},
	} {
		var got []string
		for _, d := range checkSource(t, tc.src) {
			got = append(got, d.Code)
		}
		if strings.Join(got, " ") != tc.want {
			t.Errorf("%s: got %v, want %q", tc.name, got, tc.want)
		}
	}
}
