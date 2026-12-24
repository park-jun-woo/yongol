//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what newJudgment — 규칙 색인을 만들어 judgment를 시작한다
package manifest

// newJudgment starts a judgment over rule table rs.
func newJudgment(rs []rule, src *Source) *judgment {
	j := &judgment{index: make(map[RuleID]rule, len(rs)), order: rs, src: src}
	for _, r := range rs {
		j.index[r.ID] = r
	}
	return j
}
