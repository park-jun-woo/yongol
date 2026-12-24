//ff:func feature=style type=util control=iteration dimension=1
//ff:what prefixed — 접두사+토큰 키 꼴 유틸리티를 변형 맥락별로(같은 맥락은 뒤엣것)
package style

import "strings"

// prefixed maps a variant context ("dark:hover") to the last utility of c
// whose base is prefix followed by a key of values (bg-primary with
// --color-primary). bg-primary/50 does not match: its key is primary/50.
func prefixed(c Component, prefix string, values map[string]string) map[string]Utility {
	out := map[string]Utility{}
	for _, u := range c.Utilities {
		if key, ok := strings.CutPrefix(u.Base, prefix); ok && values[key] != "" {
			out[strings.Join(u.Variants, ":")] = u
		}
	}
	return out
}
