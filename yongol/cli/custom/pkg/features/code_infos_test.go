//ff:func feature=features type=test control=iteration dimension=1
//ff:what CodeInfos — codes.yaml이 생성물과 같고, 코드는 FT 접두사·형식을 지키며 중복 없이 글자마다 001부터 빈칸 없이 이어지고, 패키지가 살아 있는 코드를 모두 쓴다
package features

import (
	"bytes"
	"os"
	"strconv"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || !bytes.Equal(gen, diagnostic.GenerateCodes("features", infos)) {
		t.Errorf("codes_gen.go is stale (regenerate with diagnostic.GenerateCodes): %v", err)
	}
	last := map[string]int{}
	for _, c := range infos {
		n, _ := strconv.Atoi(c.Code[4:])
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || c.Code[:2] != "FT" || n != last[c.Code[:3]]+1 {
			t.Errorf("%s: %v, want number %03d", c.Code, err, last[c.Code[:3]]+1)
		}
		last[c.Code[:3]] = n
	}
	if len(infos) != 54 || last["FTP"] != 12 || last["FTV"] != 31 || last["FTL"] != 11 {
		t.Errorf("code counts: %d codes, last %v", len(infos), last)
	}
	for _, err := range diagnostic.CheckCodeUse(infos, ".") {
		t.Error(err)
	}
}
