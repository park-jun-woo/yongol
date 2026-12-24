//ff:func feature=schema type=test control=iteration dimension=1
//ff:what CodeInfos — codes.yaml의 코드 43개가 규격·글자별 수준(P·V check, L lint)·접두사·순서(PGP→PGV→PGL→MOP→MOV→MOL)·글자별 번호 연속을 지키고 P 코드는 설명·고치는 법이 있다
package schema

import (
	"fmt"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	if len(infos) != 43 {
		t.Errorf("%d codes, want the 43 of TestCodes", len(infos))
	}
	order := []string{"PGP", "PGV", "PGL", "MOP", "MOV", "MOL"}
	group, next := 0, 1
	for _, c := range infos {
		for group < len(order) && c.Code[:3] != order[group] {
			group, next = group+1, 1
		}
		want := ""
		if group < len(order) {
			want = fmt.Sprintf("%s-%03d", order[group], next)
		}
		next++
		err := diagnostic.CheckCode(c.Code, c.Level)
		pFix := c.Code[2] != 'P' || c.Explain != "" && c.Fix != ""
		level, _ := diagnostic.CodeLevel(c.Code)
		if c.Code != want || err != nil || c.Level != level || c.Retired || c.Summary == "" || !pFix {
			t.Errorf("%s: want %s next, err %v, level %s, retired %v, summary %q, explain/fix of a P code %v", c.Code, want, err, c.Level, c.Retired, c.Summary, pFix)
		}
	}
}
