//ff:type feature=manifest type=model
//ff:what App — manifest 루트의 app 키(<app>:) 블록: 그 app만의 route_prefix·auth_mode·cors·domains(호스트 이름)·roles·mobile
package manifest

// App is the settings block of one app, written under a root key named
// after the app (admin:, public: …). An app is a folder specs/<app>/; the
// block only overrides what the root decides for every app. The name is
// the Manifest.Apps key. An app folder without a block takes the root
// values.
type App struct {
	RoutePrefix string   `yaml:"route_prefix"`
	AuthMode    string   `yaml:"auth_mode"` // cookie | bearer | hybrid; empty = inherit backend.auth.mode
	CORS        *CORS    `yaml:"cors"`      // nil = inherit backend.cors
	Domains     []string `yaml:"domains"`   // the host names this app answers; nil = any host
	Roles       []string `yaml:"roles"`     // the signed-in roles (root roles ids or reserved) allowed on the app's auth-required ops; nil = any role
	Mobile      *Mobile  `yaml:"mobile"`    // the phone apps generated for this app; nil = none
}
