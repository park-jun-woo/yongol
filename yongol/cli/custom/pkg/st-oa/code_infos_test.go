//ff:func feature=stoa type=test control=iteration dimension=1
//ff:what CodeInfos — codes.yaml이 생성물과 같고(은퇴 13개 포함 24개, 규칙 11개), 코드는 STOA 교차 꼴·수준을 지키며 글자마다 001부터 빈칸 없이 이어지고, 패키지가 살아 있는 코드를 모두 쓰고 코드 꼴 문자열을 쓰지 않는다
package stoa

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
	if err != nil || !bytes.Equal(gen, diagnostic.GenerateCodes("stoa", infos)) {
		t.Errorf("codes_gen.go is stale (regenerate with diagnostic.GenerateCodes): %v", err)
	}
	last := map[string]int{}
	for _, c := range infos {
		n, _ := strconv.Atoi(c.Code[6:])
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || c.Code[:4] != "STOA" || n != last[c.Code[:5]]+1 {
			t.Errorf("%s: %v, want number %03d", c.Code, err, last[c.Code[:5]]+1)
		}
		last[c.Code[:5]] = n
	}
	if len(infos) != 25 || last["STOAV"] != 21 || last["STOAL"] != 4 || len(rules) != 12 {
		t.Errorf("code counts: %d codes, %d rules, last %v", len(infos), len(rules), last)
	}
	for _, err := range diagnostic.CheckCodeUse(infos, ".") {
		t.Error(err)
	}
}
