//ff:func feature=generate type=util control=iteration dimension=1
//ff:what asyncRequired — required인 속성만
package generate

import "github.com/park-jun-woo/yongol/pkg/asyncapi"

func asyncRequired(props []asyncapi.Property) []asyncapi.Property {
	var out []asyncapi.Property
	for _, p := range props {
		if p.Required {
			out = append(out, p)
		}
	}
	return out
}
