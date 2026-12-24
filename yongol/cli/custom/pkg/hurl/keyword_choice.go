//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what keywordChoice — 키워드 표를 차례로 시도(접두 일치, 회복 가능한 인자 실패면 다음 키워드)
package hurl

// keywordChoice tries the specs in order, as a choice over one parse
// function per spec: the keyword is matched as a prefix, then its
// arguments. A recoverable failure rewinds and tries the next spec; the
// last spec's failure is returned as is.
func keywordChoice(r *reader, specs []keywordSpec) (string, []Value, *parseError) {
	start := r.idx
	var err *parseError
	for _, spec := range specs {
		r.idx = start
		if err = tryLiteral(r, spec.name); err != nil {
			continue
		}
		var args []Value
		args, err = keywordArgs(r, spec)
		if err == nil || !err.recoverable {
			return spec.name, args, err
		}
	}
	return "", nil, err
}
