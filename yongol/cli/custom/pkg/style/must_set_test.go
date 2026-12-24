//ff:func feature=style type=test-helper control=sequence
//ff:what mustSet — 앱 시트 원문 하나로 Set을 만든다(앱 폴더 ".", 파일 style.css)
package style

import "testing"

// mustSet builds a set whose app sheet is src (file "style.css").
func mustSet(t *testing.T, src string) *Set {
	t.Helper()
	return &Set{Dir: ".", Shared: mustParse(t, src)}
}
