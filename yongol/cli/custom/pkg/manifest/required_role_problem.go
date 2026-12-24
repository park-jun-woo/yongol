//ff:func feature=manifest type=helper control=selection
//ff:what requiredRoleProblem — mfa.required_roles 항목 하나의 꼴이 잘못된 까닭(맞으면 ""): 옛 "*", guest, 역할 id 꼴이 아님
package manifest

import "regexp"

var reRoleID = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// requiredRoleProblem says why one mfa.required_roles entry has the wrong
// form, or "" when it has the shape of a role (whether it is declared is
// roleNames): "*" was the old "every user" and is now the reserved role
// signed, guest never signs in, and a role id is snake_case.
func requiredRoleProblem(r string) string {
	switch {
	case r == "*":
		return "mfa.required_roles entry \"*\" is no longer read; write signed for every signed-in user"
	case r == "guest":
		return "mfa.required_roles entry \"guest\" names users who are not signed in, so 2FA cannot apply to them"
	case !reRoleID.MatchString(r):
		return "mfa.required_roles entry " + quote(r) + " is not a role id (snake_case, a role of the root roles or signed/admin)"
	}
	return ""
}
