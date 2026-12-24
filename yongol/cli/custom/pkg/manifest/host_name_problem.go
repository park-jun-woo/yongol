//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what hostNameProblem — 소문자 호스트 이름 꼴이 아니면 이유(빈 값, 253자 초과, 라벨이 비거나 63자 초과, a-z0-9- 밖의 글자, 하이픈으로 시작·끝)
package manifest

import (
	"regexp"
	"strings"
)

// hostLabel is one label of a lower-case host name.
var hostLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// hostNameProblem says why h is not a lower-case host name, "" when it is:
// dot-separated labels of a-z, 0-9 and inner hyphens, each 1 to 63
// characters, 253 in all. A scheme, port, path, wildcard or upper-case
// letter is rejected.
func hostNameProblem(h string) string {
	if strings.TrimSpace(h) == "" {
		return "is empty"
	}
	if len(h) > 253 {
		return "is longer than 253 characters"
	}
	for _, label := range strings.Split(h, ".") {
		if len(label) > 63 || !hostLabel.MatchString(label) {
			return "is not a lower-case host name (labels of a-z, 0-9 and inner -, joined by dots; no scheme, port, path or wildcard)"
		}
	}
	return ""
}
