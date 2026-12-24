//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what CodeInfos — codes.yaml이 규격·순서에 맞고 생성물이 최신이며 상수가 모두 쓰이고, 예(bad)는 그 코드만 내고 고친 예(good)는 진단이 없다
package asyncapi

import (
	"fmt"
	"os"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || string(diagnostic.GenerateCodes("asyncapi", infos)) != string(gen) {
		t.Errorf("codes_gen.go is stale (diagnostic.GenerateCodes): %v", err)
	}
	if errs := diagnostic.CheckCodeUse(infos, "."); len(errs) != 0 {
		t.Errorf("code use: %v", errs)
	}
	const own = 20 // the cross codes follow; their tests are beside their rules
	if len(infos) != own+7 {
		t.Errorf("%d codes", len(infos))
	}
	for i, c := range infos[:own] {
		want := fmt.Sprintf("AAP-%03d", i+1)
		if i >= 6 {
			want = fmt.Sprintf("AAV-%03d", i-5)
		}
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || c.Code != want || c.Retired || c.Explain == "" || c.Fix == "" {
			t.Errorf("%s (want %s): err %v, info %+v", c.Code, want, err, c)
		}
		if c.Code == CodeRead {
			continue
		}
		bad, good := exampleDiags(t, c.Example.Bad), exampleDiags(t, c.Example.Good)
		if got := codesOf(bad); len(got) != 1 || got[0] != c.Code || len(good) != 0 {
			t.Errorf("%s: bad example gives %v, good example gives %v", c.Code, bad, good)
		}
	}
}
