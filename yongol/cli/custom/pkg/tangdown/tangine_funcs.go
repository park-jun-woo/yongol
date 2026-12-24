//ff:type feature=tangdown type=model
//ff:what tangineFuncs — yongol에 링크한 tangstd 패키지 전부(생성 백엔드가 쓰는 그 tangstd)의 참조 경로(tangstd/<pkg>)별 Funcs 항목
package tangdown

import (
	astsource "github.com/tangine/tangast/go/pkg/source"
	"github.com/tangine/tangauth/go/pkg/auth"
	"github.com/tangine/tangauth/go/pkg/authz"
	"github.com/tangine/tangauth/go/pkg/crypto"
	"github.com/tangine/tangauth/go/pkg/mfa"
	"github.com/tangine/tangauth/go/pkg/redact"
	"github.com/tangine/tangbiz/go/pkg/approve"
	"github.com/tangine/tangbiz/go/pkg/feature"
	"github.com/tangine/tangbiz/go/pkg/moderate"
	"github.com/tangine/tangbiz/go/pkg/policy"
	"github.com/tangine/tangbiz/go/pkg/price"
	"github.com/tangine/tangbiz/go/pkg/state"
	corecheck "github.com/tangine/tangcore/go/pkg/check"
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tanginfra/go/pkg/config"
	"github.com/tangine/tanginfra/go/pkg/google"
	"github.com/tangine/tanginfra/go/pkg/mail"
	"github.com/tangine/tanginfra/go/pkg/queue"
	"github.com/tangine/tangmodel/go/pkg/cache"
	"github.com/tangine/tangmodel/go/pkg/file"
	"github.com/tangine/tangmodel/go/pkg/pgtypex"
	"github.com/tangine/tangmodel/go/pkg/session"
	"github.com/tangine/tangmodel/go/pkg/storage"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
	"github.com/tangine/tangstd/go/pkg/errors"
	"github.com/tangine/tangstd/go/pkg/expression"
	"github.com/tangine/tangstd/go/pkg/image"
	"github.com/tangine/tangstd/go/pkg/text"
	"github.com/tangine/tangweb/go/pkg/client"
	"github.com/tangine/tangweb/go/pkg/pagination"
	"github.com/tangine/tangweb/go/pkg/response"
)

// pathQueue is the logical See path of tangstd's queue package (the do
// Publish with in: topic, payload, delay, priority).
const pathQueue = "tangstd/queue"

// tangineFuncs includes the TANGDOWN engine host and every standard package
// (tangstd/<pkg>), with Funcs registries read once from the modules
// linked into yongol: the one the generated backend is built with (the
// generated go.mod replaces tangstd with the local checkout yongl was
// built from, replacesFor). YGV-034 checks every reference to a
// tangstd/<pkg> path against it like user code (tg39TangineFuncs); a
// tangstd/<pkg> path missing here is no tangstd package. User code
// internal/<path> is checked by CheckFuncs. When tangstd gains a package,
// add it here.
var tangineFuncs = map[string][]custom.Func{
	"tangdown/check":         registryFuncs(corecheck.Funcs),
	"tangstd/source":     registryFuncs(astsource.Funcs),
	"tangstd/diagnostic": registryFuncs(diagnostic.Funcs),
	"tangstd/approve":    registryFuncs(approve.Funcs),
	"tangstd/auth":       registryFuncs(auth.Funcs),
	"tangstd/authz":      registryFuncs(authz.Funcs),
	"tangstd/cache":      registryFuncs(cache.Funcs),
	"tangstd/client":     registryFuncs(client.Funcs),
	"tangstd/config":     registryFuncs(config.Funcs),
	"tangstd/crypto":     registryFuncs(crypto.Funcs),
	pathErrors:            registryFuncs(errors.Funcs),
	pathExpression:        registryFuncs(expression.Funcs),
	"tangstd/feature":    registryFuncs(feature.Funcs),
	"tangstd/file":       registryFuncs(file.Funcs),
	"tangstd/google":     registryFuncs(google.Funcs),
	"tangstd/image":      registryFuncs(image.Funcs),
	"tangstd/mail":       registryFuncs(mail.Funcs),
	"tangstd/mfa":        registryFuncs(mfa.Funcs),
	"tangstd/moderate":   registryFuncs(moderate.Funcs),
	"tangstd/pagination": registryFuncs(pagination.Funcs),
	"tangstd/pgtypex":    registryFuncs(pgtypex.Funcs),
	"tangstd/policy":     registryFuncs(policy.Funcs),
	"tangstd/price":      registryFuncs(price.Funcs),
	pathQueue:             registryFuncs(queue.Funcs),
	"tangstd/redact":     registryFuncs(redact.Funcs),
	pathResponse:          registryFuncs(response.Funcs),
	"tangstd/session":    registryFuncs(session.Funcs),
	pathState:             registryFuncs(state.Funcs),
	"tangstd/storage":    registryFuncs(storage.Funcs),
	"tangstd/text":       registryFuncs(text.Funcs),
}
