//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckAsync — AsyncAPI ↔ features·TANGDOWN·manifest 교차 검사: 올바른 명세는 깨끗하고, 한 곳을 깨뜨리면 그 코드가 난다
package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckAsync(t *testing.T) {
	const (
		man, feat, doc = "manifest.yaml", "relay/features.yaml", "relay/api/asyncapi.yaml"
		join, say      = "relay/services/room/Join.md", "relay/services/room/Say.md"
		answer         = `  1. {room-name: 맥락["request"]["room-name"], connection: 맥락["client"]["connection"]} 로 `
		security       = "\n    security: [{$ref: '#/components/securitySchemes/cert'}]"
	)
	for _, c := range []struct {
		name string
		edit []string // file, from, to; repeated
		want string   // the codes, space separated
		text string
	}{
		{"good", nil, "", ""},
		{"op without operation", []string{feat, "op: Say, path: RECEIVE /ws", "op: Tell, path: RECEIVE /ws"}, "FTAAV-001 FTAAV-001 YGV-033", "has no receive operation of that name"},
		{"other address", []string{feat, "op: Join, path: RECEIVE /ws", "op: Join, path: RECEIVE /chat"}, "FTAAV-001", "received at /ws"},
		{"client document", []string{doc, "protocol: wss" + security, "protocol: kafka", say, "yongol/async", "tangstd/response", say, "{to: 맥락[\"request\"][\"to\"], payload: {body: 맥락[\"request\"][\"body\"]}} 로 `알림`.`News` 해서 {sent: 맥락[\"sent\"]} 에 쓴다", "`알림`.`NoContent` 한다"}, "FTAAV-001 FTAAV-001 YGV-034", "outside broker"},
		{"public op", []string{feat, "desc: 방에 들어간다", "desc: 방에 들어간다, public: true"}, "FTAAV-002", "public: true"},
		{"no security", []string{doc, security, "", doc, "\n  securitySchemes:\n    cert: {type: X509}", ""}, "FTAAV-002 FTAAV-002", "has no security"},
		{"no endpoint", []string{join, "- `Join` 을 한다면", "- `Enter` 를 한다면"}, "AATGV-001 YGV-033", "found 0"},
		{"unknown request key", []string{join, `["request"]["room-name"]`, `["request"]["room"]`}, "AATGV-002", `request["room"]`},
		{"query", []string{say, `["request"]["body"]`, `["query"]["body"]`}, "AATGV-002", "a message has none"},
		{"no answer", []string{join, "`응답`.`JSON`", "`응답`.`NoContent`"}, "AATGV-003 AATGV-003", "response.NoContent"},
		{"answer without reply", []string{doc, "\n    reply:\n      channel: {$ref: '#/channels/relay'}\n      messages: [{$ref: '#/channels/relay/messages/joined'}]", "", doc, "\n      joined: {$ref: '#/components/messages/joined'}", "", doc, "      correlationId: {location: $message.payload#/id}\n", ""}, "AATGV-003", "has no reply"},
		{"unknown answer key", []string{join, `connection: 맥락`, `connection-id: 맥락`}, "AATGV-003 AATGV-003", "required property connection"},
		{"answer through a flow", []string{join, answer + "`응답`.`JSON` 한다\n", "  1. `Answer` 한다\n- `Answer` 를 한다면\n" + answer + "`응답`.`JSON` 한다\n"}, "", ""},
		{"unknown send", []string{say, "`알림`.`News`", "`알림`.`Joined`"}, "YGV-034", "Funcs registry"},
		{"unknown send property", []string{say, "payload: {body:", "payload: {text:"}, "AATGV-004 AATGV-004", `"text" is not a property`},
		{"send without to", []string{say, `{to: 맥락["request"]["to"], payload`, "{payload"}, "AATGV-004", "without to"},
		{"payload by reference", []string{say, `payload: {body: 맥락["request"]["body"]}`, `payload: 맥락["request"]`}, "", ""},
		{"no listener", []string{man, "  ws:\n    port: 8443\n    tls: {cert_env: WS_CERT, key_env: WS_KEY, client_ca_env: WS_CA}\n", ""}, "AAMFV-001 AAMFV-001", "no backend.ws"},
		{"wss without tls", []string{man, "    tls: {cert_env: WS_CERT, key_env: WS_KEY, client_ca_env: WS_CA}\n", ""}, "AAMFV-001 AAMFV-001", "no backend.ws.tls"},
		{"ws with tls", []string{doc, "protocol: wss", "protocol: ws"}, "AAMFV-001", "speaks wss only"},
		{"no client CA", []string{man, ", client_ca_env: WS_CA", ""}, "AAMFV-001", "client_ca_env"},
		{"bearer without auth", []string{doc, "cert: {type: X509}", "cert: {type: http, scheme: bearer}"}, "AAMFV-001", "backend.auth"},
		{"no serve command", []string{"relay/services/room/Serve.md", "  1. `서버`.`Run` 한다", "  1. `Join` 한다", "relay/services/room/Serve.md", "## tangdown:참조\n- `서버` 는 `yongol/serve` 에서 참조한다\n\n", ""}, "OCTGV-002", "starts the servers"},
	} {
		ds := checkAll(yongol.ParseAll(writeTree(t, editedSpecs(t, asyncSpecs, c.edit))), "")
		got := strings.Fields(strings.ReplaceAll(codesText(ds), ",", " "))
		slices.Sort(got)
		if strings.Join(got, " ") != c.want || !strings.Contains(codesMessages(ds), c.text) {
			t.Errorf("%s: want %q with %q, got %v", c.name, c.want, c.text, ds)
		}
	}
}
