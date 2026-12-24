//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what predicateFunc — 술어 함수 하나와 값(허용 종류 검사). 맞는 술어가 없으면 회복 불가 "expecting a predicate"
package hurl

import (
	"slices"
)

// predicateFunc reads one predicate function and its value. A value of a
// kind the predicate does not accept fails non-recoverably at the value;
// when no predicate matches it fails non-recoverably at the start.
func predicateFunc(r *reader) (string, *Value, *parseError) {
	start := r.idx
	pos := r.here()
	for _, spec := range predicateSpecs {
		r.idx = start
		if err := predicateKeyword(r, spec); err != nil && err.recoverable {
			continue
		} else if err != nil {
			return "", nil, err
		}
		if !spec.hasValue {
			return spec.op, nil, nil
		}
		v, err := predicateValue(r)
		if err == nil && spec.allowed != nil && !slices.Contains(spec.allowed, v.Kind) {
			err = &parseError{pos: v.Pos, kind: errPredicateValue}
		}
		return spec.op, &v, err
	}
	return "", nil, &parseError{pos: pos, kind: errPredicate}
}
