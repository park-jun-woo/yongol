//ff:func feature=hurl type=parser control=sequence
//ff:what variableDefinition — variable 옵션의 "이름=값". 이름이 없거나 함수 이름이면 회복 불가
package hurl

// variableDefinition reads "name = value" of a variable option. The names
// of the functions getEnv, newDate and newUuid are reserved.
func variableDefinition(r *reader) (string, Value, *parseError) {
	pos := r.here()
	name := r.readWhile(isIdentChar)
	if name == "" {
		return "", Value{}, &parseError{pos: pos, kind: errExpecting, arg: "variable name"}
	}
	if name == "getEnv" || name == "newDate" || name == "newUuid" {
		return "", Value{}, &parseError{pos: pos, kind: errVariable, arg: "conflicts with the " + name + " function, use a different name"}
	}
	zeroOrMoreSpaces(r)
	if err := literal(r, "="); err != nil {
		return "", Value{}, err
	}
	zeroOrMoreSpaces(r)
	v, err := variableValue(r)
	return name, v, err
}
