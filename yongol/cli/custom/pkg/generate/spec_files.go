//ff:func feature=generate type=parser control=sequence
//ff:what specFiles — OpenAPI 문서와 그 $ref가 닿는 로컬 파일의 원문을 경로별로 읽는다(원격은 오류)
package generate

import (
	"net/url"
	"path/filepath"

	"github.com/getkin/kin-openapi/openapi3"
)

// specFiles loads the OpenAPI document at the absolute path spec and
// returns the bytes of every file the load read, by path. A remote $ref
// is an error, not a fetch.
func specFiles(spec string) (map[string][]byte, error) {
	files := map[string][]byte{}
	l := openapi3.NewLoader()
	l.IsExternalRefsAllowed = true
	l.ReadFromURIFunc = func(l *openapi3.Loader, location *url.URL) ([]byte, error) {
		data, err := openapi3.ReadFromFile(l, location)
		if err == nil {
			files[filepath.Clean(filepath.FromSlash(location.Path))] = data
		}
		return data, err
	}
	if _, err := l.LoadFromFile(spec); err != nil {
		return nil, err
	}
	return files, nil
}
