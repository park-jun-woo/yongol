//ff:func feature=manifest type=helper control=sequence
//ff:what mmBlock — 선언된 backend.auth.mfa 블록(없으면 nil)
package manifest

// mmBlock returns the declared backend.auth.mfa block, or nil.
func mmBlock(in *input) *MFA {
	if in.m.Backend.Auth == nil {
		return nil
	}
	return in.m.Backend.Auth.MFA
}
