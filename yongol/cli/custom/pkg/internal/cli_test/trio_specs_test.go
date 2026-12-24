//ff:type feature=cli type=test-helper
//ff:what trioSpecs — HTTP·명령·WebSocket 메시지 세 계약을 한 app에 둔 DB 없는 명세(문서의 ~는 백틱이다. trioTree가 바꿔 쓴다)
package cli_test

// trioSpecs is one app with the three contracts and no database. Greet goes
// out through every door; Tell publishes to the in-memory queue on a topic
// named like the ws message news, which only Push and Work send. The
// variants of TestTrio edit it. "~" stands for a backquote.
var trioSpecs = map[string]string{
	"manifest.yaml": `apiVersion: yongol/v1
kind: Project
metadata: {name: trio, version: '0.1.0'}
roles: [{id: member, desc: 방에 들어올 수 있는 사용자}, {id: visitor, desc: 방에 들어올 수 없는 사용자}]
backend:
  module: example.org/trio
  controller: [openapi, opencli, asyncapi]
  tangdown: ko
  auth: {type: jwt, secret_env: JWT_SECRET, user_table: users, claims: {ID: "id:int64", Role: "role:string"}}
  rate_limit: {Login: {rate: 100, period: 1m}}
  http: {port: 8080, body_limit: 64KiB, trusted_proxies: ["10.0.0.0/8"]}
  ws: {port: 8443}
hub: {roles: [member]}
frontend: {enabled: false}
`,
	"dbs/main/users.sql": goodDDL,
	"hub/features.yaml": `features:
  - id: room
    name: 방
    desc: 방에서 말을 주고받는다
    ops:
      - {op: Greet, path: ["GET /hello/{name}", hub hello, RECEIVE /ws], desc: 인사한다}
      - {op: Join, path: RECEIVE /ws, desc: 방에 들어간다}
      - {op: Work, path: RECEIVE /ws, desc: 시작을 알리고 오래 일한다}
      - {op: Login, path: POST /login, desc: 로그인한다, public: true}
      - {op: Push, path: POST /push, desc: 연결 하나에 소식을 보낸다}
      - {op: Tell, path: POST /tell, desc: 소식을 큐에 넣는다, publish: [{topic: news, message: {body: string}}]}
      - {op: Heard, path: GET /heard, desc: 큐에서 들은 소식을 센다}
      - {op: Serve, path: hub serve, desc: 서버를 띄운다}
    topics:
      - {topic: news, handle: OnNews, message: {body: string}}
`,
	"hub/api/openapi.yaml": `openapi: 3.1.0
info: {title: trio, version: "1.0.0"}
paths:
  /hello/{name}:
    get:
      operationId: Greet
      security: [{bearerAuth: []}]
      parameters: [{name: name, in: path, required: true, schema: {type: string, maxLength: 10}}]
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, required: [hello], properties: {hello: {type: string}}}}}}
  /login:
    post:
      operationId: Login
      security: []
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, required: [hello], properties: {hello: {type: string}}}}}}
  /push:
    post:
      operationId: Push
      security: [{bearerAuth: []}]
      requestBody: {required: true, content: {application/json: {schema: {type: object, required: [to, body], properties: {to: {type: string}, body: {type: string}}}}}}
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, required: [sent], properties: {sent: {type: boolean}}}}}}
  /tell:
    post:
      operationId: Tell
      security: [{bearerAuth: []}]
      requestBody: {required: true, content: {application/json: {schema: {type: object, required: [body], properties: {body: {type: string}}}}}}
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, required: [told], properties: {told: {type: string}}}}}}
  /heard:
    get:
      operationId: Heard
      security: [{bearerAuth: []}]
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, required: [count], properties: {count: {type: integer, format: int64}}}}}}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer, bearerFormat: JWT}
`,
	"hub/api/opencli.yaml": `opencliVersion: 1.0.0-alpha.16
info: {title: Hub, version: "1.0.0", binary: hub}
commands:
  hub hello:
    kind: action
    x-tangdown: Greet
    args: [{name: name, type: string, required: true}]
  hub serve: {kind: action}
`,
	"hub/api/asyncapi.yaml": `asyncapi: 3.1.0
info: {title: trio, version: "1.0.0"}
servers:
  main:
    host: 127.0.0.1:8443
    protocol: ws
    security: [{$ref: '#/components/securitySchemes/bearer'}]
channels:
  room:
    address: /ws
    x-yongol-error: rejected
    messages:
      greet: {$ref: '#/components/messages/greet'}
      greeted: {$ref: '#/components/messages/greeted'}
      join: {$ref: '#/components/messages/join'}
      joined: {$ref: '#/components/messages/joined'}
      work: {$ref: '#/components/messages/work'}
      worked: {$ref: '#/components/messages/worked'}
      news: {$ref: '#/components/messages/news'}
      rejected: {$ref: '#/components/messages/rejected'}
operations:
  Greet:
    action: receive
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/greet'}]
    reply:
      channel: {$ref: '#/channels/room'}
      messages: [{$ref: '#/channels/room/messages/greeted'}]
  Join:
    action: receive
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/join'}]
    reply:
      channel: {$ref: '#/channels/room'}
      messages: [{$ref: '#/channels/room/messages/joined'}]
  Work:
    action: receive
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/work'}]
    reply:
      channel: {$ref: '#/channels/room'}
      messages: [{$ref: '#/channels/room/messages/worked'}]
  News:
    action: send
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/news'}]
components:
  securitySchemes:
    bearer: {type: http, scheme: bearer}
  messages:
    greet:
      payload:
        type: object
        required: [type, name]
        additionalProperties: false
        properties: {type: {const: greet}, name: {type: string}}
    greeted:
      payload:
        type: object
        required: [type, hello]
        properties: {type: {const: greeted}, hello: {type: string}}
    join:
      correlationId: {location: $message.payload#/id}
      payload:
        type: object
        required: [type, id, room_name]
        additionalProperties: false
        properties: {type: {const: join}, id: {type: string}, room_name: {type: string}}
    joined:
      correlationId: {location: $message.payload#/re}
      payload:
        type: object
        required: [type, re, room_name, connection, who]
        properties: {type: {const: joined}, re: {type: string}, room_name: {type: string}, connection: {type: string}, who: {type: [string, integer]}}
    work:
      payload:
        type: object
        required: [type]
        properties: {type: {const: work}}
    worked:
      payload:
        type: object
        required: [type, done]
        properties: {type: {const: worked}, done: {type: boolean}}
    news:
      payload:
        type: object
        required: [type, body]
        properties: {type: {const: news}, body: {type: string}}
    rejected:
      correlationId: {location: $message.payload#/re}
      payload:
        type: object
        required: [type, status, code, message]
        properties: {type: {const: rejected}, status: {type: integer}, code: {type: string}, message: {type: string}, re: {type: string}}
`,
	"hub/services/room/Greet.md": `# 인사

## tangdown:주제
- 이 문서는 ~room~ 의 ~Greet~ 이다

## tangdown:참조
- ~response~ 는 ~tangstd/response~ 에서 참조한다

## tangdown:업무
- ~Greet~ 를 한다면
  1. {hello: 맥락["request"]["name"]} 로 ~response~.~JSON~ 한다
`,
	"hub/services/room/Join.md": `# 방에 들어간다

## tangdown:주제
- 이 문서는 ~room~ 의 ~Join~ 이다

## tangdown:참조
- ~response~ 는 ~tangstd/response~ 에서 참조한다
- ~error~ 는 ~tangstd/errors~ 에서 참조한다
- ~expression~ 은 ~tangstd/expression~ 에서 참조한다

## tangdown:규칙
- ~닫힌 방 아님~ 은 {value: 맥락["request"]["room-name"], target: "closed"} 를 기준으로 하는 ~expression~.~NotEquals~ 쓰는 규칙이다
- ~고장 난 방 아님~ 은 {value: 맥락["request"]["room-name"], target: "broken"} 을 기준으로 하는 ~expression~.~NotEquals~ 쓰는 규칙이다

## tangdown:사안
- ~열림~ 의 경우에
  1. ~닫힌 방 아님~ 은 일반 규칙이다
- ~멀쩡함~ 의 경우에
  1. ~고장 난 방 아님~ 은 일반 규칙이다

## tangdown:업무
- ~Join~ 을 한다면
  1. ~열림~ 이 아니면 {code: 409, message: "Room is closed"} 로 ~error~.~Response~ 한다
  2. ~멀쩡함~ 이 아니면 {code: 503, message: "Room is broken"} 로 ~error~.~Response~ 한다
  3. {room-name: 맥락["request"]["room-name"], connection: 맥락["client"]["connection"], who: 맥락["current-claim"]["id"]} 로 ~response~.~JSON~ 한다
`,
	"hub/services/room/Work.md": `# 오래 걸리는 일

## tangdown:주제
- 이 문서는 ~room~ 의 ~Work~ 이다

## tangdown:참조
- ~response~ 는 ~tangstd/response~ 에서 참조한다
- ~알림~ 은 ~yongol/async~ 에서 참조한다
- ~귀~ 는 ~consumer/pkg/ear~ 에서 참조한다

## tangdown:업무
- ~Work~ 를 한다면
  1. {to: 맥락["client"]["connection"], payload: {body: "started"}} 로 ~알림~.~News~ 해서 {sent: 맥락["sent"]} 에 쓴다
  2. ~귀~.~Wait~ 한다
  3. {done: 맥락["sent"]} 로 ~response~.~JSON~ 한다
`,
	"hub/services/room/Login.md": `# 로그인

## tangdown:주제
- 이 문서는 ~room~ 의 ~Login~ 이다

## tangdown:참조
- ~response~ 는 ~tangstd/response~ 에서 참조한다

## tangdown:업무
- ~Login~ 을 한다면
  1. {hello: "you"} 로 ~response~.~JSON~ 한다
`,
	"hub/services/room/Push.md": `# 연결에 보내기

## tangdown:주제
- 이 문서는 ~room~ 의 ~Push~ 이다

## tangdown:참조
- ~response~ 는 ~tangstd/response~ 에서 참조한다
- ~알림~ 은 ~yongol/async~ 에서 참조한다

## tangdown:업무
- ~Push~ 를 한다면
  1. {to: 맥락["request"]["to"], payload: {body: 맥락["request"]["body"]}} 로 ~알림~.~News~ 해서 {sent: 맥락["sent"]} 에 쓴다
  2. {sent: 맥락["sent"]} 로 ~response~.~JSON~ 한다
`,
	"hub/services/room/Tell.md": `# 큐에 넣기

## tangdown:주제
- 이 문서는 ~room~ 의 ~Tell~ 이다

## tangdown:참조
- ~response~ 는 ~tangstd/response~ 에서 참조한다
- ~큐~ 는 ~tangstd/queue~ 에서 참조한다

## tangdown:업무
- ~Tell~ 을 한다면
  1. {topic: "news", payload: {body: 맥락["request"]["body"]}} 로 ~큐~.~Publish~ 한다
  2. {told: 맥락["request"]["body"]} 로 ~response~.~JSON~ 한다
`,
	"hub/services/room/OnNews.md": `# 큐에서 듣기

## tangdown:주제
- 이 문서는 ~room~ 의 ~OnNews~ 이다

## tangdown:참조
- ~귀~ 는 ~consumer/pkg/ear~ 에서 참조한다

## tangdown:업무
- ~OnNews~ 를 한다면
  1. {body: 맥락["message"]["body"]} 로 ~귀~.~Hear~ 한다
`,
	"hub/services/room/Heard.md": `# 들은 수

## tangdown:주제
- 이 문서는 ~room~ 의 ~Heard~ 이다

## tangdown:참조
- ~response~ 는 ~tangstd/response~ 에서 참조한다
- ~귀~ 는 ~consumer/pkg/ear~ 에서 참조한다

## tangdown:업무
- ~Heard~ 를 한다면
  1. ~귀~.~Count~ 해서 {count: 맥락["count"]} 에 쓴다
  2. {count: 맥락["count"]} 로 ~response~.~JSON~ 한다
`,
	"hub/services/room/Serve.md": `# 서버

## tangdown:주제
- 이 문서는 ~room~ 의 ~Serve~ 이다

## tangdown:참조
- ~서버~ 는 ~yongol/serve~ 에서 참조한다

## tangdown:업무
- ~Serve~ 를 한다면
  1. ~서버~.~Run~ 한다
`,
	"hub/custom/pkg/ear/ear.go": `package ear

import (
	"sync/atomic"
	"time"

	"github.com/tangine/tangine/go/pkg/tangine"
)

var count atomic.Int64

// Hear counts one message of the queue.
func Hear(ctx tangine.Context, backing tangine.Backing) error {
	if _, err := tangine.Arg[string](ctx, backing, "body"); err != nil {
		return err
	}
	count.Add(1)
	return nil
}

// Count is how many Hear has counted.
func Count(ctx tangine.Context, backing tangine.Backing) error {
	return backing.Set(ctx, "count", count.Load())
}

// Wait takes 1.5 seconds and fails when its context ends before.
func Wait(ctx tangine.Context, _ tangine.Backing) error {
	select {
	case <-time.After(1500 * time.Millisecond):
		return nil
	case <-tangine.GoContext(ctx).Done():
		return tangine.GoContext(ctx).Err()
	}
}

var Funcs = tangine.Registry{
	"Hear":  {Fn: Hear, Usage: "in:\n  body: string\n"},
	"Count": {Fn: Count, Usage: "out:\n  count: int64\n"},
	"Wait":  {Fn: Wait, Usage: ""},
}
`,
}
