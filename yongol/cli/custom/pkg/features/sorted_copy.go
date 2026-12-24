//ff:func feature=features type=util control=sequence
//ff:what sortedCopy — 문자열 목록의 정렬 사본(원본은 그대로, nil은 nil)
package features

import "slices"

// sortedCopy returns a sorted copy of s, leaving s alone.
func sortedCopy(s []string) []string {
	out := slices.Clone(s)
	slices.Sort(out)
	return out
}
