//ff:func feature=manifest type=rule control=sequence
//ff:what judgment.judge — 그래프를 만들어 전체 평가(Run)하고 모든 노드의 trace를 읽는다. 구성·평가 실패는 내부 오류 진단(MFV-056)
package manifest

import "fmt"

// Evaluate each invariant and severity independently. Priorities can cross
// these boundaries, so a separate claim checks whether any of the rules
// participating in a priority relation fired. Only its exclusions are
// carried back to diagnostic reporting. Supersedes never changes a verdict.
func (j *judgment) judge(rs []rule, f *Facts) {
	defer func() {
		if v := recover(); v != nil {
			j.internal(fmt.Sprint(v))
		}
	}()
	entries, err := manifestTraces(rs, f)
	if err != nil {
		j.internal(err.Error())
		return
	}
	j.read(entries)
}
