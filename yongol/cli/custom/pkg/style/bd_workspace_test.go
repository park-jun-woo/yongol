//ff:func feature=style type=test-helper control=sequence
//ff:what bdWorkspace — Set의 작업 사본을 임시 폴더에 만든다(실패하면 시험 실패)
package style

import "testing"

// bdWorkspace makes the working copies of set under a fresh temporary
// directory.
func bdWorkspace(t *testing.T, set *Set) *workspace {
	t.Helper()
	w, err := newWorkspace(set, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return w
}
