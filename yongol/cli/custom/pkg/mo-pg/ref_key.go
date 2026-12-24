//ff:func feature=mopg type=util control=sequence
//ff:what refKey — 쿼리 테이블 참조의 "schema.이름" 키(한정하지 않은 이름은 public)
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// refKey is the lookup key of r: an unqualified name is the table of the
// public schema (sqlc's default search path), a qualified one its own.
func refKey(r schema.TableRef) string {
	if r.Schema == "" {
		return "public." + r.Name
	}
	return r.Schema + "." + r.Name
}
