//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mh13BrandName — images 폴더에 브랜드 이미지 세트의 이름이 아닌 항목(오타, 하위 폴더)이 있다
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mh13BrandName finds entries of the metadata.images folder whose name is
// not one of BrandImages (a misspelt name, another size, a sub-folder):
// the generator would ignore them and derive that image instead.
func mh13BrandName(in *input) []Finding {
	b := readBrand(in)
	if b == nil {
		return nil
	}
	names := brandImageNames()
	var out []Finding
	for _, name := range b.Entries {
		if !manifestCase(policy.CheckingMFV063, map[string]any{"filename": name, "brandNames": names}) {
			continue
		}
		out = append(out, Finding{Path: "metadata.images", Message: "metadata.images " + quote(in.m.Metadata.Images) + " holds " + quote(name) + ", which is not a brand image name; the names are " + strings.Join(names, ", ")})
	}
	return out
}
