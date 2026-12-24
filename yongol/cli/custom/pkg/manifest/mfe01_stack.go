//ff:func feature=manifest type=rule control=sequence
//ff:what mfe01Stack — frontend lang/framework/bundler가 typescript/react/vite가 아니다
package manifest

// mfe01Stack finds a frontend stack the generator does not support. Empty
// values are fine; the frontend-off exemption is the graph's.
func mfe01Stack(in *input) []Finding {
	f := in.m.Frontend
	if f == nil {
		return nil
	}
	var out []Finding
	out = append(out, mfeStack("lang", f.Lang, "typescript")...)
	out = append(out, mfeStack("framework", f.Framework, "react")...)
	out = append(out, mfeStack("bundler", f.Bundler, "vite")...)
	return out
}
