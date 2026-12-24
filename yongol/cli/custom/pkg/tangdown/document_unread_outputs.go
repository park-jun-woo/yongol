//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.unreadOutputs — do 출력 가운데 읽는 곳이 없는 키(맥락["response"]는 생성 처리기가 읽는다)
package tangdown

import "fmt"

// unreadOutputs reports every do output of d whose root key is not in
// read (the keys the documents that share d's context read, see
// Set.unreadOutputDiags) and is not response, which the generated
// handler reads.
func (d *Document) unreadOutputs(read map[string]bool) []finding {
	var out []finding
	for _, e := range d.execs() {
		for _, o := range e.Outputs {
			if o.Key == "response" || read[o.Key] {
				continue
			}
			out = append(out, finding{At: orLine(o.KeySpan, e.Line), Message: fmt.Sprintf("output %s of %s writes 맥락[%q], which nothing reads", o.Name, execOwner(e), o.Key), Advice: "Drop the output block (the do still runs) or read the key where the value is needed"})
		}
	}
	return out
}
