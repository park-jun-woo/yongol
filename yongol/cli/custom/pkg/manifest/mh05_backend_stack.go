//ff:func feature=manifest type=rule control=sequence
//ff:what mh05BackendStack — 실효 lang+framework가 컨트롤러와 맞지 않는다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

func mh05BackendStack(in *input) []Finding {
	want := in.e.framework()
	if manifestCase(policy.CheckingMFV005, map[string]any{"language": in.e.Lang, "framework": in.e.Framework, "expected": want}) {
		return nil
	}
	path := "backend.framework"
	if in.e.Lang != "go" {
		path = "backend.lang"
	}
	if in.e.Mixed() {
		return []Finding{{Path: path, Message: "with several contracts in backend.controller the backend is Go and backend.framework is omitted; got " + quote(in.e.Lang+"+"+in.e.Framework)}}
	}
	return []Finding{{Path: path, Message: "backend stack " + quote(in.e.Lang+"+"+in.e.Framework) + " is not supported for " + in.e.Controller + ", use " + quote("go+"+want)}}
}
