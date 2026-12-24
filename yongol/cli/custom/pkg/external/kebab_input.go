//ff:func feature=external type=util control=sequence
//ff:what kebabInput — OpenAPI 이름(매개변수·속성·보안 스킴)을 Usage 입력 이름으로: kebabName 뒤 [a-z0-9-] 밖의 글자는 -로, 겹친 -는 하나로
package external

import (
	"fmt"
	"regexp"
	"strings"
)

// notKebab matches the runs of what an input name cannot hold.
var notKebab = regexp.MustCompile(`[^a-z0-9]+`)

// kebabInput turns an OpenAPI name into a Usage input name: kebabName,
// then every run of runes other than a-z and 0-9 becomes one '-', trimmed
// at both ends (X-Request-ID → x-request-id, expand[] → expand). It is an
// error when the result is no kebab-case name (empty, or starting with a
// digit).
func kebabInput(name string) (string, error) {
	k := strings.Trim(notKebab.ReplaceAllString(kebabName(name), "-"), "-")
	if !kebabPattern.MatchString(k) {
		return "", fmt.Errorf("name %q gives no kebab-case input name", name)
	}
	return k, nil
}
