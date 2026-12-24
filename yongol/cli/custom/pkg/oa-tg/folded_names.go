//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what foldedNames — 원본 이름 목록을 보존하고 TANGDOWN가 비교할 정규화 이름을 모은다
package oatg

func foldedNames(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = fold(n)
	}
	return out
}
