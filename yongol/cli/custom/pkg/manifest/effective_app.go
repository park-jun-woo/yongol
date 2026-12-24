//ff:type feature=manifest type=model
//ff:what EffectiveApp — 상속과 기본값을 채운 app 하나(route_prefix·auth_mode·cors·domains)
package manifest

// EffectiveApp is one app after inheritance: its own block's values, the
// root values where the block (or the whole block) is not written.
type EffectiveApp struct {
	Name        string
	RoutePrefix string   // "" = no prefix
	AuthMode    string   // the app's auth_mode, or backend.auth.mode ("" without auth)
	CORS        *CORS    // the app's own block, or the inherited backend.cors
	Domains     []string // the host names the app answers; nil = any host
	Roles       []string // the signed-in roles allowed on the app's auth-required ops; nil = any role
}
