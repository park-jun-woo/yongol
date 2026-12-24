//ff:type feature=cli type=test-helper
//ff:what trioNotes — 보내기 전에 쓰는 업무로 바꾸는 고침: Push(HTTP)와 Work(ws)가 notes에 적고 소식을 보낸다. "fail"은 보낸 뒤 업무가 거절한다
package cli_test

// trioNotes are edits for trioTree: Push and Work write in a transaction.
var trioNotes = []string{
	"dbs/main/notes.sql", "", `CREATE TABLE notes (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  body TEXT NOT NULL UNIQUE
);
`,
	"dbs/main/models/room/notes.sql", "", "-- name: AddNote :exec\nINSERT INTO notes (body) VALUES (@body);\n",
	"dbs/main/models/room/users.sql", "", goodModels,
	"dbs/main/sqlc.yaml", "", `version: "2"
sql:
  - engine: postgresql
    schema: .
    queries: [models/room]
    gen: {go: {package: db, out: ../../../arts/backend/internal/db, sql_package: pgx/v5}}
`,
	"hub/api/openapi.yaml", "required: [sent], properties: {sent: {type: boolean}}}}}}\n", "required: [sent], properties: {sent: {type: boolean}}}}}}\n        \"409\": {description: no, content: {application/json: {schema: {type: object, required: [code, error], properties: {code: {type: string}, error: {type: string}}}}}}\n",
	"hub/services/room/Push.md", "- ~알림~ 은 ~yongol/async~ 에서 참조한다\n", `- ~알림~ 은 ~yongol/async~ 에서 참조한다
- ~기록~ 은 ~yongol/model~ 에서 참조한다
- ~error~ 는 ~tangstd/errors~ 에서 참조한다
- ~expression~ 은 ~tangstd/expression~ 에서 참조한다

## tangdown:규칙
- ~보낼 말~ 은 {value: 맥락["request"]["body"], target: "fail"} 을 기준으로 하는 ~expression~.~NotEquals~ 쓰는 규칙이다

## tangdown:사안
- ~보냄~ 의 경우에
  1. ~보낼 말~ 은 일반 규칙이다
`,
	"hub/services/room/Push.md", "  1. {to:", "  1. {body: 맥락[\"request\"][\"body\"]} 로 ~기록~.~AddNote~ 한다\n  2. {to:",
	"hub/services/room/Push.md", "  2. {sent:", "  3. ~보냄~ 이 아니면 {code: 409, message: \"No\"} 로 ~error~.~Response~ 한다\n  4. {sent:",
	"hub/services/room/Work.md", "- ~귀~ 는", "- ~기록~ 은 ~yongol/model~ 에서 참조한다\n- ~귀~ 는",
	"hub/services/room/Work.md", "  1. {to:", "  1. {body: \"work\"} 로 ~기록~.~AddNote~ 한다\n  2. {to:",
	"hub/services/room/Work.md", "  2. ~귀~", "  3. ~귀~",
	"hub/services/room/Work.md", "  3. {done:", "  4. {done:",
}
