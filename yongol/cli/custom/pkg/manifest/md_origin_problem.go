//ff:func feature=manifest type=helper control=selection
//ff:what mdOriginProblem — mobile.origin의 문제를 설명한다(없으면 빈 문자열): https://호스트[:포트]만. 경로·사용자·query·fragment·공백·제어문자 금지
package manifest

import (
	"net/url"
	"strconv"
	"strings"
)

// mdOriginProblem describes what is wrong with an origin, or "" if it is
// fine: https://host or https://host:port and nothing else. The value is
// not repeated: it may hold credentials.
func mdOriginProblem(origin string) string {
	u, err := url.Parse(origin)
	switch {
	case origin == "":
		return "is missing"
	case err != nil || origin != "https://"+u.Host:
		return "is not https://host or https://host:port (no user, path, trailing slash, query, fragment or space)"
	case !mdOriginHost(u):
		return "has no valid host (a lower-case host name, an IPv4 address or an IPv6 address in brackets)"
	case u.Port() == "" && !strings.HasSuffix(u.Host, ":"):
		return ""
	}
	if port, err := strconv.Atoi(u.Port()); err != nil || port < 1 || port > 65535 || strconv.Itoa(port) != u.Port() {
		return "has a port that is not a number from 1 to 65535"
	}
	return ""
}
