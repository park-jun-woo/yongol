//ff:func feature=style type=test control=iteration dimension=1
//ff:what CodeInfos 시험 — codes.yaml 코드 29개가 꼴·수준·접두사가 맞고, 글자(P → V → L)마다 001부터 빈칸 없이 이어지며, codes_gen.go가 최신이고, 살아 있는 코드를 모두 손으로 쓴 코드가 쓴다
package style

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	if len(infos) != 29 {
		t.Errorf("%d codes, want 29", len(infos))
	}
	next := map[byte]int{}
	order := "PVL"
	for i, c := range infos {
		kind := c.Code[2]
		next[kind]++
		if want := fmt.Sprintf("CS%c-%03d", kind, next[kind]); c.Code != want || diagnostic.CheckCode(c.Code, c.Level) != nil {
			t.Errorf("code %d is %s (%s), want %s", i, c.Code, c.Level, want)
		}
		if i > 0 && strings.IndexByte(order, infos[i-1].Code[2]) > strings.IndexByte(order, kind) {
			t.Errorf("%s comes after %s", c.Code, infos[i-1].Code)
		}
	}
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || !bytes.Equal(gen, diagnostic.GenerateCodes("style", infos)) {
		t.Errorf("codes_gen.go is stale (regenerate with diagnostic.GenerateCodes): %v", err)
	}
	for _, err := range diagnostic.CheckCodeUse(infos, ".") {
		t.Error(err)
	}
}
