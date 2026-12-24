//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what parse — 공식 스키마 위반(AAV-001)이 고칠 자리 하나와 읽을 수 있는 문구로 좁혀진다. payload는 draft-07로 본다
package asyncapi

import (
	"strings"
	"testing"
)

func TestParseSpec(t *testing.T) {
	for _, tc := range []struct{ old, new, want, message string }{
		{"info: {title: 중계, version: \"1.0.0\"}", "info: {title: 중계}", "2:1 AAV-001", "missing property 'version'"},
		{`version: "1.0.0"`, "version: 1.0", "2:32 AAV-001", "want string"},
		{"action: receive", "action: recieve", "20:13 AAV-001", "'send', 'receive'"},
		{"address: /ws", "adress: /ws", "10:5 AAV-001", `no key "adress"`},
		{"    protocol: ws\n", "", "4:3 AAV-001", "missing property 'protocol'"},
		{"room: {type: string, minLength: 1}", "room: {type: strng}", "38:18 AAV-001", "'string'"},
		{"room: {type: string, minLength: 1}", "room: {type: string, minLength: -1}", "38:37 AAV-001", "minimum"},
		{"room: {type: string, minLength: 1}", "room: {pattern: '(?=a)'}", "38:21 AAV-001", "not valid regex"},
		{"{type: http, scheme: bearer}", "{type: http}", "36:5 AAV-001", "missing property 'scheme'"},
		{"{type: http, scheme: bearer}", "{type: openIdConnect}", "36:5 AAV-001", "missing property 'openIdConnectUrl'"},
		{"{type: http, scheme: bearer}", "{type: password}", "36:5 AAV-001", "matches none of the objects"},
		{"[{$ref: '#/components/securitySchemes/user'}]", "[{$ref: 5}]", "7:23 AAV-001", "want string"},
		{"    room: {type", "    my room: {type", "38:5 AAV-001", `component name "my room"`},
		{"info: {title: 중계, version: \"1.0.0\"}\n", "", "1:1 AAV-001", "missing property 'info'"},
		{"info:", "foo: 1\ninfo:", "2:1 AAV-001", `no key "foo" at /`},
		{"re: {type: string}", "re: {pattern: '(?=a)'}", "61:25 AAV-001", "not valid regex"},
		{"components:\n", "components:\n  x-note: {a b: 1}\n", "", ""},
	} {
		_, ds := parse("a.yaml", []byte(edited(t, tc.old, tc.new)))
		if got := diagLines(ds); got != tc.want || len(ds) > 0 && !strings.Contains(ds[0].Message, tc.message) {
			t.Errorf("%s: got %v, want %s %s", tc.new, ds, tc.want, tc.message)
		}
	}
}
