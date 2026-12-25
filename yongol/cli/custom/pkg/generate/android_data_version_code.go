//ff:func feature=generate type=util control=sequence
//ff:what androidData.VersionCode — 판 "주.부.수"를 Android versionCode 정수로(셋이 아니거나 범위 밖이면 1)
package generate

import "fmt"

// VersionCode is the version major.minor.patch as the integer Android
// compares: 1.2.3 is 1002003. It is 1 for a version that does not fit.
func (d androidData) VersionCode() int {
	var major, minor, patch int
	n, _ := fmt.Sscanf(d.Version, "%d.%d.%d", &major, &minor, &patch)
	if n != 3 || major < 0 || major > 2000 || minor < 0 || minor > 999 || patch < 0 || patch > 999 {
		return 1
	}
	return max(major*1000000+minor*1000+patch, 1)
}
