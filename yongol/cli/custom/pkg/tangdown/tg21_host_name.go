//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-019 — host 함수 이름이 Go 공개 식별자 꼴이 아니다
package tangdown

import "fmt"

// tg21HostName finds host function names that are not exported Go
// identifiers: the Registry registers Go functions by their exact name.
func tg21HostName(d *Document) []finding {
	var out []finding
	for _, r := range d.hostRefs() {
		if !isExportedIdent(r.Name) {
			out = append(out, finding{At: posSpan(r.Pos), Message: fmt.Sprintf("host function %q is not an exported Go identifier", r.Name), Advice: "Use the Go name, e.g. `IsZeroBalance`"})
		}
	}
	return out
}
