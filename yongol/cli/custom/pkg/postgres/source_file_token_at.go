//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what sourceFile.tokenAt — 오프셋 이후 첫 비주석 토큰의 번호(없으면 토큰 수)
package postgres

import "sort"

// tokenAt returns the index of the first non-comment token that starts at
// or after offset, or len(f.tokens) when there is none.
func (f *sourceFile) tokenAt(offset int) int {
	i := sort.Search(len(f.tokens), func(i int) bool { return int(f.tokens[i].Start) >= offset })
	for i < len(f.tokens) && isComment(f.tokens[i]) {
		i++
	}
	return i
}
