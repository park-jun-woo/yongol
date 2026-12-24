//ff:func feature=asyncapi type=rule control=selection
//ff:what addressProblem — 채널 주소가 고정된 접속 경로가 아니면 그 까닭, 맞으면 빈 문자열
package asyncapi

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

var addressPath = regexp.MustCompile(`^/[A-Za-z0-9._~/-]*$`)

func addressProblem(address string) string {
	switch {
	case address == "":
		return "address is required: it is the path clients connect to"
	case strings.ContainsAny(address, "{}"):
		return fmt.Sprintf("address %s has a parameter", address)
	case !addressPath.MatchString(address):
		return fmt.Sprintf("address %q must start with / and hold only letters, digits and . _ ~ - /", address)
	case path.Clean(address) != address:
		return fmt.Sprintf("address %s has an empty, . or .. segment or ends in /", address)
	}
	return ""
}
