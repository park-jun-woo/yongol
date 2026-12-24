//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what TestPartialAttack — 두 컨트롤러에서 부분 반박 허용과 범위 검증을 확인한다
package tangdown

import (
	"strings"
	"testing"
)

func TestPartialAttack(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+
		"- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n"+
		"- `막힘` 은 `외부`.`Always` 쓰는 규칙이다\n\n"+
		"## tangdown:사안\n- `단계` 의 경우에\n"+
		"  1. `진행` 은 일반 규칙이다\n"+
		"  2. `막힘` 은 반박 규칙이다\n"+
		"  3. `막힘` 이면 `진행` 을 0.42의 세기로 공격한다\n")
	const path = "services/a/Run.md"
	d := mustDoc(t, path, KindFlow, src)
	for _, cli := range []bool{false, true} {
		d.OpenCLI = cli
		if ds := CheckDocument(d); len(ds) != 0 {
			t.Fatalf("OpenCLI=%v: %v", cli, ds)
		}
	}
	for _, force := range []string{"1.1", "0.12345"} {
		_, ds := Parse(path, []byte(strings.Replace(src, "0.42", force, 1)), KindFlow, "ko")
		if len(ds) == 0 {
			t.Errorf("accepted invalid force %s", force)
		}
	}
}
