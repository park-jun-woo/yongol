//ff:func feature=style type=util control=sequence
//ff:what failingUtility — CLI 오류 문구가 지목한 @apply 유틸리티(없으면 "")
package style

// failingUtility returns the utility a Tailwind @apply error names
// ("Cannot apply unknown utility class `x`", "Cannot apply utility class
// `v:x` because the `v` variant does not exist"), or "".
func failingUtility(message string) string {
	m := cliUtility.FindStringSubmatch(message)
	if m == nil {
		return ""
	}
	return m[1]
}
