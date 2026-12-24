//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what routeMethods — 같은 app·경로의 operation 메서드들(정렬된 순서)
package huoa

// routeMethods returns the methods ops declare on the app and route of
// at, in ops order (sorted within a route).
func routeMethods(ops []operation, at *operation) []string {
	var out []string
	for _, o := range ops {
		if o.App == at.App && o.Route == at.Route {
			out = append(out, o.Method)
		}
	}
	return out
}
