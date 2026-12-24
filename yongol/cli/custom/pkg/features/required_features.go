//ff:func feature=features type=util control=iteration dimension=1
//ff:what requiredFeatures — feature마다 id·name·desc가 비었는지 본다
package features

import "fmt"

// requiredFeatures reports every feature whose id, name or desc is empty.
func requiredFeatures(doc *Document) []finding {
	var out []finding
	for i, f := range doc.Features {
		out = append(out, requiredValues(fmt.Sprintf("features[%d]", i), "feature", [2]string{"id", f.ID}, [2]string{"name", f.Name}, [2]string{"desc", f.Desc})...)
	}
	return out
}
