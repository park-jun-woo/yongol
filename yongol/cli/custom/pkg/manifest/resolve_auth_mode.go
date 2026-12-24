//ff:func feature=manifest type=util control=sequence
//ff:what resolveAuthMode — 선언된 auth.mode, 없으면 jwt는 bearer 그 밖은 cookie
package manifest

// resolveAuthMode returns the declared mode, or the default: bearer for a
// jwt auth block (the generator's behaviour, BUG-014), cookie otherwise.
// An unknown declared value is returned as is; MFV-010 reports it.
func resolveAuthMode(a *Auth) string {
	if a.Mode != "" {
		return a.Mode
	}
	if a.Type == "jwt" {
		return ModeBearer
	}
	return ModeCookie
}
