//ff:func feature=manifest type=util control=sequence
//ff:what isKeyClaim — 클레임 키가 맥락에서 API 키의 값(KeyClaims)과 같은 이름이 되는지(대소문자·구분자 무시)
package manifest

import (
	"slices"
	"strings"
)

// isKeyClaim reports whether the claim key becomes one of KeyClaims in
// 맥락["current-claim"], where keys are kebab-case.
func isKeyClaim(key string) bool {
	plain := strings.NewReplacer("_", "", "-", "")
	key = strings.ToLower(plain.Replace(key))
	return slices.ContainsFunc(KeyClaims, func(k string) bool { return plain.Replace(k) == key })
}
