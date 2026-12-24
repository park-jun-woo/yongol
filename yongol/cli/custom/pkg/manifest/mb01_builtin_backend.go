//ff:func feature=manifest type=rule control=sequence
//ff:what mb01BuiltinBackend — session/cache/queue backend가 postgres/memory, file backend가 s3/local이 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mb01BuiltinBackend finds a built-in backend choice outside the supported
// set. An empty value is fine (default); the match is exact and lowercase (R-46).
func mb01BuiltinBackend(in *input) []Finding {
	var out []Finding
	out = append(out, mbBuiltin("session", in.m.Session)...)
	out = append(out, mbBuiltin("cache", in.m.Cache)...)
	out = append(out, mbBuiltin("queue", in.m.Queue)...)
	if f := in.m.File; f != nil && manifestCase(policy.CheckingMFV044, map[string]any{"choice": "file=" + f.Backend, "backend": f.Backend}) {
		out = append(out, Finding{Path: "file.backend", Message: "file.backend " + quote(f.Backend) + " is not \"s3\" or \"local\""})
	}
	return out
}
