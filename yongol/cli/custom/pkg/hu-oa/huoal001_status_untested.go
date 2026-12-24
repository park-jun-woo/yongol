//ff:func feature=huoa type=rule control=iteration dimension=2
//ff:what HUOAL-001 — operation이 선언한 상태(5xx·범위·default 제외)를 그 operation을 부르는 어느 Hurl 요청도 기대하지 않는다
package huoa

import "fmt"

// huoal001StatusUntested reports, at its key, each three-digit non-5xx
// status an operation declares that no request calling the operation
// expects. Ranges, default and operations no request calls (HUOAV-007)
// are skipped.
func huoal001StatusUntested(in *input) []finding {
	expected := expectedStatuses(in.Calls)
	var out []finding
	for i := range in.Operations {
		o := &in.Operations[i]

		for _, key := range statusKeys(o.Op) {
			if !statusUntested(key, expected[o]) {
				continue
			}
			out = append(out, finding{Pos: responsePos(o.Op, key), Message: fmt.Sprintf("status %s of %s is expected by no Hurl request", key, opLabel(*o)), Advice: "add a Hurl request that expects the status, or remove a status the operation never answers"})
		}
	}
	return out
}
