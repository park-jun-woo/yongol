//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what expectedStatuses — operation마다 그것을 부르는 요청이 기대하는 상태 집합(부르기만 하면 빈 집합이라도 있다)
package huoa

import "strconv"

// expectedStatuses returns, for each operation some request calls, the
// statuses those requests expect ("404"). An operation called only with
// HTTP * or without a response line has an empty, non-nil set.
func expectedStatuses(calls []call) map[*operation]map[string]bool {
	out := map[*operation]map[string]bool{}
	for _, c := range calls {
		if c.Op == nil {
			continue
		}
		if out[c.Op] == nil {
			out[c.Op] = map[string]bool{}
		}
		if r := c.Entry.Response; r != nil && !r.StatusAny {
			out[c.Op][strconv.Itoa(r.Status)] = true
		}
	}
	return out
}
