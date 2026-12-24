//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what supersededBy — 규칙 표에서 id를 가리는 규칙(없으면 빈 값)
package manifest

// supersededBy returns a rule that supersedes id, or "".
func supersededBy(id RuleID) RuleID {
	for _, r := range rules {
		if oneOf(string(id), ruleIDs(r.Supersedes)...) {
			return r.ID
		}
	}
	return ""
}
