//ff:type feature=manifest type=model
//ff:what MFAClaims — 2FA 흐름이 읽는 클레임 JSON 키(사용자 키, 역할, 계정)
package manifest

// MFAClaims are the claim JSON keys the 2FA flow reads. Empty means the
// key could not be resolved.
type MFAClaims struct {
	UserID  string
	Role    string
	Account string
}
