//ff:func feature=asyncapi type=util control=sequence
//ff:what missingRef — "$ref가 없다"만으로 떨어진 갈래인가
package asyncapi

import (
	"slices"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

func missingRef(ls []*jsonschema.ValidationError) bool {
	k, ok := ls[0].ErrorKind.(*kind.Required)
	return ok && len(ls) == 1 && slices.Equal(k.Missing, []string{"$ref"})
}
