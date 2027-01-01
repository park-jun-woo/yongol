//ff:func feature=tangdown type=test control=sequence
//ff:what Document.caseRefKey — 별칭 없음은 자기 패키지, .. 별칭은 자원 패키지, 다른 별칭·빈 이름은 false
package tangdown

import (
	"path/filepath"
	"testing"
)

func TestDocumentCaseRefKey(t *testing.T) {
	d := mustDoc(t, "services/a/X.md", KindFlow, flowDoc("X", "## tangdown:사안\n- `c` 의 경우에\n  1. `n` 은 `자원`.`c` 판정 쓰는 일반 규칙이다\n"))
	own, ok1 := d.caseRefKey("", "c")
	res, ok2 := d.caseRefKey("자원", "c")
	_, ok3 := d.caseRefKey("외부", "c")
	_, ok4 := d.caseRefKey("", "")
	_, ok5 := d.caseRefKey("없음", "c")
	if !ok1 || own != caseKey(filepath.FromSlash("services/a"), "c") || !ok2 || res != caseKey("services", "c") || ok3 || ok4 || ok5 {
		t.Errorf("caseRefKey = %q %v, %q %v, %v %v %v", own, ok1, res, ok2, ok3, ok4, ok5)
	}
}
