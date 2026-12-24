//ff:func feature=external type=generator control=iteration dimension=1
//ff:what usage — do의 Usage YAML: in(입력마다 이름: 타입, 끝에 base-url-env)과 출력이 있으면 out(result)
package external

import "strings"

// usage is the Usage of the do o, as tangstd writes it: a leading new
// line, in: with one "name: type" per input then base-url-env, and out:
// result when the do has an output.
func usage(o operation) string {
	var b strings.Builder
	b.WriteString("\nin:\n")
	for _, p := range o.Params {
		b.WriteString("  " + p.Input + ": " + p.Type + "\n")
	}
	b.WriteString("  " + baseURLInput + ": string\n")
	if o.Out != "" {
		b.WriteString("out:\n  result: " + o.Out + "\n")
	}
	return b.String()
}
