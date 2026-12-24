//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what flattenAll — 오류 목록의 항목마다 flattenErrors로 펴서 잇는다
package openapi

// flattenAll flattens each of errs in order and concatenates the results.
func flattenAll(errs []error) []error {
	var out []error
	for _, e := range errs {
		out = append(out, flattenErrors(e)...)
	}
	return out
}
