//ff:func feature=tangdown type=util control=sequence
//ff:what missingPackage — 참조한 host 패키지가 없다는 위반(YGV-034): 사용자 코드면 폴더, yongol/serve면 명령이 띄울 서버가 없는 프로젝트
package tangdown

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// missingPackage is the finding of a reference to a package that does not
// exist: a folder of specs/internal, yongol/serve in a project without
// servers for a command to start, yongol/async in an app without an
// AsyncAPI document of ws or wss, yongol/apikey in a project without API keys,
// yongol/oidc without backend.auth.oidc, or yongol/mfa in a project without
// two-factor login.
func missingPackage(see ast.See) finding {
	at := orLine(see.PackageSpan, see.Line)
	if see.Package == PathServe {
		return finding{At: at, Message: fmt.Sprintf("built-in package %s of %q does not exist in this project: it has no server that a command starts", see.Package, see.Alias), Advice: "Declare openapi or asyncapi beside opencli in backend.controller, or remove the reference"}
	}
	if see.Package == PathAsync {
		return finding{At: at, Message: fmt.Sprintf("built-in package %s of %q does not exist in this app: it has no api/asyncapi.yaml with a ws or wss server, or backend.controller does not declare asyncapi", see.Package, see.Alias), Advice: "Declare the send operation in the app's api/asyncapi.yaml and, when this app is the server, asyncapi in backend.controller of manifest.yaml; when it connects to the server of others, call Frames of yongol/async in a flow; or remove the reference"}
	}
	if see.Package == PathAPIKey {
		return finding{At: at, Message: fmt.Sprintf("built-in package %s of %q does not exist in this project: it has no backend.auth.api_key or no server", see.Package, see.Alias), Advice: "Declare backend.auth.api_key in manifest.yaml, or remove the reference"}
	}
	if see.Package == PathOIDC {
		return finding{At: at, Message: fmt.Sprintf("built-in package %s of %q does not exist in this project: manifest.yaml has no backend.auth.oidc", see.Package, see.Alias), Advice: "Declare backend.auth.oidc in manifest.yaml, or remove the reference"}
	}
	if see.Package == PathMFA {
		return finding{At: at, Message: fmt.Sprintf("built-in package %s of %q does not exist in this project: two-factor login is off", see.Package, see.Alias), Advice: "Declare backend.auth.mfa in manifest.yaml, or remove the reference"}
	}
	return finding{At: at, Message: fmt.Sprintf("user code package %s of %q does not exist under specs/internal", see.Package, see.Alias), Advice: "Add the package folder under specs/internal or fix the path"}
}
