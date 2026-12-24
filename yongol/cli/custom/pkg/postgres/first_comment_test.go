//ff:func feature=postgres type=test-helper control=iteration dimension=1
//ff:what firstComment — 시험용: 첫 주석 토큰의 번호(없으면 시험 실패)
package postgres

import "testing"

// firstComment returns the index of the first comment token of f.
func firstComment(t *testing.T, f *sourceFile) int {
	t.Helper()
	for k, tok := range f.tokens {
		if isComment(tok) {
			return k
		}
	}
	t.Fatalf("no comment token in %q", f.text)
	return -1
}
