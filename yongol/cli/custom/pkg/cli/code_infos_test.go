//ff:func feature=cli type=test control=iteration dimension=1
//ff:what cliCodeInfos — codes_gen.go가 최신이고, YGC 코드가 규격·연속 번호를 지키며 쓰이는 코드와 같다
package cli

import (
	"fmt"
	"os"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCliCodeInfos(t *testing.T) {
	infos := cliCodeInfos()
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || string(gen) != string(diagnostic.GenerateCodes("cli", infos)) {
		t.Errorf("codes_gen.go is stale (regenerate with diagnostic.GenerateCodes): err %v", err)
	}
	if errs := diagnostic.CheckCodeUse(infos, "."); len(errs) != 0 {
		t.Errorf("CheckCodeUse: %v", errs)
	}
	for i, c := range infos {
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || c.Code != fmt.Sprintf("YGC-%03d", i+1) {
			t.Errorf("code %s: err %v, want YGC-%03d", c.Code, err, i+1)
		}
	}
}
