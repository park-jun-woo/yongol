//ff:func feature=external type=loader control=selection
//ff:what readSource — OpenAPI 원본을 http(s) URL이면 GET으로, 아니면 파일로 읽는다
package external

import (
	"os"
	"strings"
)

// readSource reads the OpenAPI source: an http:// or https:// URL is
// fetched (readHTTPSource), anything else is a file path.
func readSource(source string) ([]byte, error) {
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return readHTTPSource(source)
	}
	return os.ReadFile(source)
}
