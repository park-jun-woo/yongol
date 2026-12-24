//ff:func feature=style type=test-helper control=sequence
//ff:what rbSet — 앱 폴더 specs의 앱 시트(specs/style.css)로 Set을 만든다
package style

import "testing"

// rbSet builds a set read from the app folder "specs": src is
// specs/style.css.
func rbSet(t *testing.T, src string) *Set {
	t.Helper()
	return &Set{Dir: "specs", Shared: rbSheet(t, "specs/style.css", src)}
}
