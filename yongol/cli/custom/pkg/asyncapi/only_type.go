//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what onlyType — null이 아닌 형이 하나면 그 형, 없거나 여럿이면 빈 문자열(OATGV-006의 기준)
package asyncapi

func onlyType(types []string) string {
	out := ""
	for _, t := range types {
		if t == "null" {
			continue
		}
		if out != "" {
			return ""
		}
		out = t
	}
	return out
}
