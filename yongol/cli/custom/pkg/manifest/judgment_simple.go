//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what judgment.simple — 단순 규칙의 발견을 그대로 진단으로 바꾼다
package manifest

// simple turns the findings of every simple (non-graph) rule into
// diagnostics.
func (j *judgment) simple(f *Facts) {
	for _, r := range j.order {
		if r.Graph {
			continue
		}
		j.emit(r, f.Findings[r.ID], nil)
	}
}
