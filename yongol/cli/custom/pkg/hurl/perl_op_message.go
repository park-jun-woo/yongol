//ff:func feature=hurl type=util control=iteration dimension=1
//ff:what perlOpMessage — "(?깃발" 오류: Rust가 아는 깃발(i m s U u x R)뿐이면 "", 아니면 "unrecognized flag"
package hurl

import "strings"

// perlOpMessage words an unsupported "(?...)" group. Go knows the flags
// i, m, s and U; the Rust crate also knows u, x and R, so a group that only
// uses those is accepted. Anything else is an unrecognized flag.
func perlOpMessage(expr string) string {
	flags, ok := strings.CutPrefix(expr, "(?")
	if !ok || flags == "" {
		return "unrecognized flag"
	}
	for _, c := range flags {
		if !strings.ContainsRune("imsUuxR-:)", c) {
			return "unrecognized flag"
		}
	}
	return ""
}
