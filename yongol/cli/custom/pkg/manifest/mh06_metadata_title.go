//ff:func feature=manifest type=rule control=sequence
//ff:what mh06MetadataTitle — metadata.title이 공백뿐이거나 줄바꿈·제어 문자를 담았다
package manifest

import (
	"strings"
	"unicode"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mh06MetadataTitle finds a metadata.title that is written but blank, or
// that holds a line break or another control character. An empty title is
// fine: it falls back to metadata.name.
func mh06MetadataTitle(in *input) []Finding {
	t := in.m.Metadata.Title
	if t == "" || manifestCase(policy.CheckingMFV053, map[string]any{"trimmed": strings.TrimSpace(t), "controlIndex": strings.IndexFunc(t, unicode.IsControl)}) {
		return nil
	}
	return []Finding{{Path: "metadata.title", Message: "metadata.title " + quote(t) + " must be one non-blank line of text; omit it to show metadata.name"}}
}
