//ff:func feature=features type=accessor control=iteration dimension=1
//ff:what Document.PathAt — op가 그 문으로 나가는 path. 그 문으로 나가지 않으면 ok=false
package features

// PathAt returns the path op has at door: the route for DoorHTTP, the
// command line for DoorCLI, "RECEIVE <address>" for DoorWS. ok is false when op does not go out by door,
// so a cross check against the contract of that door leaves op alone.
func (d *Document) PathAt(op Op, door Door) (path string, ok bool) {
	for _, r := range d.pathRefs("", op) {
		if r.Door == door {
			return r.Path, true
		}
	}
	return "", false
}
