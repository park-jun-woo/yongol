//ff:func feature=manifest type=rule control=sequence
//ff:what mx01Port — http.port가 0 미만이거나 65535 초과다
package manifest

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mx01Port finds an http.port outside 0..65535 (0 means the default 8080).
func mx01Port(in *input) []Finding {
	h := in.m.Backend.HTTP
	if h == nil || manifestCase(policy.CheckingMFV033, map[string]any{"port": h.Port}) {
		return nil
	}
	return []Finding{{Path: "backend.http.port", Message: "http.port " + strconv.Itoa(h.Port) + " must be between 1 and 65535 (0 selects the default 8080)"}}
}
