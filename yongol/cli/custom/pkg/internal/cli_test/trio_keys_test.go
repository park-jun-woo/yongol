//ff:type feature=cli type=test-helper
//ff:what trioKeys — trioNoCommand에 API 키(backend.auth.api_key)를 더하는 고침: 키 테이블과 쿼리, Greet의 HTTP 요구, ws 서버의 셋째 인증 대안
package cli_test

// trioKeys are edits for trioTree on top of trioNoCommand: Greet and the
// WebSocket server also take an API key.
var trioKeys = []string{
	"manifest.yaml", `Role: "role:string"}}`, `Role: "role:string"}, api_key: {prefix: trio_, table: api_keys}}`,
	"dbs/main/api_keys.sql", "", `CREATE TABLE api_keys (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id),
  key_hash TEXT NOT NULL UNIQUE, -- @sensitive
  scopes TEXT[] NOT NULL DEFAULT '{}',
  expires_at TIMESTAMPTZ, -- @nullable
  revoked_at TIMESTAMPTZ -- @nullable
);
CREATE INDEX api_keys_user_id_idx ON api_keys (user_id);
`,
	"dbs/main/models/room/api_keys.sql", "", `-- name: APIKeyCount :one
SELECT count(*) AS keys FROM api_keys k JOIN users u ON u.id = k.user_id WHERE u.id = @id;
`,
	"dbs/main/sqlc.yaml", "", `version: "2"
sql:
  - engine: postgresql
    schema: .
    queries: [models/room]
    gen: {go: {package: db, out: ../../../arts/backend/internal/db, sql_package: pgx/v5}}
`,
	"hub/api/openapi.yaml", "operationId: Greet\n      security: [{bearerAuth: []}]", "operationId: Greet\n      security: [{bearerAuth: []}, {apiKey: [\"rooms:read\"]}]",
	"hub/api/openapi.yaml", "  securitySchemes:\n", "  securitySchemes:\n    apiKey: {type: apiKey, in: header, name: X-API-Key}\n",
	"hub/api/asyncapi.yaml", "{$ref: '#/components/securitySchemes/cert'}]", "{$ref: '#/components/securitySchemes/cert'}, {$ref: '#/components/securitySchemes/key'}]",
	"hub/api/asyncapi.yaml", trioCert, trioCert + "\n    key: {type: httpApiKey, in: header, name: X-API-Key}",
}
