//ff:func feature=manifest type=helper control=sequence
//ff:what maAuth — 선언된 backend.auth(없으면 nil)
package manifest

// maAuth returns backend.auth as declared, or nil when absent.
func maAuth(in *input) *Auth {
	return in.m.Backend.Auth
}
