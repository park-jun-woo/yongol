//ff:func feature=hurl type=parser control=sequence
//ff:what option — [Options] 한 줄("이름: 값"). ":"가 없으면 회복 가능, 모르는 이름은 회복 불가
package hurl

// parseOption reads one [Options] line.
func parseOption(r *reader) (Option, *parseError) {
	optionalLineTerminators(r)
	zeroOrMoreSpaces(r)
	pos := r.here()
	name := r.readWhile(isOptionNameChar)
	zeroOrMoreSpaces(r)
	if err := tryLiteral(r, ":"); err != nil {
		return Option{}, err
	}
	zeroOrMoreSpaces(r)
	o := Option{Pos: pos, Name: name}
	var err *parseError
	if parse, ok := optionParsers[name]; ok {
		o.Value, err = parse(r)
	} else if name == "variable" {
		o.Variable, o.Value, err = variableDefinition(r)
	} else {
		err = &parseError{pos: pos, kind: errInvalidOption, arg: name}
	}
	if err != nil {
		return Option{}, err
	}
	if err := lineTerminator(r); err != nil {
		return Option{}, err
	}
	return o, nil
}
