//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what zeroOrMore — 끝이나 회복 가능한 실패까지 되풀이(실패한 시도는 되돌린다)
package hurl

// zeroOrMore runs f until the end of the text or a recoverable failure,
// whose attempt is rewound. A non-recoverable failure is returned.
func zeroOrMore[T any](r *reader, f parseFn[T]) ([]T, *parseError) {
	var out []T
	for !r.isEOF() {
		start := r.idx
		v, err := f(r)
		if err != nil && err.recoverable {
			r.idx = start
			return out, nil
		}
		if err != nil {
			return out, err
		}
		out = append(out, v)
	}
	return out, nil
}
