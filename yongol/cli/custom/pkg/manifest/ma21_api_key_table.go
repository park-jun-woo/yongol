//ff:func feature=manifest type=rule control=sequence
//ff:what ma21APIKeyTable — auth.api_key.table이 비었다
package manifest

import "strings"

// ma21APIKeyTable finds an api_key block without table.
func ma21APIKeyTable(in *input) []Finding {
	k := in.m.APIKeys()
	if k == nil || strings.TrimSpace(k.Table) != "" {
		return nil
	}
	return []Finding{{Path: "backend.auth.api_key.table", Message: "auth.api_key.table is empty; it must name the table the key hashes are stored in"}}
}
