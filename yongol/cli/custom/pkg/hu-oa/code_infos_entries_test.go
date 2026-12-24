//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what CodeInfos 항목 — 살아 있는 코드마다 요약·설명·근거·why가 있고 규칙 표가 같은 순서로 코드를 쓴다
package huoa

import "testing"

func TestCodeInfosEntries(t *testing.T) {
	infos := CodeInfos()
	for i, c := range infos {
		if c.Summary == "" || c.Explain == "" || c.Basis == "" || c.Why == "" {
			t.Errorf("%s: incomplete entry", c.Code)
		}
		if i < len(rules) && rules[i].ID != c.Code {
			t.Errorf("rule %d is %s, codes.yaml has %s", i, rules[i].ID, c.Code)
		}
	}
}
