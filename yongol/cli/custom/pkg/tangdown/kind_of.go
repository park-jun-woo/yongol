//ff:func feature=tangdown type=util control=selection
//ff:what kindOf — 문서명으로 자원과 흐름을 구분한다. 폴더 깊이와 무관하다.
package tangdown

import (
	"path/filepath"
	"strings"
)

func kindOf(rel string) (Kind, bool) {
	if filepath.Ext(rel) != ".md" || !filepath.IsLocal(rel) {
		return "", false
	}
	if isTableKey(strings.TrimSuffix(filepath.Base(rel), ".md")) {
		return KindResource, true
	}
	return KindFlow, true
}
