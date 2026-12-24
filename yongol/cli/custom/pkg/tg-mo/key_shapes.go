//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what keyShapes — 문서의 do 출력마다 최상위 맥락 키에 쓰는 모델 결과 키를 모은다
package tgmo

// keyShapes returns, for every top-level context key a do output of d
// writes, the union of the result keys written there (keyShape).
func keyShapes(d document) map[string]*keyShape {
	out := map[string]*keyShape{}
	for _, c := range d.Calls {
		for _, o := range c.Exec.Outputs {
			if out[o.Key] == nil {
				out[o.Key] = &keyShape{Keys: map[string]bool{}}
			}
			sh := out[o.Key]
			keys, ok := outputKeys(c, o)
			sh.Opaque = sh.Opaque || !ok
			for k := range keys {
				sh.Keys[k] = true
			}
			if ok {
				sh.Queries = append(sh.Queries, c.Query.Name)
			}
		}
	}
	return out
}
