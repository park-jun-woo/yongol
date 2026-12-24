//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what resolveApps — manifest에 블록을 적은 app마다 auth_mode·cors 상속
package manifest

// resolveApps applies inheritance to every app block the manifest
// declares. An app folder without a block is resolved by Effective.App.
func resolveApps(m *Manifest, authMode string) map[string]EffectiveApp {
	out := make(map[string]EffectiveApp, len(m.Apps))
	for name, a := range m.Apps {
		decl := mdApp(a)
		cors := decl.CORS
		if cors == nil {
			cors = m.Backend.CORS
		}
		out[name] = EffectiveApp{Name: name, RoutePrefix: decl.RoutePrefix, AuthMode: stringOr(decl.AuthMode, authMode), CORS: cors, Domains: decl.Domains, Roles: decl.Roles}
	}
	return out
}
