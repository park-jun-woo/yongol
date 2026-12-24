//ff:func feature=stoa type=util control=sequence
//ff:what typeKinds — null 리터럴과 JSON 형 이름을 펼친다
package stoa

func typeKinds(have *vtype) []string {
	if have == nil {
		return []string{""}
	}
	if have.Null {
		return []string{"null"}
	}
	return have.Kinds
}
