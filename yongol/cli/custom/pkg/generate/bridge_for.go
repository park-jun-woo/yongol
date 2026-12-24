//ff:func feature=generate type=util control=iteration dimension=1
//ff:what bridgeFor — op의 다리 값: app의 api 패키지, 성공 응답은 가장 작은 2xx, 오류 응답은 JSON 본문이 있는 4xx·5xx
package generate

// bridgeFor builds the bridge of op of the app whose Go package name is
// app (its api package module/internal/api/<app>): the success response is
// the smallest 2xx (an operation with several cannot choose yet), the
// error responses are the 4xx/5xx with a JSON body. flow is nil without an
// operation document.
func bridgeFor(module, app string, op apiOp, flow *flowRef) bridgeData {
	b := bridgeData{Module: module, API: apiImport(module, app), Name: op.Name, Flow: flow}
	for i, r := range op.Responses {
		switch {
		case r.Status >= 200 && r.Status < 300 && b.Success == nil:
			b.Success = &op.Responses[i]
		case r.Status >= 400 && r.Body:
			b.Errors = append(b.Errors, r)
		}
	}
	return b
}
