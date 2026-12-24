//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what parse — 클라이언트 선언은 부분집합 규칙 없이 참조만 본다: 문서 안 $ref의 대상과 오퍼레이션·답·채널 servers의 자리
package asyncapi

import (
	"strings"
	"testing"
)

func TestParseClient(t *testing.T) {
	const doc = `asyncapi: 3.1.0
id: 'urn:a'
info: {title: a, version: "1", license: {name: MIT}}
servers:
  b: {$ref: '#/components/servers/broker'}
channels:
  q~1x/y:
    address: null
    servers: [{$ref: '#/servers/b'}]
    messages:
      m: {$ref: '#/components/messages/m'}
      n: {headers: {$ref: 'other.yaml#/h'}, examples: [{payload: {$ref: '#/none'}}]}
operations:
  take:
    action: receive
    channel: {$ref: '#/channels/q~01x~1y'}
    traits: [{$ref: '#/components/operationTraits/t'}]
    reply: {address: {location: $message.header#/r}, channel: {$ref: '#/channels/q~01x~1y'}}
  put: {$ref: '#/components/operations/put'}
  none: {action: send, channel: {$ref: '#/channels/q%7E01x~1y'}, messages: [], reply: {address: {location: $message.header#/r}}}
components:
  servers: {broker: {host: '{h}', protocol: kafka, variables: {h: {}}}}
  messages: {m: {payload: {properties: {$ref: {type: string}}}}}
  operationTraits: {t: {bindings: {kafka: {}}}}
  operations: {put: {action: send, channel: {$ref: '#/channels/q~01x~1y'}}}
`
	for _, tc := range []struct{ old, new, want string }{
		{"", "", ""},
		{"components/messages/m'", "components/messages/x'", "11:17 AAV-002"},
		{"operationTraits/t'", "operationTraits/x'", "17:21 AAV-002"},
		{"#/servers/b", "#/components/servers/broker", "9:22 AAV-002"},
		{"channel: {$ref: '#/channels/q~01x~1y'}\n    traits", "channel: {$ref: '#/components/messages/m'}\n    traits", "16:21 AAV-002"},
		{"messages: []", "messages: [{$ref: '#/components/messages/m'}]", "20:84 AAV-002"},
		{"#/components/operations/put", "#/components/operations/%zz", "19:15 AAV-001"},
		{"#/components/servers/broker", "#components", "5:13 AAV-002"},
		{"#/components/servers/broker", "#/channels/q~01x~1y", "5:3 AAV-003"},
		{"#/components/servers/broker", "b.yaml#/a", "5:13 AAV-002"},
		{"{host: '{h}', protocol: kafka, variables: {h: {}}}", "{$ref: 'b.yaml#/a'}", "22:28 AAV-002"},
		{"{payload: {properties: {$ref: {type: string}}}}", "{$ref: 'b.yaml#/m'}", ""},
		{"#/components/messages/m'", "#/channels/q~01x~1y/servers/0'", ""},
		{"#/components/messages/m'", "#/channels/q~01x~1y/servers/1'", "11:17 AAV-002"},
		{"#/components/messages/m'", "#/channels/q~01x~1y/messages/m'", "11:17 AAV-002"},
	} {
		d, ds := parse("a.yaml", []byte(strings.Replace(doc, tc.old, tc.new, 1)))
		if got := diagLines(ds); got != tc.want {
			t.Errorf("%s: got %s, want %s (%v)", tc.new, got, tc.want, ds)
		}
		if tc.want == "" {
			checkClientDoc(t, d)
		}
	}
}
