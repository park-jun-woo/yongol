//ff:func feature=generate type=util control=iteration dimension=1
//ff:what wsAppFor — app 하나의 AsyncAPI 서버 문서에서 WebSocket 리스너 값(호스트·역할, 인증 대안, 채널)을 만든다
package generate

import "fmt"

// wsAppFor reads the listener values of a, an app with an AsyncAPI server
// document.
func wsAppFor(a backendApp) wsApp {
	doc := a.App.AsyncAPI
	w := wsApp{Pkg: a.Pkg}
	if len(a.Eff.Domains) > 0 {
		w.Hosts = fmt.Sprintf("%#v", a.Eff.Domains)
	}
	if len(a.Eff.Roles) > 0 {
		w.Roles = fmt.Sprintf("%#v", a.Eff.Roles)
	}
	var keys []string
	for _, s := range doc.Servers[0].Security {
		w.Cert = w.Cert || s.Type == "X509"
		w.Bearer = w.Bearer || s.Scheme == "bearer"
		if s.Type == "httpApiKey" {
			keys = append(keys, s.Name)
		}
	}
	if keys != nil {
		w.Keys = fmt.Sprintf("%#v", keys)
	}
	for _, ch := range doc.Channels {
		w.Channels = append(w.Channels, wsChannelFor(a, ch))
	}
	return w
}
