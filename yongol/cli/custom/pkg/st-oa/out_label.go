//ff:func feature=stoa type=util control=sequence
//ff:what outLabel — 진단 문구의 data-out 이름(맨 참조 꼴이면 이름 없이)
package stoa

// outLabel names a data-out result in a message: `data-out "name"`, or
// `data-out` for the bare form (name "").
func outLabel(name string) string {
	if name == "" {
		return "data-out"
	}
	return `data-out "` + name + `"`
}
