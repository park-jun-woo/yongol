//ff:func feature=generate type=parser control=sequence
//ff:what mobileDataFor — app 하나의 manifest mobile 블록과 OpenAPI·AsyncAPI 문서에서 모바일 생성 값을 만든다. 부를 계약이 하나도 없으면 오류
package generate

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// mobileDataFor reads the values of the app name, whose block declares
// mobile, all but Custom. An app needs an HTTP operation or a WebSocket
// message to be a client of.
func mobileDataFor(fs *yongol.Fullstack, eff *manifest.Effective, name string) (mobileData, error) {
	m := fs.Manifest.Manifest
	mobile := m.Apps[name].Mobile
	d := mobileData{Name: name, ApplicationID: mobile.ApplicationID, Origin: strings.TrimSuffix(mobile.Origin, "/"), Version: m.Metadata.Version}
	app := fs.Apps[name]
	if app == nil {
		return d, fmt.Errorf("%s.mobile: there is no app folder %s in %s", name, name, fs.SpecsDir)
	}
	prefix := strings.TrimSuffix(eff.App(name).RoutePrefix, "/")
	var err error
	if app.OpenAPI != nil && app.OpenAPI.T != nil {
		if d.HTTP, err = mobileHTTPFor(app.OpenAPI, prefix, eff.AuthMode); err != nil {
			return d, err
		}
	}
	if app.AsyncAPI != nil {
		if d.WS, err = mobileWSFor(app.AsyncAPI, prefix); err != nil {
			return d, err
		}
	}
	if len(d.HTTP)+len(d.WS) == 0 {
		return d, fmt.Errorf("%s.mobile: the app has no OpenAPI operation and no AsyncAPI operation of wss to generate from", name)
	}
	return d, nil
}
