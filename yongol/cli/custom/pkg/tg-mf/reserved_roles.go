//ff:type feature=tgmf type=model
//ff:what reservedRoles — 선언 없이 쓰는 예약 역할(guest, signed, admin). manifest의 예약 역할과 같다
package tgmf

// reservedRoles are the roles every app knows without declaring them
// (manifest GRAMMAR.md roles): guest, signed and admin. manifest keeps the
// same list unexported (reservedRoles, roleKnown).
var reservedRoles = []string{"guest", "signed", "admin"}
