//ff:func feature=generate type=test-helper control=sequence
//ff:what mfaFullstack — testdata/mfa(2단계 로그인을 다 이은 명세)를 임시 폴더에 옮겨 edit로 고친 뒤 읽은 Fullstack과 backend 폴더
package generate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// mfaFullstack reads a copy of testdata/mfa, a project with two-factor
// login, after edit (nil for none) has changed the files under its folder.
func mfaFullstack(t *testing.T, edit func(specs string)) (*yongol.Fullstack, string) {
	t.Helper()
	dir := t.TempDir()
	specs := filepath.Join(dir, "yongol")
	if err := os.CopyFS(specs, os.DirFS(filepath.Join("testdata", "mfa"))); err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(specs)
	}
	return yongol.ParseAll(specs), filepath.Join(dir, "arts", "backend")
}
