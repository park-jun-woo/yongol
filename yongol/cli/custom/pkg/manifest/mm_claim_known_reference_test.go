//ff:func feature=manifest type=helper control=iteration dimension=1
//ff:what mmClaimKnown — 값이 선언된 클레임 Key 중 하나인지
package manifest

// mmClaimKnown reports whether key is the JSON key of a declared claim.
func mmClaimKnown(a *Auth, key string) bool {
	for _, c := range a.Claims {
		if c.Key == key {
			return true
		}
	}
	return false
}
