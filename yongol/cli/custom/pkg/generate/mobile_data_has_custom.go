//ff:func feature=generate type=util control=sequence
//ff:what mobileData.HasCustom — 사용자 소스 목록에 그 상대 경로가 대소문자까지 그대로 있는지
package generate

import "slices"

// HasCustom reports whether the user sources have file, a slash path below
// custom/, letter case included.
func (d mobileData) HasCustom(file string) bool {
	return slices.Contains(d.Custom, file)
}
