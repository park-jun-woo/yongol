//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what resolveTransports — 백엔드 전송 방식과 블록을 적은 app마다의 유효 전송 방식(app 이름 순). 인증 없으면 비움
package manifest

// resolveTransports lists the backend transport and the effective transport
// of every declared app block, in app-name order. Without auth it is empty.
// An app folder without a block uses the backend transport.
func resolveTransports(authMode string, apps map[string]*App) []Transport {
	if authMode == "" {
		return nil
	}
	ts := []Transport{{Path: "backend.auth.mode", Mode: authMode}}
	for _, name := range sortedKeys(apps) {
		mode := authMode
		if a := apps[name]; a != nil && a.AuthMode != "" {
			mode = a.AuthMode
		}
		ts = append(ts, Transport{Path: name + ".auth_mode", Mode: mode})
	}
	return ts
}
