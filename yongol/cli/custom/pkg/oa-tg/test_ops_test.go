//ff:func feature=oatg type=test-helper control=sequence
//ff:what testOps — testAPI의 operation(ListPosts, CreatePost, DeletePost, ReplacePost 순)
package oatg

import "testing"

// testOps returns the operations of testAPI: ListPosts, CreatePost,
// DeletePost, ReplacePost.
func testOps(t *testing.T) []operation {
	t.Helper()
	return appOperations("shop", parseAPI(t, testAPI))
}
