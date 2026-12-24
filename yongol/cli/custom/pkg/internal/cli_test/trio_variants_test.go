//ff:type feature=cli type=test-helper
//ff:what trioVariants — trioSpecs의 여러 꼴: 평문과 토큰(그대로), HTTPS와 상호 TLS, 스스로 정하는 문(trioDoor), 쓰기 트랜잭션(trioNotes), 명령 없음(토큰 또는 인증서), 거기에 API 키와 DB, HTTP의 키만 Bearer로, 메시지 계약뿐(인증 없음)
package cli_test

import "slices"

const (
	trioTLS     = "  http: {port: 8080, tls: {cert_env: HTTP_CERT, key_env: HTTP_KEY}, body_limit"
	trioWSS     = "  ws: {port: 8443, tls: {cert_env: WS_CERT, key_env: WS_KEY, client_ca_env: WS_CA}}"
	trioCert    = "    cert: {type: X509}"
	trioBearer  = "    bearer: {type: http, scheme: bearer}"
	trioSchemes = "security: [{$ref: '#/components/securitySchemes/bearer'}]"
)

// trioNoCommand is the variant "no command", which "API keys" builds on.
var trioNoCommand = []string{
	"manifest.yaml", "[openapi, opencli, asyncapi]", "[openapi, asyncapi]",
	"manifest.yaml", "  ws: {port: 8443}", trioWSS,
	"manifest.yaml", "hub: {roles: [member]}\n", "",
	"hub/features.yaml", ", hub hello", "",
	"hub/features.yaml", "      - {op: Serve, path: hub serve, desc: 서버를 띄운다}\n", "",
	"hub/api/opencli.yaml", "", "",
	"hub/services/room/Serve.md", "", "",
	"hub/api/asyncapi.yaml", "protocol: ws", "protocol: wss",
	"hub/api/asyncapi.yaml", trioSchemes, "security: [{$ref: '#/components/securitySchemes/bearer'}, {$ref: '#/components/securitySchemes/cert'}]",
	"hub/api/asyncapi.yaml", trioBearer, trioBearer + "\n" + trioCert,
	"hub/services/room/Join.md", `맥락["current-claim"]["id"]`, `맥락["client"]["ip"]`,
}

// trioMutual is the variant "mutual TLS", which trioDoor builds on.
var trioMutual = []string{
	"manifest.yaml", "  http: {port: 8080, body_limit", trioTLS,
	"manifest.yaml", "  ws: {port: 8443}", trioWSS,
	"manifest.yaml", "hub: {roles: [member]}\n", "", // a certificate has no role
	"hub/api/asyncapi.yaml", "protocol: ws", "protocol: wss",
	"hub/api/asyncapi.yaml", "securitySchemes/bearer", "securitySchemes/cert",
	"hub/api/asyncapi.yaml", trioBearer, trioCert,
	"hub/services/room/Join.md", `맥락["current-claim"]["id"]`, `맥락["client"]["cert-uri"]`,
}

// trioVariants are edits for trioTree (file, from, to; repeated).
var trioVariants = map[string][]string{
	"plain":      nil,
	"mutual TLS": trioMutual,

	"own door":   trioDoor,
	"notes":      trioNotes,
	"no command": trioNoCommand,
	"API keys":   slices.Concat(trioNoCommand, trioKeys),
	// The HTTP operation takes the key as a bearer token, the WebSocket server in its header.
	"bearer keys": slices.Concat(trioNoCommand, trioKeys, []string{
		"hub/api/openapi.yaml", "apiKey: {type: apiKey, in: header, name: X-API-Key}", "apiKey: {type: http, scheme: bearer, bearerFormat: trio_}",
	}),
	"messages only": {
		"manifest.yaml", "controller: [openapi, opencli, asyncapi]", "controller: asyncapi",
		"manifest.yaml", "  auth: {type: jwt, secret_env: JWT_SECRET, user_table: users, claims: {ID: \"id:int64\", Role: \"role:string\"}}\n  rate_limit: {Login: {rate: 100, period: 1m}}\n", "",
		"manifest.yaml", "hub: {roles: [member]}\n", "",
		"dbs/main/users.sql", "", "",
		"hub/features.yaml", `["GET /hello/{name}", hub hello, RECEIVE /ws], desc: 인사한다`, "RECEIVE /ws, desc: 인사한다, public: true",
		"hub/features.yaml", "방에 들어간다}", "방에 들어간다, public: true}",
		"hub/features.yaml", "오래 일한다}", "오래 일한다, public: true}",
		"hub/features.yaml", `      - {op: Login, path: POST /login, desc: 로그인한다, public: true}
      - {op: Push, path: POST /push, desc: 연결 하나에 소식을 보낸다}
      - {op: Tell, path: POST /tell, desc: 소식을 큐에 넣는다, publish: [{topic: news, message: {body: string}}]}
      - {op: Heard, path: GET /heard, desc: 큐에서 들은 소식을 센다}
      - {op: Serve, path: hub serve, desc: 서버를 띄운다}
    topics:
      - {topic: news, handle: OnNews, message: {body: string}}
`, "",
		"hub/api/openapi.yaml", "", "",
		"hub/api/opencli.yaml", "", "",
		"hub/services/room/Login.md", "", "",
		"hub/services/room/Push.md", "", "",
		"hub/services/room/Tell.md", "", "",
		"hub/services/room/OnNews.md", "", "",
		"hub/services/room/Heard.md", "", "",
		"hub/services/room/Serve.md", "", "",
		// No error message: a refusal closes the connection.
		"hub/api/asyncapi.yaml", "    x-yongol-error: rejected\n", "",
		"hub/api/asyncapi.yaml", "      rejected: {$ref: '#/components/messages/rejected'}\n", "",
		"hub/api/asyncapi.yaml", "    " + trioSchemes + "\n", "",
		"hub/api/asyncapi.yaml", "  securitySchemes:\n" + trioBearer + "\n", "",
		"hub/services/room/Join.md", `맥락["current-claim"]["id"]`, `맥락["client"]["ip"]`,
	},
}
