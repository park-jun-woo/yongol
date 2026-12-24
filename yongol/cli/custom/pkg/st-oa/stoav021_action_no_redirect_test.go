//ff:func feature=stoa type=test control=sequence
//ff:what STOAV-021 — redirect 없는 변경 action만, 그 op 이름 위치로. redirect가 있거나 ctx["session"]에 쓰는 action, GET·없는 op, fetch는 넘어간다
package stoa

import (
	"strings"
	"testing"
)

func TestStoav021ActionNoRedirect(t *testing.T) {
	in := fixtureInput(t, `<main data-route="/posts">
  <section data-action="CreatePost" data-in='{title: "t", body: "b"}'></section>
  <section data-action="UpdatePost" data-in='{id: 1, title: "t", body: "b"}' data-redirect="page"></section>
  <section data-action="DeletePost" data-in='{id: 1}' data-out='{token: ctx["session"]["token"]}'></section>
  <section data-action="ReplacePost" data-in='{id: 1}' data-out='ctx["session"]'></section>
  <section data-action="ListPosts" data-in='{status: "open"}'></section>
  <section data-action="NopeOp"></section>
  <section data-fetch="ListPosts" data-in='{status: "open"}' data-out='ctx["posts"]'></section>
  <section data-action="CreatePost" data-out='ctx["saved"]'></section>
  <section data-component="view" data-in='{result: ctx["saved"]}'></section>
  <section data-action="UpdatePost" data-invalidates="ListPosts"></section>
  <section data-action="CreatePost" data-out='ctx["unused"]'></section>
</main>
`)
	got := stoav021ActionNoRedirect(in)
	if len(got) != 2 || got[1].Pos.Line != 12 || got[0].Pos.Line != 2 || !strings.Contains(got[0].Message, `data-action "CreatePost" calls CreatePost (POST /posts) but names no data-redirect`) {
		t.Fatalf("%+v", got)
	}
}
