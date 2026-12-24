//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what pathParamNames — 경로 키의 {이름} 매개변수를 나오는 차례대로
package openapi

import "regexp"

var pathParamRe = regexp.MustCompile(`\{([^{}]+)\}`)

// pathParamNames returns the names of the {name} templates of a path key,
// in order, repeats kept.
func pathParamNames(key string) []string {
	var out []string
	for _, m := range pathParamRe.FindAllStringSubmatch(key, -1) {
		out = append(out, m[1])
	}
	return out
}
