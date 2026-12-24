//ff:func feature=generate type=util control=iteration dimension=2
//ff:what subscribesFor — app 하나의 features topics에서 구독 목록을 원문 순서로 만든다(메서드 이름에 app 접두사, 카탈로그가 없으면 없음)
package generate

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangcore/go/pkg/gen"
)

// subscribesFor lists the topic subscriptions of every feature of f, the
// features catalog of the app whose Go package name is app (appPkg), in
// source order: the handle as the Go name the app's flows are keyed by,
// and the Server method as the handle behind the app's name with its
// first letter upper-cased. A nil catalog has none.
func subscribesFor(f *features.Document, app string) []subscribeData {
	var out []subscribeData
	if f == nil {
		return out
	}
	prefix := app
	if app != "" {
		prefix = strings.ToUpper(app[:1]) + app[1:]
	}
	for _, ft := range f.Features {
		for _, t := range ft.Topics {
			h := gen.GoIdentExported(t.Handle)
			out = append(out, subscribeData{Topic: t.Topic, Handle: h, Method: prefix + h})
		}
	}
	return out
}
