//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what choice — 대안을 차례로 시도(회복 가능한 실패는 되돌리고 다음으로, 마지막 결과는 그대로)
package hurl

// choice tries the alternatives in order. A recoverable failure rewinds and
// moves on; the last alternative's result, failure included, is returned
// as is. fs must not be empty.
func choice[T any](r *reader, fs []parseFn[T]) (T, *parseError) {
	for _, f := range fs[:len(fs)-1] {
		start := r.idx
		v, err := f(r)
		if err == nil || !err.recoverable {
			return v, err
		}
		r.idx = start
	}
	return fs[len(fs)-1](r)
}
