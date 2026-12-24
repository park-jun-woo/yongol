//ff:func feature=generate type=test control=iteration dimension=1
//ff:what replacesFor 시험 — 로컬 작업 트리로 빌드한 모듈만 replace하고 모듈 캐시의 릴리즈는 하지 않으며, tangcore는 tangdown이 필요할 때만 넣는다
package generate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/gen"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestReplacesFor(t *testing.T) {
	const engine, core = "github.com/tangine/tangine/go", "github.com/tangine/tangcore/go"
	for _, tangdown := range []bool{false, true} {
		got := map[string]string{}
		for _, r := range replacesFor(tangdown) {
			got[r.Path] = r.Dir
		}
		if dir := localModuleDir(tangine.NewContext); got[engine] != dir {
			t.Errorf("tangine: %q, want %q", got[engine], dir)
		}
		want := ""
		if tangdown {
			want = localModuleDir(gen.GenerateWithOptions)
		}
		if got[core] != want {
			t.Errorf("tangcore (tangdown %v): %q, want %q", tangdown, got[core], want)
		}
	}
}
