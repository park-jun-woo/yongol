//ff:func feature=asyncapi type=util control=sequence
//ff:what errorLine — yaml.v3 오류 문구의 줄 번호. 없으면 0
package asyncapi

import (
	"regexp"
	"strconv"
)

var lineNumber = regexp.MustCompile(`line (\d+)`)

func errorLine(err error) int {
	m := lineNumber.FindStringSubmatch(err.Error())
	if m == nil {
		return 0
	}
	line, _ := strconv.Atoi(m[1])
	return line
}
