//ff:func feature=generate type=util control=iteration dimension=1
//ff:what wsFor — WebSocket 리스너의 값(ws 서버 문서를 가진 app이 없으면 nil). backend.ws가 없거나 인증 없이 토큰을 요구하면 오류
package generate

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// wsFor returns the values of the WebSocket listener of apps, the apps with
// an AsyncAPI server document; nil without one. What the check AAMFV-001
// asks of the manifest and generated code cannot do without is an error.
func wsFor(m *manifest.Manifest, apps []backendApp) (*wsData, error) {
	if len(apps) == 0 {
		return nil, nil
	}
	if m.Backend.WS == nil {
		return nil, fmt.Errorf("backend.ws: missing, but app %q has an AsyncAPI server document", apps[0].Name)
	}
	d := &wsData{Port: m.Backend.WS.Port, TLS: tlsFor(m.Backend.WS.TLS, wsClientAuth(apps)), Limit: policyFor(m).Body}
	for _, a := range apps {
		w := wsAppFor(a)
		if w.Bearer && m.Backend.Auth == nil {
			return nil, fmt.Errorf("app %q: its AsyncAPI server takes bearer tokens, but there is no backend.auth", a.Name)
		}
		if w.Keys != "" && m.APIKeys() == nil {
			return nil, fmt.Errorf("app %q: its AsyncAPI server takes API keys, but there is no backend.auth.api_key", a.Name)
		}
		d.Hosts = d.Hosts || w.Hosts != ""
		d.Apps = append(d.Apps, w)
	}
	return d, nil
}
