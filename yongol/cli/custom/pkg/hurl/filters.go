//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what filters — 공백으로 나뉜 필터들(공백 뒤가 필터가 아니면 공백 앞으로 되돌아가 끝)
package hurl

// filters reads the filters after a query, each preceded by spaces. When
// the text after the spaces is no filter the cursor goes back before the
// spaces.
func filters(r *reader) ([]Filter, *parseError) {
	var out []Filter
	for {
		save := r.idx
		if zeroOrMoreSpaces(r) == "" {
			return out, nil
		}
		f, err := parseFilter(r)
		if err != nil && err.recoverable {
			r.idx = save
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
}
