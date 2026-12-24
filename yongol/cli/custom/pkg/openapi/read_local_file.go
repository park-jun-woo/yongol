//ff:func feature=openapi type=parser control=sequence
//ff:what readLocalFile — $ref가 가리키는 로컬 파일만 읽고 읽은 바이트를 srcs에 적는다(원격이면 그 주소와 원래 오류를 담은 오류)
package openapi

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/getkin/kin-openapi/openapi3"
)

// readLocalFile reads the file an external $ref points at and records its
// bytes in srcs under the file name the loader's origins will carry, so
// Parse can turn the columns of diagnostics in that file into bytes. A
// remote location is refused with an error that names it, so the
// diagnostic can be placed at the $ref; kin-openapi's own
// ErrURINotSupported does not say which reference failed, and is kept in
// the chain (and its text in the message).
//
// The error is returned to kin-openapi (ReadFromURIFunc needs one), which
// wraps it in its load error; Parse turns that into an OAP-003 diagnostic
// carrying the whole text. It never leaves the package as an error.
func readLocalFile(srcs map[string][]byte, l *openapi3.Loader, location *url.URL) ([]byte, error) {
	data, err := openapi3.ReadFromFile(l, location)
	if errors.Is(err, openapi3.ErrURINotSupported) {
		return nil, fmt.Errorf("reference %q: only local files are read: %w", location.String(), err)
	}
	if err == nil {
		srcs[originFile(location.String())] = data
	}
	return data, err
}
