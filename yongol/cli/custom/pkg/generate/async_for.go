//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what asyncFor — app의 ws·wss 문서에서 internal/async/<app>의 생성 값(채널과 send 오퍼레이션)
package generate

// asyncFor describes the package internal/async/<a.Pkg> from a's AsyncAPI
// document.
func asyncFor(module string, a backendApp) asyncData {
	doc := a.App.AsyncAPI
	d := asyncData{Module: module, App: a.Name, Pkg: a.Pkg, Dials: a.dials()}
	for _, ch := range doc.Channels {
		d.Channels = append(d.Channels, asyncChannelFor(ch, doc.Sends()))
	}
	for _, op := range doc.Sends() {
		d.Sends = append(d.Sends, asyncOperationFor(op, nil))
	}
	return d
}
