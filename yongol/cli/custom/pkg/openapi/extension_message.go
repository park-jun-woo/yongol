//ff:func feature=openapi type=util control=sequence
//ff:what extensionMessage — 모르는 확장/자리가 틀린 확장의 진단 문구
package openapi

import "fmt"

// extensionMessage words an OAV-002 diagnostic: belongs is the
// element type the key is allowed on, "" when yongol does not know it. T, the
// kin-openapi type of the whole document, is worded as the document root.
func extensionMessage(key, owner, belongs string) string {
	if belongs == "" {
		return fmt.Sprintf("unknown extension %q on %s", key, owner)
	}
	if belongs == "T" {
		belongs = "the document root"
	}
	return fmt.Sprintf("extension %q belongs on %s, not %s", key, belongs, owner)
}
