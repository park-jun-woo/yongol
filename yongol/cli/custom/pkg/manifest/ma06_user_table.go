//ff:func feature=manifest type=rule control=sequence
//ff:what ma06UserTable — auth.user_table이 비었다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma06UserTable finds an auth without user_table.
func ma06UserTable(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil || !manifestCase(policy.CheckingMFV011, map[string]any{"table": a.UserTable}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.user_table", Message: "auth.user_table is empty; it must name the table the claims come from"}}
}
