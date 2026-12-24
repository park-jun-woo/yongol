//ff:func feature=asyncapi type=util control=sequence
//ff:what closer — 갈래 a가 b보다 값에 가까운가(종류 일치, 깊이, 잎 수 순)
package asyncapi

import "github.com/santhosh-tekuri/jsonschema/v6"

func closer(e *jsonschema.ValidationError, a, b []*jsonschema.ValidationError) bool {
	if ma, mb := mismatched(e, a), mismatched(e, b); ma != mb {
		return mb
	}
	if da, db := depth(a), depth(b); da != db {
		return da > db
	}
	return len(a) < len(b)
}
