//ff:func feature=style type=util control=iteration dimension=1
//ff:what utilityUses — 유틸리티 하나가 키를 바탕 끝 조각이나 변형 이름으로 쓰는가
package style

import "strings"

// utilityUses reports whether u names key in its base or a variant.
func utilityUses(u Utility, key string) bool {
	base, _, _ := strings.Cut(strings.TrimPrefix(u.Base, "-"), "/")
	if strings.HasSuffix(base, "-"+key) {
		return true
	}
	for _, v := range u.Variants {
		if v == key || v == "@"+key || strings.HasSuffix(v, "-"+key) {
			return true
		}
	}
	return false
}
