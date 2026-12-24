//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what CodeInfos — codes.yaml: 생성물이 최신, 코드 규격·접두사·중복 없음·글자마다 001부터 연속(은퇴 코드도 번호를 지킨다), 은퇴하지 않은 규칙 코드와 규칙 표가 같은 집합·수준(은퇴 코드는 표에 없고 예가 없다), 코드 사용, 예(bad는 그 코드를 내고 good은 안 낸다)
package manifest

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || !bytes.Equal(gen, diagnostic.GenerateCodes("manifest", infos)) {
		t.Fatalf("codes_gen.go is stale (%v); regenerate with diagnostic.GenerateCodes", err)
	}
	for _, e := range diagnostic.CheckCodeUse(infos, ".") {
		t.Error(e)
	}
	table := map[string]rule{}
	for _, r := range rules {
		table[string(r.ID)] = r
	}
	next := map[string]int{}
	for _, c := range infos {
		next[c.Code[:3]]++
		want := fmt.Sprintf("%s-%03d", c.Code[:3], next[c.Code[:3]])
		r, inTable := table[c.Code]
		if diagnostic.CheckCode(c.Code, c.Level) != nil || c.Code[:2] != "MF" || c.Code != want || inTable == (c.Code[2] == 'P' || c.Code == CodeInternal || c.Retired) || (inTable && r.level() != c.Level) || (c.Retired && c.Example != (diagnostic.Example{})) {
			t.Errorf("code %s: want %s in sequence, in the rule table iff neither a parse code, the internal error nor retired (a retired code has no example), level %s", c.Code, want, c.Level)
		}
		delete(table, c.Code)
	}
	if len(table) != 0 || len(infos) != 100 {
		t.Errorf("rules missing from codes.yaml: %v; %d codes, want 100", table, len(infos))
	}
	for _, c := range infos {
		if c.Example.Bad != "" && c.Code != CodeRead && !exampleCodes(t, c.Example.Bad)[c.Code] {
			t.Errorf("%s example.bad does not report it: %v", c.Code, exampleCodes(t, c.Example.Bad))
		}
		if c.Example.Good != "" && exampleCodes(t, c.Example.Good)[c.Code] {
			t.Errorf("%s example.good still reports it", c.Code)
		}
	}
	if _, diags := ParseDir(t.TempDir()); len(diags) != 1 || diags[0].Code != CodeRead {
		t.Errorf("specs without manifest.yaml: %v, want %s", diags, CodeRead)
	}
}
