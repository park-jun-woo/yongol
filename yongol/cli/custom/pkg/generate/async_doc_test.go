//ff:func feature=generate type=test-helper control=sequence
//ff:what asyncDoc — 시험용 AsyncAPI 서버 문서: 채널 하나(/ws)에 op 속성으로 가르는 receive 하나와 답
package generate

import "strings"

// asyncDoc is an AsyncAPI server document with the one receive operation op
// on /ws. A frame is {"op": <op>}; the reply holds the id claim and the
// certificate URI of the client. security is the YAML list of the server.
func asyncDoc(protocol, security, op string) string {
	return strings.NewReplacer("PROTOCOL", protocol, "SECURITY", security, "OP", op).Replace(`asyncapi: 3.1.0
info: {title: t, version: "1"}
defaultContentType: application/json
servers:
  main: {host: "127.0.0.1:8443", protocol: PROTOCOL, security: SECURITY}
channels:
  main:
    address: /ws
    messages:
      ask: {$ref: '#/components/messages/ask'}
      answer: {$ref: '#/components/messages/answer'}
operations:
  OP:
    action: receive
    channel: {$ref: '#/channels/main'}
    messages: [{$ref: '#/channels/main/messages/ask'}]
    reply:
      channel: {$ref: '#/channels/main'}
      messages: [{$ref: '#/channels/main/messages/answer'}]
components:
  messages:
    ask: {payload: {type: object, required: [op], properties: {op: {const: OP}}}}
    answer: {payload: {type: object, properties: {id: {}, cert-uri: {}}}}
`)
}
