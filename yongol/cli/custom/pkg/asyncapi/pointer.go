//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what pointer — "#/a/b" 꼴 $ref의 JSON Pointer 토큰(퍼센트·~0·~1을 푼다). 문서 밖이거나 꼴이 틀리면 false
package asyncapi

import (
	"net/url"
	"strings"
)

func pointer(ref string) ([]string, bool) {
	path, ok := strings.CutPrefix(ref, "#")
	if !ok {
		return nil, false
	}
	if path == "" {
		return nil, true
	}
	path, err := url.PathUnescape(path)
	if err != nil || path[0] != '/' {
		return nil, false
	}
	tokens := strings.Split(path[1:], "/")
	for i, t := range tokens {
		tokens[i] = unescape(t)
	}
	return tokens, true
}
