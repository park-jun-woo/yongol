//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what readFrames — 쌍마다 다른 속성으로 갈라도 된다. 수 const는 표기가 달라도 같은 값이고, 서로 다른 큰 정수는 다르다
package asyncapi

import (
	"fmt"
	"testing"
)

func TestFramesPairwise(t *testing.T) {
	const doc = `asyncapi: 3.1.0
info: {title: a, version: "1"}
servers: {main: {host: a, protocol: ws}}
channels:
  c:
    address: /
    messages:
      a: {payload: {type: object, required: [k, v], properties: {v: {const: 1}, k: {const: x}}}}
      b: {payload: {type: object, required: [k, v], properties: {v: {const: %s}, k: {const: x}}}}
      c: {payload: {type: object, required: [k], properties: {k: {const: true}}}}
operations:
  A: {action: receive, channel: {$ref: '#/channels/c'}, messages: [{$ref: '#/channels/c/messages/a'}]}
  B: {action: receive, channel: {$ref: '#/channels/c'}, messages: [{$ref: '#/channels/c/messages/b'}]}
  C: {action: receive, channel: {$ref: '#/channels/c'}, messages: [{$ref: '#/channels/c/messages/c'}]}
`
	for value, want := range map[string]string{"2": "", "1.5": "", "'1'": "", "1.0": "13:57 AAV-011", "1e0": "13:57 AAV-011", "0x1": "13:57 AAV-011", "1e999": ""} {
		d, ds := parse("a.yaml", []byte(fmt.Sprintf(doc, value)))
		if got := diagLines(ds); got != want {
			t.Errorf("%s: got %s, want %s", value, got, want)
			continue
		}
		if d != nil && (len(d.Channels[0].Frames[0].Signature) != 2 || d.Channels[0].Frames[0].Signature[0].Name != "v" || len(d.Channels[0].Frames[2].Signature) != 1) {
			t.Errorf("%s: frames %+v", value, d.Channels[0].Frames)
		}
	}
}
