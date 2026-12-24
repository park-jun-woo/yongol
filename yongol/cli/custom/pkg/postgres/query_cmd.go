//ff:func feature=postgres type=parser control=selection
//ff:what queryCmd — ":one" 같은 낱말을 쿼리 결과 종류로(모르면 false)
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// queryCmd maps a query kind word, colon included, to its QueryCmd.
func queryCmd(word string) (schema.QueryCmd, bool) {
	switch word {
	case ":one", ":many", ":exec", ":execrows", ":execresult", ":execlastid", ":copyfrom", ":batchexec", ":batchmany", ":batchone":
		return schema.QueryCmd(word[1:]), true
	}
	return "", false
}
