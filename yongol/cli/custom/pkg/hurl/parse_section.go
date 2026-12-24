//ff:func feature=hurl type=parser control=sequence
//ff:what section — "[이름]" 구역 하나. 표에 없는 이름은 회복 불가(이름 위치)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// parseSection reads one parseSection whose name must be in kinds; nameErr is the
// error kind for an unknown name, reported one column after "[".
func parseSection(r *reader, kinds map[string]SectionKind, nameErr errKind) (Section, *parseError) {
	optionalLineTerminators(r)
	zeroOrMoreSpaces(r)
	pos := r.here()
	name, err := sectionName(r)
	if err != nil {
		return Section{}, err
	}
	if err := lineTerminator(r); err != nil {
		return Section{}, err
	}
	kind, ok := kinds[name]
	if !ok {
		return Section{}, &parseError{pos: diagnostic.Pos{File: pos.File, Line: pos.Line, Col: pos.Col + 1}, kind: nameErr, arg: name}
	}
	s := Section{Pos: pos, Name: name, Kind: kind}
	return s, sectionItems(r, &s)
}
