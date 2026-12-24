//ff:func feature=manifest type=test control=sequence
//ff:what mcMaxAgeFinding — 블록 없음·빈 값·0 이상 duration은 통과, 음수·정수는 max_age에서 걸린다
package manifest

import (
	"testing"
)

func TestMcMaxAgeFinding(t *testing.T) {
	expectFindings(t, mcMaxAgeFinding("c", nil))
	expectFindings(t, mcMaxAgeFinding("c", &CORS{}))
	expectFindings(t, mcMaxAgeFinding("c", &CORS{MaxAge: "12h"}))
	expectFindings(t, mcMaxAgeFinding("c", &CORS{MaxAge: "-1h"}), "c.max_age")
	expectFindings(t, mcMaxAgeFinding("c", &CORS{MaxAge: "3600"}), "c.max_age")
}
