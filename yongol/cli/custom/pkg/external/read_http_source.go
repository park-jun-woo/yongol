//ff:func feature=external type=loader control=sequence
//ff:what readHTTPSource — URL을 GET으로 받아 본문을 돌려준다(4xx·5xx는 본문 앞부분을 담은 오류)
package external

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// readHTTPSource GETs source and returns its body. A status of 400 or more
// is an error carrying the first httpErrorBodyLimit bytes of the body on
// one line.
func readHTTPSource(source string) ([]byte, error) {
	const maxDoc = 16 << 20
	client := &http.Client{Timeout: 30 * time.Second}
	u, err := url.Parse(source)
	if err != nil || u.User != nil {
		return nil, fmt.Errorf("invalid OpenAPI source URL")
	}
	resp, err := client.Get(source)
	if err != nil {
		return nil, fmt.Errorf("fetch OpenAPI: request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		if s := readBodySnippet(resp.Body, httpErrorBodyLimit); s != "" && u.RawQuery == "" {
			return nil, fmt.Errorf("fetch OpenAPI: status %d: %s", resp.StatusCode, s)
		}
		return nil, fmt.Errorf("fetch OpenAPI: status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDoc+1))
	if err != nil {
		return nil, fmt.Errorf("fetch OpenAPI: request failed")
	}
	if len(data) > maxDoc {
		return nil, fmt.Errorf("OpenAPI document exceeds %d bytes", maxDoc)
	}
	return data, nil
}
