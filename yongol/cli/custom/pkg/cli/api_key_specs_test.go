//ff:type feature=cli type=test
//ff:what apiKeySpecs — API 키를 쓰는 올바른 명세(키 테이블, 발급 op, 토큰이나 키를 받는 op). TestCheckAPIKey가 한 곳씩 깨뜨린다
package cli

import "strings"

// The parts of IssueKey that use the model and yongol/apikey, and what
// stands there without them.
const (
	issueSees = "- `모델` 은 `yongol/model` 에서 참조한다\n- `키` 는 `yongol/apikey` 에서 참조한다\n- `error` 는 `tangstd/errors` 에서 참조한다\n- `expression` 은 `tangstd/expression` 에서 참조한다\n"
	plainSees = ""

	issueSteps = "## tangdown:규칙\n- `키 저장됨` 은 {value: 맥락[\"created\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다\n\n" +
		"## tangdown:사안\n- `저장 확인` 의 경우에\n  1. `키 저장됨` 은 일반 규칙이다\n\n" +
		"## tangdown:업무\n- `IssueKey` 를 한다면\n" +
		"  1. `키`.`New` 해서 {key: 맥락[\"key\"], hash: 맥락[\"hash\"]} 에 쓴다\n" +
		"  2. {user-id: 맥락[\"current-claim\"][\"id\"], key-hash: 맥락[\"hash\"]} 로 `모델`.`APIKeyCreate` 해서 {result: 맥락[\"created\"]} 에 쓴다\n" +
		"  3. `저장 확인` 이 아니면 {code: 404, message: \"Not found\"} 로 `error`.`Response` 한다\n" +
		"  4. {key: 맥락[\"key\"]} 로 `response`.`JSON` 한다\n"
	plainSteps = "## tangdown:업무\n- `IssueKey` 를 한다면\n  1. {key: \"none\"} 로 `response`.`JSON` 한다\n"
)

var apiKeySpecs = specsWith(map[string]string{
	"manifest.yaml": strings.Replace(offFrontendManifest, "  rate_limit:\n", "    api_key: {prefix: shop_, table: api_keys}\n  rate_limit:\n", 1),
	"shop/features.yaml": goodFeatures + `  - id: account
    name: 계정
    desc: API 키
    ops:
      - {op: IssueKey, path: POST /api-keys, desc: 키를 만든다}
      - {op: WhoAmI, path: GET /me, desc: 나를 본다}
`,
	"shop/api/openapi.yaml": goodOpenAPI + `  /api-keys:
    post:
      operationId: IssueKey
      security: [{bearerAuth: []}]
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, required: [key], properties: {key: {type: string}}}}}}
        "404": {description: none, content: {application/json: {schema: {type: object, required: [code, error], properties: {code: {type: string}, error: {type: string}}}}}}
  /me:
    get:
      operationId: WhoAmI
      security: [{bearerAuth: []}, {apiKey: ["keys:read"]}]
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, required: [id], properties: {id: {type: integer, format: int64}}}}}}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
    apiKey: {type: apiKey, in: header, name: X-API-Key}
`,
	"shop/tests/smoke.hurl": goodHurl + "\nPOST {{host}}/api-keys\nAuthorization: Bearer {{token}}\nHTTP 200\n\nGET {{host}}/me\nX-API-Key: {{key}}\nHTTP 200\n",
	"dbs/main/api_keys.sql": `CREATE TABLE api_keys (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  key_hash TEXT NOT NULL UNIQUE, -- @sensitive
  scopes text[] NOT NULL DEFAULT '{}',
  expires_at timestamptz, -- @nullable
  revoked_at timestamptz -- @nullable
);
CREATE INDEX api_keys_user_id_idx ON api_keys (user_id);
`,
	"dbs/main/models/account/api_keys.sql": "-- name: APIKeyCreate :one\nINSERT INTO api_keys (user_id, key_hash) VALUES (@user_id, @key_hash) RETURNING id, user_id;\n",
	"dbs/main/sqlc.yaml":                   "version: \"2\"\nsql:\n  - {engine: postgresql, schema: ., queries: [models/account, models/user], gen: {go: {package: db, out: ../../../arts/backend/internal/db, sql_package: pgx/v5}}}\n",
	"shop/services/account/IssueKey.md":    "# 키를 만든다\n\n## tangdown:주제\n- 이 문서는 `account` 의 `IssueKey` 이다\n\n## tangdown:참조\n" + issueSees + "- `response` 는 `tangstd/response` 에서 참조한다\n\n" + issueSteps,
	"shop/services/account/WhoAmI.md":      "# 나를 본다\n\n## tangdown:주제\n- 이 문서는 `account` 의 `WhoAmI` 이다\n\n## tangdown:참조\n- `response` 는 `tangstd/response` 에서 참조한다\n\n## tangdown:업무\n- `WhoAmI` 를 한다면\n  1. {id: 맥락[\"current-claim\"][\"id\"]} 로 `response`.`JSON` 한다\n",
})
