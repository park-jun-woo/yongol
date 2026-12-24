//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what parse — payload(AAV-010), 프레임 가르기(AAV-011), 거절 메시지(AAV-012), correlationId(AAV-013)의 통과와 실패
package asyncapi

import "testing"

func TestParseMessages(t *testing.T) {
	const (
		leave  = "type: {const: leave}"
		status = "status: {type: integer}"
		re     = "          re: {type: string}\n"
		joined = "      correlationId: {location: $message.payload#/re}\n"
		join   = "      correlationId: {location: $message.payload#/id}\n"
		body   = "          body: {type: string}\n"
		news   = "    news:\n"
		reqd   = "required: [type]\n"
	)
	for _, tc := range []struct{ old, new, want string }{
		{news, news + "      summary: a\n    empty: {}\n    push:\n", "69:5 AAV-010, 71:5 AAV-010"},
		{body, body + "    list: {payload: {type: array}}\n", "74:28 AAV-010"},
		{body, body + "    any: {payload: true}\n", "74:20 AAV-001"},
		{body, body + "    maybe: {payload: {type: [object]}}\n", "74:29 AAV-010"},
		{reqd, "required: [type, room]\n", "65:26 AAV-010"},
		{body, body + "          Body: {type: string}\n", "74:11 AAV-010"},
		{body, body + "          본문: {type: string}\n", "74:11 AAV-010"},
		{leave, "type: {const: join}", "29:5 AAV-011"},
		{leave, "type: {enum: [leave]}", "29:5 AAV-011"},
		{leave, "type: {const: {a: 1}}", "29:5 AAV-011"},
		{leave, "type: {const: null}", "29:5 AAV-011"},
		{leave, "type: {const: 1}", ""},
		{reqd, "required: []\n", "29:5 AAV-011"},
		{"x-yongol-error: rejected", "x-yongol-error: none", "11:21 AAV-012"},
		{"x-yongol-error: rejected", "x-yongol-error: [rejected]", "11:21 AAV-012"},
		{status, "status: {type: string}", "81:11 AAV-012"},
		{status, "status: {type: integer, minimum: 400}", "81:11 AAV-012"},
		{status, "status: {type: integer, format: int32, description: a, x-a: 1}", ""},
		{status, "status: {type: integer}\n          detail: {type: string}", "82:11 AAV-012"},
		{status, "status: {type: integer}\n          version: {const: 2}", ""},
		{"required: [type, status]\n", "required: [type, status, re]\n", "84:11 AAV-012"},
		{"required: [type, status]\n", "required: [type, status]\n        maxProperties: 9\n", "79:9 AAV-012"},
		{join, "", "54:33 AAV-013, 74:33 AAV-013"},
		{joined, "", "45:33 AAV-013"},
		{join, "      correlationId: {location: $message.header#/id}\n", "45:33 AAV-013"},
		{join, "      correlationId: {location: $message.payload#/id/a}\n", "45:33 AAV-013"},
		{join, "      correlationId: {location: $message.payload#/none}\n", "45:33 AAV-013"},
		{join, "      correlationId: {location: $message.payload#/tree}\n", "45:33 AAV-013"},
		{re, "          re: {type: integer}\n", "45:33 AAV-013"},
		{"required: [type, id, room]", "required: [type, room]", "45:33 AAV-013"},
		{body, body + "          re: {type: string}\n", ""},
	} {
		_, ds := parse("a.yaml", []byte(edited(t, tc.old, tc.new)))
		if got := diagLines(ds); got != tc.want {
			t.Errorf("%s\n got %s, want %s (%v)", tc.new, got, tc.want, ds)
		}
	}
}
