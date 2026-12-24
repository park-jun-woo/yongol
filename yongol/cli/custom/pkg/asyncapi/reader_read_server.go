//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.readServer — 서버 항목 하나의 주소·protocol과 그것이 뜻하는 역할. 역할을 모르면 진단하고 빈 역할
package asyncapi

import (
	"fmt"
	"strings"
)

func (r *reader) readServer(e entry) (Server, Role) {
	s := Server{Key: e.key.Value, Pos: r.pos(e.key)}
	body := r.follow(e.val)
	if ref := find(body, "$ref").val; body == nil || ref != nil {
		r.report(CodeRef, or(ref, find(e.val, "$ref").val), fmt.Sprintf("server %q: $ref does not resolve in this document", s.Key), "")
		return s, ""
	}
	protocol, security := find(body, "protocol").val, find(body, "security").key
	s.Host, s.Protocol = text(find(body, "host").val), text(protocol)
	s.ProtocolPos, s.SecurityPos = r.pos(protocol), r.pos(or(security, e.key))
	if (s.Protocol == "ws" || s.Protocol == "wss") && r.dials {
		return s, RoleSocketClient
	}
	if s.Protocol == "ws" || s.Protocol == "wss" {
		return s, RoleServer
	}
	if p := strings.ToLower(strings.TrimSpace(s.Protocol)); p == "" || p == "ws" || p == "wss" {
		r.report(CodeServer, or(protocol, e.key), fmt.Sprintf("protocol %q names no protocol", s.Protocol), "Write ws or wss in lower case, or the protocol of the outside broker")
		return s, ""
	}
	return s, RoleClient
}
