//ff:func feature=manifest type=util control=sequence
//ff:what listeners — backend.http.tls와 backend.ws.tls 가운데 적은 것(null로 적은 것도)
package manifest

// listeners lists the tls blocks the manifest writes. A tls key holding
// null is written too: taking it for absent would open a plain listener.
func listeners(in *input) []listener {
	var out []listener
	h, w := in.m.Backend.HTTP, in.m.Backend.WS
	if h != nil && (h.TLS != nil || in.written("backend.http.tls")) {
		out = append(out, listener{Path: "backend.http.tls", TLS: h.TLS, Kind: ControllerOpenAPI, Opened: in.e.Has(ControllerOpenAPI)})
	}
	if w != nil && (w.TLS != nil || in.written("backend.ws.tls")) {
		out = append(out, listener{Path: "backend.ws.tls", TLS: w.TLS, Kind: ControllerAsyncAPI, Opened: in.e.Has(ControllerAsyncAPI)})
	}
	return out
}
