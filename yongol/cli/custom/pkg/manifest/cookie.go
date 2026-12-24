//ff:type feature=manifest type=model
//ff:what Cookie — 세션 쿠키 이름과 SameSite
package manifest

// Cookie is backend.auth.cookie: the session cookie knobs that may vary per
// deployment. HttpOnly and Secure are always on.
type Cookie struct {
	AccessName  string `yaml:"access_name"`
	RefreshName string `yaml:"refresh_name"`
	SameSite    string `yaml:"same_site"` // Lax | Strict | None
}
