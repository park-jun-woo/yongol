//ff:func feature=openapi type=test control=sequence
//ff:what newLoader — 위치 기록·외부 $ref 허용·로컬 파일 읽기로 설정되고, 읽은 파일은 srcs에 적힌다
package openapi

import (
	"net/url"
	"testing"
)

func TestNewLoader(t *testing.T) {
	srcs := map[string][]byte{}
	l := newLoader(srcs)
	if !l.IncludeOrigin || !l.IsExternalRefsAllowed || l.ReadFromURIFunc == nil {
		t.Errorf("loader: %+v", l)
	}
	p := writeFile(t, t.TempDir(), "x.yaml", "a: 1\n")
	if data, err := l.ReadFromURIFunc(l, &url.URL{Path: p}); err != nil || string(data) != "a: 1\n" || string(srcs[p]) != "a: 1\n" {
		t.Errorf("read: %q %v %v", data, err, srcs)
	}
}
