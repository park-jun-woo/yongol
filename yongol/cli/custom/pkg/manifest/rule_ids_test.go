//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what ruleIDs — RuleID 목록을 문자열 목록으로
package manifest

// ruleIDs converts rule IDs to strings.
func ruleIDs(ids []RuleID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = string(id)
	}
	return out
}
