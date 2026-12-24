//ff:func feature=openapi type=rule control=sequence
//ff:what bearerKeyProblem — Bearer 키의 접두어가 프로젝트의 것과 다르면 그 문구와 조언(괜찮으면 빈 문자열)
package openapi

import (
	"fmt"
	"slices"
)

// bearerKeyProblem judges the prefixes of the bearer keys of an operation
// against prefix, the one of the project.
func bearerKeyProblem(keys []string, prefix string) (msg, advice string) {
	i := slices.IndexFunc(keys, func(k string) bool { return k != prefix })
	if i < 0 {
		return "", ""
	}
	return fmt.Sprintf("takes bearer keys that start with %s, but the keys of the project start with %s", keys[i], prefix), "Write one prefix as bearerFormat of every key scheme and, with backend.auth.api_key, as its prefix"
}
