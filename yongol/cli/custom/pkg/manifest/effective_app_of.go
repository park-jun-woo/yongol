//ff:func feature=manifest type=util control=sequence
//ff:what Effective.App — app 이름의 유효값: 블록을 적었으면 그 값, 아니면 루트 값(접두사 없음, 호스트 제한 없음)
package manifest

// App returns the effective settings of the app folder name: its resolved
// block when the manifest declares one, else the root values (no route
// prefix, backend.auth.mode, backend.cors, any host).
func (e *Effective) App(name string) EffectiveApp {
	if a, ok := e.Apps[name]; ok {
		return a
	}
	return EffectiveApp{Name: name, AuthMode: e.AuthMode, CORS: e.cors}
}
