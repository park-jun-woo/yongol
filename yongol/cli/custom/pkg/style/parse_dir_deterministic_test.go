//ff:func feature=style type=test control=iteration dimension=1
//ff:what ParseDir·Check 결정성 시험(testdata) — 같은 앱 폴더를 두 번 읽고 검사한 진단이 diagnostic.Equal로 같다
package style

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseDirDeterministic(t *testing.T) {
	for _, name := range []string{"legacy-manual", "nisabit-design", "nisabit-v3", "nisabit-web"} {
		dir := filepath.Join("testdata", name)
		set1, parse1 := ParseDir(dir, Layout{})
		set2, parse2 := ParseDir(dir, Layout{})
		check1, check2 := Check(set1), Check(set2)
		if !slices.EqualFunc(parse1, parse2, diagnostic.Equal) || !slices.EqualFunc(check1, check2, diagnostic.Equal) {
			t.Errorf("%s: parse %v / %v, check %v / %v", name, parse1, parse2, check1, check2)
		}
	}
}
