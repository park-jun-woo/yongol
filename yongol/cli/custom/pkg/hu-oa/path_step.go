//ff:type feature=huoa type=model
//ff:what pathStep — jsonpath 단계 하나(이름 단계 또는 번호 단계)
package huoa

// pathStep is one step of a plain jsonpath: a name (.name, ['name']) or,
// when Index, an array index ([0]).
type pathStep struct {
	Name  string
	Index bool
}
