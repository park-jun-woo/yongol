//ff:func feature=csst type=test control=sequence
//ff:what siteSources — 계약 구현(.tsx)을 경로 순으로, 그다음 공유 모듈 글을 읽고, 구현 없는 계약과 못 읽는 파일은 건너뛴다
package csst

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/park-jun-woo/stml"
)

func TestSiteSources(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	site := &stml.Site{
		Components: map[string]*stml.Contract{
			"zeta":  {TSX: write("zeta.tsx", "z")},
			"alpha": {TSX: write("alpha.tsx", "a")},
			"none":  {},
		},
		Shared: []string{write("_kit.tsx", "k"), filepath.Join(dir, "_gone.ts")},
	}
	if got := siteSources(site); !slices.Equal(got, []string{"a", "z", "k"}) {
		t.Fatalf("%q", got)
	}
}
