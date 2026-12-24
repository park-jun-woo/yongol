//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what keywordArgs — 키워드 뒤 인자들(각각 앞에 공백 하나 이상). cookie는 쿠키 경로
package hurl

// keywordArgs reads the arguments of spec after its keyword. Each argument
// follows one or more spaces. The cookie query reads its cookie path.
func keywordArgs(r *reader, spec keywordSpec) ([]Value, *parseError) {
	if spec.name == "cookie" {
		if _, err := oneOrMoreSpaces(r); err != nil {
			return nil, err
		}
		return cookiePath(r)
	}
	var args []Value
	for _, arg := range spec.args {
		if _, err := oneOrMoreSpaces(r); err != nil {
			return nil, err
		}
		v, err := arg(r)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
	}
	return args, nil
}
