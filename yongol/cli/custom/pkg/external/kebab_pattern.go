//ff:type feature=external type=model
//ff:what kebabPattern — tangine Usage가 받는 입력 이름 꼴(소문자 kebab-case)
package external

import "regexp"

// kebabPattern is the input name tangine.ParseUsage accepts.
var kebabPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
