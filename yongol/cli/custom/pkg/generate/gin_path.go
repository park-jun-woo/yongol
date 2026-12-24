//ff:func feature=generate type=util control=sequence
//ff:what ginPath — 접두사 아래 OpenAPI 경로를 gin이 등록하는 꼴로({이름}은 :이름, 끝의 /는 남긴다)
package generate

import (
	"path"
	"regexp"
	"strings"
)

// pathParameter is an OpenAPI path parameter, with the style marks
// oapi-codegen drops.
var pathParameter = regexp.MustCompile(`{[.;?]?([^{}*]+)\*?}`)

// ginPath is the full path gin registers the OpenAPI route of an app
// under, as gin.Context.FullPath returns it: oapi-codegen writes {id} as
// :id, and gin joins the group prefix and keeps a trailing slash.
func ginPath(prefix, route string) string {
	full := path.Join("/", prefix, pathParameter.ReplaceAllString(route, ":$1"))
	if strings.HasSuffix(route, "/") && full != "/" {
		full += "/"
	}
	return full
}
