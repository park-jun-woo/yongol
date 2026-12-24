//ff:func feature=hurl type=parser control=sequence
//ff:what predicateKeyword — 술어 철자를 읽고 값 앞 공백까지(연산자는 0개 이상, 단어는 1개 이상)
package hurl

// predicateKeyword reads the spelling of spec ("equals" or "==", ...) and,
// when it takes a value, the spaces before it. A missing spelling fails
// recoverably.
func predicateKeyword(r *reader, spec predicateSpec) *parseError {
	if spec.word == "" {
		if err := tryLiteral(r, spec.op); err != nil {
			return err
		}
		if !spec.hasValue {
			return nil
		}
		_, err := oneOrMoreSpaces(r)
		return err
	}
	got, err := tryLiterals(r, spec.word, spec.op)
	if err != nil {
		return err
	}
	if got == spec.op {
		zeroOrMoreSpaces(r)
		return nil
	}
	_, err = oneOrMoreSpaces(r)
	return err
}
