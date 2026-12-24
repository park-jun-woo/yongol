//ff:func feature=features type=util control=sequence
//ff:what canonPath — 해시에 들어갈 path: 문자열이면 그대로, 목록이면 정렬한 목록(순서는 표시용)
package features

// canonPath gives the path and paths of op as they enter a hash. A path
// written as a string keeps the form it always had, so old locks hold; a
// list enters sorted, since which path comes first says nothing.
func canonPath(op Op) (string, []string) {
	if op.PathList == nil {
		return op.Path, nil
	}
	return "", sortedCopy(op.PathList)
}
