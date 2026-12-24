//ff:func feature=manifest type=helper control=sequence
//ff:what miBlock — 선언된 backend.auth.oidc 블록(없으면 nil)
package manifest

// miBlock returns the declared backend.auth.oidc block, or nil.
func miBlock(in *input) *OIDC {
	if in.m.Backend.Auth == nil {
		return nil
	}
	return in.m.Backend.Auth.OIDC
}
