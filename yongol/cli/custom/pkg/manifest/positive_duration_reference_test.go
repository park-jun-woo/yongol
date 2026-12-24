//ff:func feature=manifest type=util control=sequence
//ff:what positiveDuration — 문자열이 0보다 큰 Go duration인지(time.ParseDuration)
package manifest

import "time"

// positiveDuration reports whether s parses with time.ParseDuration to a
// duration greater than zero.
func positiveDuration(s string) bool {
	d, err := time.ParseDuration(s)
	return err == nil && d > 0
}
