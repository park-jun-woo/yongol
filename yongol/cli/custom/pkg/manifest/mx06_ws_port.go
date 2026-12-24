//ff:func feature=manifest type=rule control=selection
//ff:what mx06WSPort — backend.ws가 자기 포트를 갖지 못한다: asyncapi가 선언되지 않았거나, port가 없거나 범위 밖이거나, HTTP 서버의 포트와 같다
package manifest

import "strconv"

// mx06WSPort finds a backend.ws that gives the WebSocket server no port of
// its own.
func mx06WSPort(in *input) []Finding {
	w := in.m.Backend.WS
	switch {
	case w == nil:
		return nil
	case !in.e.Has(ControllerAsyncAPI):
		return []Finding{{Path: "backend.ws", Message: "backend.ws is declared, but backend.controller does not declare asyncapi, so there is no WebSocket server"}}
	case w.Port < 1 || w.Port > 65535:
		return []Finding{{Path: "backend.ws.port", Message: "backend.ws.port " + strconv.Itoa(w.Port) + " must be between 1 and 65535; it has no default"}}
	case in.e.Has(ControllerOpenAPI) && w.Port == in.e.HTTPPort:
		return []Finding{{Path: "backend.ws.port", Message: "backend.ws.port " + strconv.Itoa(w.Port) + " is also the port of the HTTP server (backend.http.port, default " + strconv.Itoa(DefaultHTTPPort) + ")"}}
	}
	return nil
}
