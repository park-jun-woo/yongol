//ff:func feature=postgres type=parser control=sequence
//ff:what takeNameCandidate — name 주석 후보 하나를 읽는다(두 번째·줄 첫머리 아님·꼴 틀림은 진단)
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// takeNameCandidate reads the name comment at token i into h. sqlc only
// sees a name comment that starts a line and uses the first one, so a
// later or indented one is reported; a malformed first one is reported
// and leaves h.ok false.
func takeNameCandidate(qf *queryFile, h *nameHeader, i, regionStart int) {
	off := int(qf.tokens[i].Start)
	line := commentLine(qf.sourceFile, qf.tokens[i])
	if h.found {
		qf.report(off, schema.CodeQueryName, "second name comment for one statement: sqlc reads only the first one; give each query its own statement")
		return
	}
	if off != regionStart && qf.text[off-1] != '\n' {
		qf.report(off, schema.CodeQueryName, "sqlc reads a name comment only at the very start of a line; this one is ignored")
		return
	}
	h.found, h.offset = true, off
	name, cmd, code, msg := parseNameComment(line)
	if code != "" {
		qf.report(off, code, msg)
		return
	}
	h.ok, h.name, h.cmd = true, name, cmd
}
