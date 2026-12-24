//ff:func feature=manifest type=helper control=sequence
//ff:what mfeStack — frontend 키 하나가 지원 값인지 본다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mfeStack checks one frontend key against its only supported value.
func mfeStack(key, got, want string) []Finding {
	if !manifestCase(policy.CheckingMFV052, map[string]any{"setting": key + "=" + got, "value": got}) {
		return nil
	}
	return []Finding{{Path: "frontend." + key, Message: "frontend." + key + " " + quote(got) + " is not " + quote(want)}}
}
