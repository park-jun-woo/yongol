//ff:func feature=openapi type=test control=sequence
//ff:what readLocalFile — 로컬 파일은 읽어 srcs에 적고, 원격 주소는 주소와 ErrURINotSupported를 담은 오류, 없는 파일은 os 오류(적지 않음)
package openapi

import (
	"errors"
	"io/fs"
	"net/url"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestReadLocalFile(t *testing.T) {
	srcs := map[string][]byte{}
	p := writeFile(t, t.TempDir(), "a b.yaml", "a: 1\n")
	data, err := readLocalFile(srcs, nil, &url.URL{Path: p})
	if err != nil || string(data) != "a: 1\n" || string(srcs[p]) != "a: 1\n" {
		t.Errorf("local: %q %v %v", data, err, srcs)
	}
	u, _ := url.Parse("http://example.com/x.yaml")
	_, err = readLocalFile(srcs, nil, u)
	if err == nil || !errors.Is(err, openapi3.ErrURINotSupported) ||
		err.Error() != `reference "http://example.com/x.yaml": only local files are read: unsupported URI` {
		t.Errorf("remote: %v", err)
	}
	_, err = readLocalFile(srcs, nil, &url.URL{Path: p + ".missing"})
	if !errors.Is(err, fs.ErrNotExist) || len(srcs) != 1 || strings.Contains(err.Error(), "only local") {
		t.Errorf("missing: %v %v", err, srcs)
	}
}
