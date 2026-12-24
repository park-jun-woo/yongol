//ff:type feature=manifest type=model
//ff:what reservedRoles — 선언하지 않아도 늘 있는 예약 역할(guest·signed·admin)과 그 뜻
package manifest

// reservedRoles are the roles every project has without declaring them,
// with what each means. Declaring one under roles only describes it.
var reservedRoles = map[string]string{
	"guest":  "a user who is not signed in",
	"signed": "every signed-in user, admin included",
	"admin":  "the top system administrator, who still passes only the checks that name admin",
}
