//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what nestedReads — do 문 인자의 리터럴 안에서 읽는 request·query 경로(최상위 인자는 refReads 몫)
package oatg

// nestedReads returns the request and query reads inside the object and
// array literal arguments of b; the top-level arguments are in refReads.
func nestedReads(b boundExec) []read {
	var out []read
	for _, a := range b.Exec.Args {
		out = append(out, itemReads(b, a.Items)...)
	}
	return out
}
