//ff:func feature=features type=util control=iteration dimension=1
//ff:what Document.pathRefs — op의 path마다 키 경로와 문. 복합이 아니면 목록이라도 첫 path 하나만(목록 자체는 FTV-031)
package features

import "fmt"

// pathRefs lists the paths of op, whose key path is at, with their doors.
// Only a mixed catalog reads a list: elsewhere the list itself is the
// mistake (FTV-031) and the op counts by its first path.
func (d *Document) pathRefs(at string, op Op) []pathRef {
	if d.Mode != ModeMixed || op.PathList == nil {
		return []pathRef{{Key: at + ".path", Path: op.Path, Door: d.Mode.doorOf(op.Path)}}
	}
	out := make([]pathRef, 0, len(op.PathList))
	for i, p := range op.PathList {
		out = append(out, pathRef{Key: fmt.Sprintf("%s.path[%d]", at, i), Path: p, Door: d.Mode.doorOf(p)})
	}
	return out
}
