//ff:func feature=asyncapi type=rule control=sequence
//ff:what reader.checkSpec — 공식 JSON Schema와, 스키마가 놓치는 components 이름 꼴을 본다(AAV-001)
package asyncapi

import (
	"errors"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func (r *reader) checkSpec() {
	var failure *jsonschema.ValidationError
	if err := officialSchema().Validate(toJSON(r.root)); errors.As(err, &failure) {
		r.reportFailures(leaves(failure))
	}
	r.checkComponentNames()
}
