//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what rules — 폐기된 옛 규칙(XDN-04, TM-45)을 되살리지 않는다(R-56 회귀): codes.yaml의 legacy에 나오지 않는다
package manifest

import (
	"strings"
	"testing"
)

func TestRulesRetired(t *testing.T) {
	for _, c := range CodeInfos() {
		legacy := ", " + c.Legacy + ", "
		if strings.Contains(legacy, ", XDN-04, ") || strings.Contains(legacy, ", TM-45, ") {
			t.Errorf("%s revives a retired rule: legacy %q (R-56)", c.Code, c.Legacy)
		}
	}
}
