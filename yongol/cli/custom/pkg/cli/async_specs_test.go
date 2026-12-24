//ff:type feature=cli type=test
//ff:what asyncSpecs — 명령과 ws 서버가 함께 있는 올바른 명세(교차 검사 시험이 한 곳씩 깨뜨린다)
package cli

var asyncSpecs = map[string]string{
	"manifest.yaml": `apiVersion: yongol/v1
kind: Project
metadata: {name: relay, version: '0.1.0'}
roles: []
backend:
  module: example.com/relay
  controller: [opencli, asyncapi]
  tangdown: ko
  ws:
    port: 8443
    tls: {cert_env: WS_CERT, key_env: WS_KEY, client_ca_env: WS_CA}
frontend: {enabled: false}
`,
	"relay/features.yaml": `features:
  - id: room
    name: 방
    desc: 방을 다룬다
    ops:
      - {op: Join, path: RECEIVE /ws, desc: 방에 들어간다}
      - {op: Say, path: RECEIVE /ws, desc: 말을 전한다}
      - {op: Serve, path: relay serve, desc: 서버를 띄운다}
`,
	"relay/api/opencli.yaml": `opencliVersion: 1.0.0-alpha.16
info: {title: Relay, binary: relay, version: "1.0.0"}
commands:
  relay serve: {kind: action, x-tangdown: Serve}
`,
	"relay/api/asyncapi.yaml": `asyncapi: 3.1.0
info: {title: relay, version: "1.0.0"}
servers:
  main:
    host: 127.0.0.1:8443
    protocol: wss
    security: [{$ref: '#/components/securitySchemes/cert'}]
channels:
  relay:
    address: /ws
    messages:
      join: {$ref: '#/components/messages/join'}
      joined: {$ref: '#/components/messages/joined'}
      say: {$ref: '#/components/messages/say'}
      news: {$ref: '#/components/messages/news'}
operations:
  Join:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/join'}]
    reply:
      channel: {$ref: '#/channels/relay'}
      messages: [{$ref: '#/channels/relay/messages/joined'}]
  Say:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/say'}]
  News:
    action: send
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/news'}]
components:
  securitySchemes:
    cert: {type: X509}
  messages:
    join:
      correlationId: {location: $message.payload#/id}
      payload:
        type: object
        required: [type, id, room_name]
        properties: {type: {const: join}, id: {type: string}, room_name: {type: string}}
    joined:
      correlationId: {location: $message.payload#/re}
      payload:
        type: object
        required: [type, re, room_name, connection]
        properties: {type: {const: joined}, re: {type: string}, room_name: {type: string}, connection: {type: string}}
    say:
      payload:
        type: object
        required: [type, to, body]
        properties: {type: {const: say}, to: {type: string}, body: {type: string}}
    news:
      payload:
        type: object
        required: [type, body]
        properties: {type: {const: news}, body: {type: string}, note: {type: string}}
`,
	"relay/services/room/Join.md": `# 방에 들어간다

## tangdown:주제
- 이 문서는 ` + "`room` 의 `Join`" + ` 이다

## tangdown:참조
- ` + "`응답` 은 `tangstd/response`" + ` 에서 참조한다

## tangdown:업무
- ` + "`Join`" + ` 을 한다면
  1. {room-name: 맥락["request"]["room-name"], connection: 맥락["client"]["connection"]} 로 ` + "`응답`.`JSON`" + ` 한다
`,
	"relay/services/room/Say.md": `# 말을 전한다

## tangdown:주제
- 이 문서는 ` + "`room` 의 `Say`" + ` 이다

## tangdown:참조
- ` + "`알림` 은 `yongol/async`" + ` 에서 참조한다

## tangdown:업무
- ` + "`Say`" + ` 를 한다면
  1. {to: 맥락["request"]["to"], payload: {body: 맥락["request"]["body"]}} 로 ` + "`알림`.`News`" + ` 해서 {sent: 맥락["sent"]} 에 쓴다
`,
	"relay/services/room/Serve.md": `# 서버를 띄운다

## tangdown:주제
- 이 문서는 ` + "`room` 의 `Serve`" + ` 이다

## tangdown:참조
- ` + "`서버` 는 `yongol/serve`" + ` 에서 참조한다

## tangdown:업무
- ` + "`Serve`" + ` 를 한다면
  1. ` + "`서버`.`Run`" + ` 한다
`,
}
