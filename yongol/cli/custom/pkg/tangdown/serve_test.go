//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what yongol/serve — 서버를 띄우는 업무(직접, 같은 패키지·다른 패키지 업무를 거쳐, 서로 부르는 업무)와, 서버가 없는 프로젝트의 참조(YGV-034)
package tangdown

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestServe(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"services/run/Serve.md":  "# a\n\n## tangdown:주제\n- 이 문서는 `run` 의 `Serve` 이다\n\n## tangdown:참조\n- `서버` 는 `yongol/serve` 에서 참조한다\n\n## tangdown:업무\n- `Serve` 를 한다면\n  1. `서버`.`Run` 한다\n",
		"services/run/Near.md":   "# b\n\n## tangdown:주제\n- 이 문서는 `run` 의 `Near` 이다\n\n## tangdown:업무\n- `Near` 를 한다면\n  1. `Serve` 한다\n",
		"services/other/Far.md":  "# c\n\n## tangdown:주제\n- 이 문서는 `other` 의 `Far` 이다\n\n## tangdown:참조\n- `실행` 은 `../run` 에서 참조한다\n\n## tangdown:업무\n- `Far` 를 한다면\n  1. `실행`.`Near` 한다\n",
		"services/other/Loop.md": "# d\n\n## tangdown:주제\n- 이 문서는 `other` 의 `Loop` 이다\n\n## tangdown:업무\n- `Loop` 를 한다면\n  1. `Back` 한다\n- `Back` 을 한다면\n  1. `Loop` 한다\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, diags := ParseDir(dir, "ko")
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	if got := slices.Sorted(maps.Keys(s.ServingOps())); !slices.Equal(got, []string{"Far", "Near", "Serve"}) {
		t.Errorf("serving: %v", got)
	}
	host := custom.Package{Path: PathServe, Funcs: []custom.Func{{Name: "Run", Kind: custom.KindDo, UsageKnown: true}}}
	for want, pkgs := range map[string][]custom.Package{"": {host}, "it has no server that a command starts": nil} {
		got := CheckFuncs(s, pkgs)
		if want == "" && len(got) != 0 || want != "" && (len(got) != 1 || got[0].Code != CodeFuncs || !strings.Contains(got[0].Message, want)) {
			t.Errorf("%q: %v", want, got)
		}
	}
}
