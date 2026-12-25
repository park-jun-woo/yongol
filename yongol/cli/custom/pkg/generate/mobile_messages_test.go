//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestMobileMessages — AsyncAPI의 방향·회신·연결 인증과 OpenAPI의 인증이 각각 두 플랫폼의 생성물에 반영되는지, 계약 한 곳만 바꾼 결과와 비교해 확인한다
package generate

import "testing"

func TestMobileMessages(t *testing.T) {
	base := mobileTree(t, "android, ios", nil)
	const async, open = "phone/api/asyncapi.yaml", "phone/api/openapi.yaml"
	for _, tc := range []struct{ name, file, src, old, new string }{
		{"direction", async, mobileAsyncAPI, "  RoomNews:\n    action: send", "  RoomNews:\n    action: receive"},
		{"reply", async, mobileAsyncAPI, "    reply: {channel: {$ref: '#/channels/room'}, messages: [{$ref: '#/channels/room/messages/roomAnswer'}]}\n  LeaveRoom:\n    action: receive\n    channel: {$ref: '#/channels/room'}\n    messages: [{$ref: '#/channels/room/messages/leaveRoom'}]\n", "  LeaveRoom:\n    action: receive\n    channel: {$ref: '#/channels/room'}\n    messages: [{$ref: '#/channels/room/messages/leaveRoom'}]\n    reply: {channel: {$ref: '#/channels/room'}, messages: [{$ref: '#/channels/room/messages/roomAnswer'}]}\n"},
		{"socket auth", async, mobileAsyncAPI, "security: [{type: http, scheme: bearer}]", "security: [{type: X509}]"},
		{"request auth", open, mobileOpenAPI, "      operationId: ReadPhoto\n", "      operationId: ReadPhoto\n      security: []\n"},
	} {
		t.Run(tc.name, func(t *testing.T) { expectMobileChange(t, base, tc.file, tc.src, tc.old, tc.new) })
	}
}
