//ff:func feature=generate type=util control=iteration dimension=1
//ff:what appTotals — 모든 app을 합친 값: OpenAPI 문서들, 구독(app 순서), 큐를 쓰는지
package generate

import "github.com/getkin/kin-openapi/openapi3"

// appTotals merges what the backend needs over every app of apps: their
// OpenAPI documents (auth's public operations), their topic subscriptions
// in app order, and whether any app's features publishes or subscribes
// (the queue runs).
func appTotals(apps []backendApp) ([]*openapi3.T, []subscribeData, bool) {
	var docs []*openapi3.T
	var subs []subscribeData
	queue := false
	for _, a := range apps {
		if a.hasAPI() {
			docs = append(docs, a.App.OpenAPI.T)
		}
		subs = append(subs, a.Subs...)
		queue = queue || usesQueue(a.App.Features)
	}
	return docs, subs, queue
}
