//ff:func feature=asyncapi type=rule control=iteration dimension=2
//ff:what CheckApps — app끼리 접속 경로(route_prefix + 채널 주소)가 겹치면 AAV-014(이름 순으로 뒤 app의 주소에)
package asyncapi

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckApps is the cross-app rule of the AsyncAPI documents of one project,
// keyed by app name: one backend serves every app, so two apps cannot open
// WebSocket connections on the same path. prefixes holds the manifest
// route_prefix of each app; an app without an entry has none. Nil and client
// documents are skipped.
func CheckApps(docs map[string]*Document, prefixes map[string]string) []diagnostic.Diagnostic {
	owner := map[string]string{}
	var diags []diagnostic.Diagnostic
	for _, app := range slices.Sorted(maps.Keys(docs)) {
		if docs[app] == nil || !docs[app].IsServer() {
			continue
		}
		for _, ch := range docs[app].Channels {
			route := strings.TrimSuffix(prefixes[app], "/") + ch.Address
			first, taken := owner[route]
			if !taken {
				owner[route] = app
				continue
			}
			diags = append(diags, diagnostic.Diagnostic{
				Pos: ch.AddressPos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeRoute,
				Message: fmt.Sprintf("WebSocket path %s of app %s is already used by app %s", route, app, first),
				Advice:  "Change the channel address or the app's route_prefix",
			})
		}
	}
	diagnostic.Sort(diags)
	return diags
}
