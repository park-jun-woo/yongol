//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what parse — 오퍼레이션 이름(send의 예약 이름 포함), 메시지 개수(생략과 []의 구별), 참조 자리, 답, 쓰이지 않는 메시지
package asyncapi

import "testing"

func TestParseOperations(t *testing.T) {
	const (
		join  = "messages: [{$ref: '#/channels/relay/messages/join'}]"
		leave = "    messages: [{$ref: '#/channels/relay/messages/leave'}]\n"
		news  = "messages: [{$ref: '#/channels/relay/messages/news'}]"
		reply = "      channel: {$ref: '#/channels/relay'}\n"
		done  = "      messages: [{$ref: '#/channels/relay/messages/joined'}]\n"
	)
	for _, tc := range []struct{ old, new, want string }{
		{"  Leave:", "  leave:", "26:3 AAV-008"},
		{"  Leave:", "  Leave_room:", "26:3 AAV-008"},
		{"  News:", "  Funcs:", "30:3 AAV-008"},
		{"  News:", "  Hub:", "30:3 AAV-008"},
		{"  Leave:", "  Hub:", ""},
		{leave, "", "26:3 AAV-009"},
		{leave, "    messages: []\n", "29:5 AAV-009"},
		{join, "messages: [{$ref: '#/channels/relay/messages/join'}, {$ref: '#/channels/relay/messages/news'}]", "22:5 AAV-009"},
		{join, "messages: [{$ref: '#/components/messages/join'}]", "22:23 AAV-002"},
		{join, "messages: [{$ref: '#/channels/relay/messages/none'}]", "22:23 AAV-002"},
		{join, "messages: [{$ref: '#/channels/relay/messages/join', title: a}]", "22:57 AAV-002"},
		{"channel: {$ref: '#/channels/relay'}", "channel: {$ref: '#/channels/none'}", "21:21 AAV-002"},
		{"channel: {$ref: '#/channels/relay'}", "channel: {$ref: 'b.yaml#/channels/relay'}", "21:21 AAV-002"},
		{"  News:\n", "  Copy: {$ref: '#/operations/News'}\n  News:\n", "30:16 AAV-002"},
		{reply, "", "23:5 AAV-009"},
		{done, "", "23:5 AAV-009"},
		{done, "      messages: []\n", "25:7 AAV-009"},
		{done, done + "      address: {location: $message.payload#/a}\n", "26:7 AAV-004"},
		{reply, "      channel: {$ref: '#/channels/none'}\n", "24:23 AAV-002"},
		{news, news + "\n    reply: {channel: {$ref: '#/channels/relay'}}", "34:5 AAV-009"},
		{"operations:\n", "  other: {address: /b, messages: {}}\noperations:\n  Other: {action: send, channel: {$ref: '#/channels/other'}, messages: []}\n", "20:62 AAV-009"},
		{"operations:\n", "operations: {}\nx-old:\n", "18:1 AAV-009"},
		{"operations:\n", "x-old:\n", "1:1 AAV-009"},
		{"    x-yongol-error: rejected\n", "", "16:7 AAV-009"},
		{"      rejected: {", "      extra: {payload: {type: object}}\n      rejected: {", "17:7 AAV-009"},
		{"    messages:\n      join: {$ref: '#/components/messages/join'}", "    messages:\n      join: {$ref: '#/components/schemas/room'}", "13:20 AAV-002"},
	} {
		_, ds := parse("a.yaml", []byte(edited(t, tc.old, tc.new)))
		if got := diagLines(ds); got != tc.want {
			t.Errorf("%s\n got %s, want %s (%v)", tc.new, got, tc.want, ds)
		}
	}
}
