//ff:func feature=manifest type=test-helper control=sequence
//ff:what dirInput — testInput에 브랜드 이미지 규칙이 읽을 specs 폴더를 붙인다
package manifest

import "testing"

// dirInput is testInput with dir as the specs folder the brand image
// rules read.
func dirInput(t *testing.T, src, dir string) *input {
	t.Helper()
	in := testInput(t, src)
	in.dir = dir
	return in
}
