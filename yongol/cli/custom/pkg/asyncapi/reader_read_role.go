//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.readRole — servers를 읽고 protocol로 역할을 정한다. 서버가 없거나 두 쪽이 섞이면 AAV-003
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

func (r *reader) readRole() {
	info := find(r.root, "info")
	r.doc = &Document{Path: r.file, Version: supportedVersion, Pos: r.pos(r.root), Info: Info{
		Title: text(find(info.val, "title").val), Version: text(find(info.val, "version").val),
		Description: text(find(info.val, "description").val), Pos: r.pos(info.key),
	}}
	servers := find(r.root, "servers")
	if len(entries(servers.val)) == 0 {
		r.report(CodeServer, or(servers.key, r.root), "the document names no server, so it does not say whether this app is the WebSocket server", "Add servers with one entry: host and protocol ws or wss")
		return
	}
	for _, e := range entries(servers.val) {
		s, role := r.readServer(e)
		if r.doc.Role != "" && role != "" && role != r.doc.Role {
			at := s.ProtocolPos
			r.diags = append(r.diags, diagnostic.Diagnostic{Pos: at, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeServer,
				Message: "one document cannot mix ws or wss servers (this app accepts connections) with other protocols (this app connects to a broker)"})
			continue
		}
		r.doc.Servers = append(r.doc.Servers, s)
		r.doc.Role = role
	}
}
