//ff:func feature=oatg type=util control=sequence
//ff:what hasName — 이름 목록에 맞춤 꼴(fold)이 같은 이름이 있으면 참
package oatg

import "slices"

// hasName reports whether names holds a name that matches name (fold).
func hasName(names []string, name string) bool {
	return slices.Contains(foldedNames(names), fold(name))
}
