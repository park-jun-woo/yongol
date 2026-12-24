//ff:func feature=style type=util control=iteration dimension=1
//ff:what blankApply — 컴포넌트의 유틸리티가 모두 지워졌으면 @apply 문장 전체를 공백으로
package style

import "bytes"

// blankApply blanks the @apply statement of c in buf when every one of
// its utilities is already blank.
func blankApply(buf []byte, c Component) {
	for _, u := range c.Utilities {
		if buf[u.off] != ' ' {
			return
		}
	}
	copy(buf[c.applyOff:], bytes.Repeat([]byte(" "), c.applyEnd-c.applyOff))
}
