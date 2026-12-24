//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what topLevelWords — SQL에서 괄호·따옴표 밖의 낱말들(소문자)
package tgmo

import "strings"

// topLevelWords returns the words of sql outside parentheses, string
// literals and quoted identifiers, lowercased: the clauses of the main
// statement, not of its subqueries.
func topLevelWords(sql string) map[string]bool {
	var b strings.Builder
	depth, quote := 0, rune(0)
	for _, r := range sql {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '\'' || r == '"':
			quote = r
		case r == '(':
			depth++
		case r == ')':
			depth--
		case depth == 0:
			b.WriteRune(r)
			continue
		}
		b.WriteRune(' ')
	}
	out := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(b.String())) {
		out[w] = true
	}
	return out
}
