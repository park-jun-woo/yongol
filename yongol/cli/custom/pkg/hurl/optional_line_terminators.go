//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what optionalLineTerminators — 빈 줄·주석 줄을 모두 건너뛴다(실패하지 않음)
package hurl

// optionalLineTerminators skips blank and comment-only lines. It cannot
// fail: a line that is not one is left unread.
func optionalLineTerminators(r *reader) {
	for !r.isEOF() {
		start := r.idx
		if lineTerminator(r) != nil {
			r.idx = start
			return
		}
	}
}
