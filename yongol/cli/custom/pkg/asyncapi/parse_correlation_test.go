//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what parse — 답이 없는 receive의 correlationId는 거절 메시지에 자리가 있을 때만 되고, 거절 메시지의 것도 요청 쪽 짝이 있어야 한다
package asyncapi

import "testing"

func TestParseCorrelation(t *testing.T) {
	const (
		reply = "    reply:\n      channel: {$ref: '#/channels/relay'}\n      messages: [{$ref: '#/channels/relay/messages/joined'}]\n"
		used  = "      joined: {$ref: '#/components/messages/joined'}\n"
		re    = "      correlationId: {location: $message.payload#/re}\n"
		join  = "      correlationId: {location: $message.payload#/id}\n"
	)
	for _, tc := range []struct {
		name  string
		edits []string
		want  string
	}{
		{"rejection only", []string{reply, "", used, ""}, ""},
		{"no counterpart", []string{reply, "", used, "", "    rejected:\n" + re, "    rejected:\n"}, "41:33 AAV-013, 79:11 AAV-012"},
		{"rejection alone", []string{join, "", re, ""}, "73:33 AAV-013"},
		{"none", []string{join, "", re, "", re, ""}, "81:11 AAV-012"},
		{"rejection of another type", []string{"          re: {type: string}\n    leave", "          re: {type: string}\n    leave", "          message: {type: string}\n          re: {type: string}", "          message: {type: string}\n          re: {type: integer}"}, "45:33 AAV-013"},
		{"on a send", []string{"    news:\n", "    news:\n" + re, "          body: {type: string}\n", "          re: {type: string}\n"}, "70:33 AAV-013"},
	} {
		_, ds := parse("a.yaml", []byte(edited(t, tc.edits...)))
		if got := diagLines(ds); got != tc.want {
			t.Errorf("%s: got %s, want %s (%v)", tc.name, got, tc.want, ds)
		}
	}
}
