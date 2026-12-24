//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what depth — 잎들이 가리키는 위치 가운데 가장 깊은 것의 깊이
package asyncapi

import "github.com/santhosh-tekuri/jsonschema/v6"

func depth(ls []*jsonschema.ValidationError) int {
	most := 0
	for _, l := range ls {
		most = max(most, len(l.InstanceLocation))
	}
	return most
}
