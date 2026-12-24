//ff:func feature=huoa type=test-helper control=sequence
//ff:what testOps — app 하나(shop)의 testAPI operation: ListPosts, CreatePost, LatestPost, GetPost 순
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// testOps returns the operations of testAPI as the document of the app
// shop: ListPosts, CreatePost, LatestPost, GetPost.
func testOps(t *testing.T) []operation {
	t.Helper()
	return operations(map[string]*openapi.Document{"shop": parseAPI(t, testAPI)})
}
