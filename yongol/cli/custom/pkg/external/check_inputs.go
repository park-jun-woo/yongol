//ff:func feature=external type=util control=iteration dimension=1
//ff:what checkInputs — 입력 이름이 겹치지 않는지(base-url-env 포함)
package external

import "fmt"

// checkInputs reports an error when two inputs of one do share a name or
// one takes base-url-env, which every do has.
func checkInputs(params []param) error {
	seen := map[string]bool{baseURLInput: true}
	for _, p := range params {
		if seen[p.Input] {
			return fmt.Errorf("two inputs are named %q", p.Input)
		}
		seen[p.Input] = true
	}
	return nil
}
