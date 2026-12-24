//ff:func feature=manifest type=accessor control=sequence
//ff:what Manifest.APIKeys — 선언된 backend.auth.api_key(없으면 nil)
package manifest

// APIKeys returns backend.auth.api_key as declared, nil without it (or
// without a manifest).
func (m *Manifest) APIKeys() *APIKey {
	if m == nil || m.Backend.Auth == nil {
		return nil
	}
	return m.Backend.Auth.APIKey
}
