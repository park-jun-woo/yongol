//ff:func feature=manifest type=helper control=sequence
//ff:what mdOriginHost — mobile.origin의 호스트가 소문자 호스트 이름, IPv4 주소, 대괄호 안의 IPv6 주소(zone 없음) 중 하나인지
package manifest

import (
	"net/netip"
	"net/url"
	"strings"
)

// mdOriginHost reports whether the host of u is a lower-case host name
// (hostNameProblem), an IPv4 address, or an IPv6 address in brackets
// without a zone. A name whose last label is a number is read as IPv4.
func mdOriginHost(u *url.URL) bool {
	host := u.Hostname()
	ip, err := netip.ParseAddr(host)
	if strings.HasPrefix(u.Host, "[") {
		return err == nil && ip.Is6() && ip.Zone() == ""
	}
	last := host[strings.LastIndex(host, ".")+1:]
	if strings.Trim(last, "0123456789") == "" {
		return err == nil && ip.Is4()
	}
	return hostNameProblem(host) == ""
}
