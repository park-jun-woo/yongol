//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what CodeInfos — codes_gen.go가 최신이고, 코드가 규격·HU 접두사·P→V→L·글자별 연속 번호를 지키며, 쓰이는 코드와 같고, example.bad는 그 코드를 내고 good은 내지 않는다
package hurl

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || string(gen) != string(diagnostic.GenerateCodes("hurl", infos)) {
		t.Errorf("codes_gen.go is stale (regenerate with diagnostic.GenerateCodes): err %v", err)
	}
	if errs := diagnostic.CheckCodeUse(infos, "."); len(errs) != 0 {
		t.Errorf("CheckCodeUse: %v", errs)
	}
	if len(infos) == 0 {
		t.Fatal("codes.yaml has no codes")
	}
	next := map[byte]int{}
	prevRank := 0
	for _, c := range infos {
		rank := strings.IndexByte("PVL", c.Code[2])
		next[c.Code[2]]++
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || !strings.HasPrefix(c.Code, "HU") || rank < prevRank || c.Code[4:] != fmt.Sprintf("%03d", next[c.Code[2]]) {
			t.Errorf("code %s: err %v, out of order or not numbered %03d", c.Code, err, next[c.Code[2]])
		}
		prevRank = rank
		// HUP-001 needs bytes that are not UTF-8 or a missing path, HUP-004 a
		// .feature file in the folder, HUL-001 a folder without .hurl files;
		// their examples are prose.
		if c.Code == CodeRead || c.Code == CodeFeatureFile || c.Code == CodeNoTests || c.Example.Bad == "" {
			continue
		}
		hasCode := func(d diagnostic.Diagnostic) bool { return d.Code == c.Code }
		_, bad := Parse("tests/example.hurl", []byte(c.Example.Bad))
		_, good := Parse("tests/example.hurl", []byte(c.Example.Good))
		if !slices.ContainsFunc(bad, hasCode) || slices.ContainsFunc(good, hasCode) {
			t.Errorf("%s: example.bad gives %v, example.good gives %v", c.Code, bad, good)
		}
	}
}
