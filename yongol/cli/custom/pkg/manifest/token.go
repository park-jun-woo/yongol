//ff:type feature=manifest type=model
//ff:what Token — 토큰 종류 하나의 실효 수명과 제한 여부
package manifest

// Token is the effective policy of one token kind.
type Token struct {
	Kind       TokenKind
	TTL        string // Go duration as declared, or the default
	Restricted bool   // accepted by one flow only (not an access token)
	Path       string // manifest key path that declares the TTL
}
