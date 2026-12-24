//ff:func feature=features type=util control=iteration dimension=1
//ff:what pathFields — op의 path를 필수 값 검사(FTV-008)의 (키, 값) 쌍으로. 목록이면 항목마다
package features

import "fmt"

// pathFields gives the path of op as key and value pairs for
// requiredValues: path itself, or path[i] for each item of a list. An
// empty list has none; it is FTV-031.
func pathFields(op Op) [][2]string {
	if op.PathList == nil {
		return [][2]string{{"path", op.Path}}
	}
	out := make([][2]string, 0, len(op.PathList))
	for i, p := range op.PathList {
		out = append(out, [2]string{fmt.Sprintf("path[%d]", i), p})
	}
	return out
}
