//ff:func feature=hurl type=test-helper control=iteration dimension=1
//ff:what expectEntries — 파일마다 항목이 하나 이상 있는지 본다
package hurl

import (
	"testing"
)

// expectEntries reports every file that has no entries.
func expectEntries(t *testing.T, files []File) {
	t.Helper()
	for _, f := range files {
		if len(f.Entries) == 0 {
			t.Errorf("%s: no entries", f.Path)
		}
	}
}
