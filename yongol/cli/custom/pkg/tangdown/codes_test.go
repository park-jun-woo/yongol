//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what codes — 규칙 표·문서 사이·집합 수준 규칙(CodeOpDocument)·파싱·tangdown 래핑 코드 전부가 진단 코드 규격과 수준에 맞고 서로 겹치지 않는다
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodes(t *testing.T) {
	type pair struct {
		code  string
		level diagnostic.Level
	}
	pairs := []pair{
		{CodeRead, diagnostic.LevelCheck},
		{CodeLayout, diagnostic.LevelCheck},
		{CodeNotTangdown, diagnostic.LevelCheck},
		{CodeTangdownCodec, diagnostic.LevelCheck},
		{CodeDuplicateDoc, diagnostic.LevelCheck},
		{CodeOpDocument, diagnostic.LevelCheck},
		{CodeUnreadOutput, diagnostic.LevelLint},
	}
	for _, r := range rules {
		level, _ := diagnostic.CodeLevel(r.ID)
		pairs = append(pairs, pair{r.ID, level})
	}
	seen := map[string]bool{}
	for _, p := range pairs {
		if err := diagnostic.CheckCode(p.code, p.level); err != nil || p.code[:2] != "TG" && p.code[:2] != "YG" || seen[p.code] {
			t.Errorf("code %s: err %v, seen before %v", p.code, err, seen[p.code])
		}
		seen[p.code] = true
	}
	if len(pairs) != 3+4+25 {
		t.Errorf("checked %d codes, want 32", len(pairs))
	}
}
