//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what sessionWrites — action data-out 블록에서 ctx["session"] 쓰기를 모은다(맨 참조 꼴 포함)
package stmf

import "github.com/park-jun-woo/stml"

// sessionWrites returns the ctx["session"] writes of an action data-out
// block: each entry whose value is a ctx reference under session, and the
// bare form when it writes ctx["session"] itself. The field is the second
// path item ("" when there is none).
func sessionWrites(out *stml.Block) []sessionWrite {
	if out == nil {
		return nil
	}
	refs := []*stml.CtxRef{out.Whole}
	for _, e := range out.Entries {
		refs = append(refs, e.Value.Ref)
	}
	var ws []sessionWrite
	for _, r := range refs {
		if r == nil || len(r.Path) == 0 || r.Path[0] != stml.KeySession {
			continue
		}
		field := ""
		if len(r.Path) > 1 {
			field = r.Path[1]
		}
		ws = append(ws, sessionWrite{Field: field, Pos: r.Pos})
	}
	return ws
}
