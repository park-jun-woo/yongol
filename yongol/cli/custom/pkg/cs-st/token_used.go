//ff:func feature=csst type=util control=iteration dimension=2
//ff:what tokenUsed — 앱 시트의 어느 @apply 유틸리티나 컴포넌트 구현 글에 s가 이름 끝으로 나오는지
package csst

import "slices"

// tokenUsed reports whether s ends a name (endsIn) in some @apply utility
// of the app's sheet or in the text of some site component implementation
// or shared module.
func tokenUsed(in *input, s string) bool {
	for _, c := range in.Components {
		for _, u := range c.Utilities {
			if endsIn(u.Text, s) {
				return true
			}
		}
	}
	return slices.ContainsFunc(in.Sources, func(src string) bool { return endsIn(src, s) })
}
