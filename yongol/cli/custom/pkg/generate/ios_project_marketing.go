//ff:func feature=generate type=util control=sequence
//ff:what iosProject.Marketing — 프로젝트 버전에서 iPhone 앱 버전이 받는 앞쪽 숫자 부분(최대 세 자리)만 남긴다. 없으면 0
package generate

import "regexp"

// Marketing returns the version of the app bundle, which takes up to three
// numbers and nothing else: 1.2.0-beta is 1.2.0.
func (p iosProject) Marketing() string {
	if v := regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,2}`).FindString(p.Version); v != "" {
		return v
	}
	return "0"
}
