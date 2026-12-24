//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what writtenFields — 세션에 기록한 필드 이름을 중복 없이 수집한다
package stmf

import "slices"

func writtenFields(a *appSite) []string {
	fields := make([]string, 0, len(a.Writes))
	for _, w := range a.Writes {
		fields = append(fields, w.Field)
	}
	slices.Sort(fields)
	return slices.Compact(fields)
}
