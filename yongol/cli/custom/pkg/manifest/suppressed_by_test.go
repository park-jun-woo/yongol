//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what suppressedBy — 꺾인 반박 하나를 꺾은 것들(없으면 nil, false)
package manifest

// suppressedBy returns what defeated rule id in r, and whether it was
// suppressed at all.
func suppressedBy(r Report, id RuleID) ([]string, bool) {
	for _, s := range r.Suppressed {
		if s.Rule == id {
			return s.By, true
		}
	}
	return nil, false
}
