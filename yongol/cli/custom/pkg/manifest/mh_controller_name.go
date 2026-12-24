//ff:func feature=manifest type=rule control=sequence
//ff:what mhControllerName — 문자열로 적은(또는 생략한) backend.controller가 아는 이름인지
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mhControllerName checks backend.controller written as one string. Only
// omission defaults: an empty or null value is judged as written.
func mhControllerName(in *input) []Finding {
	controller := in.m.Backend.Controller
	if controller == "" && !in.controllerWritten {
		controller = in.e.Controller
	}
	if manifestCase(policy.CheckingMFV075, map[string]any{"controller": controller, "kinds": contractKinds(), "previous": []string{}}) {
		return nil
	}
	return []Finding{{Path: "backend.controller", Message: "backend.controller must be one of " + strings.Join(contractKinds(), ", ")}}
}
