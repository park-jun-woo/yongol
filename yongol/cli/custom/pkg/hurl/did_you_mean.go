//ff:func feature=hurl type=util control=iteration dimension=1
//ff:what didYouMean — 편집 거리 2 미만인 첫 후보로 "Did you mean X?", 없으면 기본 문장
package hurl

import "strings"

// didYouMean suggests the first valid value within Levenshtein distance 1
// of actual (case-insensitive), as hurl_core does; otherwise it returns dflt.
func didYouMean(valid []string, actual, dflt string) string {
	for _, v := range valid {
		if levenshtein(strings.ToLower(v), strings.ToLower(actual)) < 2 {
			return "Did you mean " + v + "?"
		}
	}
	return dflt
}
