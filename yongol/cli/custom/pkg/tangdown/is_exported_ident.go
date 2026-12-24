//ff:func feature=tangdown type=util control=sequence
//ff:what isExportedIdent — Go 공개 식별자 꼴(^[A-Z][A-Za-z0-9]*$)인가
package tangdown

import "regexp"

var exportedIdentRe = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)

// isExportedIdent reports whether s is an exported ASCII Go identifier
// without underscores (host function names, operationIds).
func isExportedIdent(s string) bool {
	return exportedIdentRe.MatchString(s)
}
