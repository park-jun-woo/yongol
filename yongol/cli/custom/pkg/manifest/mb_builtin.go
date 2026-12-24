//ff:func feature=manifest type=helper control=sequence
//ff:what mbBuiltin — session/cache/queue 블록 하나의 backend 값을 본다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mbBuiltin checks one session, cache or queue block.
func mbBuiltin(name string, b *BuiltinBackend) []Finding {
	if b == nil || !manifestCase(policy.CheckingMFV044, map[string]any{"choice": name + "=" + b.Backend, "backend": b.Backend}) {
		return nil
	}
	return []Finding{{Path: name + ".backend", Message: name + ".backend " + quote(b.Backend) + " is not \"postgres\" or \"memory\""}}
}
