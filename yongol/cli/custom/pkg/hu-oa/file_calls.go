//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what fileCalls — Hurl 파일 하나에서 {{host}}로 보내는 요청만 골라 operation에 맞춘다
package huoa

import "github.com/park-jun-woo/yongol/pkg/hurl"

// fileCalls returns the requests of f sent to {{host}}, in source order,
// each matched to ops. Requests to another address are left out.
func fileCalls(f hurl.File, ops []operation) []call {
	var out []call
	for _, e := range f.Entries {
		path, ok := hostPath(e.Request.URL)
		if !ok {
			continue
		}
		out = append(out, matchCall(call{File: f.Path, Entry: e, Path: path}, ops))
	}
	return out
}
