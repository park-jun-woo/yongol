//ff:func feature=manifest type=helper control=iteration dimension=1
//ff:what mdMobileTargets — mobile.targets의 발견: 없거나 빈 목록, android·ios가 아닌 값, 두 번 적은 값
package manifest

import (
	"slices"
	"strconv"
)

// mdMobileTargets finds what is wrong with the targets list at path: a
// missing or empty list, an entry other than android and ios, a repeat.
func mdMobileTargets(path string, targets []string) []Finding {
	if len(targets) == 0 {
		return []Finding{{Path: path, Message: path + " is missing or empty; list android, ios or both"}}
	}
	var out []Finding
	for i, t := range targets {
		at := path + "[" + strconv.Itoa(i) + "]"
		if t != "android" && t != "ios" {
			out = append(out, Finding{Path: at, Message: at + " " + quote(t) + " is neither android nor ios"})
		} else if slices.Contains(targets[:i], t) {
			out = append(out, Finding{Path: at, Message: at + " lists " + quote(t) + " twice"})
		}
	}
	return out
}
