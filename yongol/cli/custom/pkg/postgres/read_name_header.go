//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what readNameHeader — 문장 영역의 주석 가운데 name 주석을 sqlc처럼 찾아 읽는다
package postgres

import "sort"

// readNameHeader looks at the comments from regionStart (just after the
// previous ";") to the end of the statement, as sqlc does, and reads the
// first name comment. Name comments after the statement are left for
// reportOrphanNames.
func readNameHeader(qf *queryFile, regionStart, end int) nameHeader {
	var h nameHeader
	i := sort.Search(len(qf.tokens), func(i int) bool { return int(qf.tokens[i].Start) >= regionStart })
	for ; i < len(qf.tokens) && int(qf.tokens[i].Start) < end; i++ {
		t := qf.tokens[i]
		if !isComment(t) || !isNameCandidate(commentLine(qf.sourceFile, t)) {
			continue
		}
		qf.headers[i] = true
		h.seen = true
		takeNameCandidate(qf, &h, i, regionStart)
	}
	return h
}
