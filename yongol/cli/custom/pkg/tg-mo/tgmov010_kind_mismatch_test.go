//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what TGMOV-010 — OpenAPI 문자열·클레임·모델 결과 열·글자값이 열 꼴에 안 맞거나 예약 루트 통째(text·jsonb 모두)면 인자 값 위치에, 출처·매개변수 꼴을 모르거나 TGMOV-001·002·004 몫·$N·:copyfrom이면 판정 안 함
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTgmov010KindMismatch(t *testing.T) {
	steps := []struct {
		step, want, untraced string // want: message part with every source; untraced: without OpenAPI and claims
	}{
		{"{id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFindByID` 해서 {result: 맥락[\"post\"]} 에 쓴다", `is 맥락["request"]["id"] (string), but parameter id of query PostFindByID takes integer`, ""},
		{"{title: 맥락[\"request\"]} 로 `모델`.`PostFindByTitle` 한다", `passes the whole reserved root 맥락["request"] to parameter title of query PostFindByTitle`, "whole reserved root"},
		{"{meta: 맥락[\"query\"], id: 1} 로 `모델`.`PostSetMeta` 한다", `passes the whole reserved root 맥락["query"] to parameter meta of query PostSetMeta`, "whole reserved root"},
		{"{author_id: 맥락[\"current-claim\"][\"user-id\"]} 로 `모델`.`PostListByAuthor` 해서 {result: 맥락[\"posts\"]} 에 쓴다", `is 맥락["current-claim"]["user-id"] (string), but parameter author_id of query PostListByAuthor takes integer`, ""},
		{"{title: 맥락[\"post\"][\"id\"]} 로 `모델`.`PostFindByTitle` 한다", `is 맥락["post"]["id"] (integer), but parameter title of query PostFindByTitle takes text`, "(integer)"},
		{"{id: 맥락[\"post\"][\"author-id\"]} 로 `모델`.`UserNameByID` 해서 {result: 맥락[\"name\"]} 에 쓴다", "", ""},
		{"{id: 맥락[\"name\"]} 로 `모델`.`PostFindByID` 한다", `is 맥락["name"] (string), but parameter id of query PostFindByID takes integer`, "(string)"},
		{"{id: \"7\"} 로 `모델`.`PostFindByID` 한다", `is "7" (string), but parameter id`, "(string)"},
		{"{title: 123} 로 `모델`.`PostFindByTitle` 한다", `is 123 (integer), but parameter title of query PostFindByTitle takes text`, "(integer)"},
		{"{title: 맥락[\"client\"][\"ip\"]} 로 `모델`.`PostFindByTitle` 한다", "", ""},
		{"{title: null} 로 `모델`.`PostFindByTitle` 한다", "", ""},
		{"{title: 맥락[\"message\"][\"text\"]} 로 `모델`.`PostFindByTitle` 한다", "", ""},
		{"{id: 맥락[\"request\"][\"nope\"]} 로 `모델`.`PostFindByID` 한다", "", ""},
		{"{id: 맥락[\"unwritten\"]} 로 `모델`.`PostFindByID` 한다", "", ""},
		{"{meta: 맥락[\"request\"][\"id\"], id: 2.5} 로 `모델`.`PostSetMeta` 한다", "", ""},
		{"{title: \"x\", nope: 1} 로 `모델`.`PostFindTwo` 한다", "", ""},
		{"{id: \"7\", title: \"x\"} 로 `모델`.`PostFindByID` 한다", "", ""},
		{"{id: \"7\"} 로 `모델`.`PostByPositional` 한다", "", ""},
		{"{id: \"7\", title: 1} 로 `모델`.`PostCopy` 한다", "", ""},
		{"{id: \"7\"} 로 `모델`.`Nope` 한다", "", ""},
	}
	var src, traced, untraced []string
	for _, s := range steps {
		src = append(src, s.step)
		traced = append(traced, s.want)
		untraced = append(untraced, s.untraced)
	}
	set := &tangdown.Set{Docs: []*tangdown.Document{parseDoc(t, "services/post/GetPost.md", flowSource(src...))}}
	ddl, diags := postgres.ParseFile("dbs/main/posts.sql", []byte("CREATE TABLE posts (\n    id BIGINT PRIMARY KEY,\n    author_id BIGINT NOT NULL,\n    title TEXT NOT NULL,\n    meta JSONB NOT NULL\n);\nCREATE TABLE users (\n    id BIGINT PRIMARY KEY,\n    name TEXT NOT NULL\n);\n"))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	queries := map[string][]schema.Query{"main": parseQueries(t, "dbs/main/models/post/posts.sql", "-- name: PostFindByID :one\nSELECT * FROM posts WHERE id = @id;\n"+
		"-- name: PostFindByTitle :one\nSELECT * FROM posts WHERE title = @title;\n"+
		"-- name: PostSetMeta :exec\nUPDATE posts SET meta = @meta WHERE id = @id;\n"+
		"-- name: PostListByAuthor :many\nSELECT * FROM posts WHERE author_id = @author_id;\n"+
		"-- name: UserNameByID :one\nSELECT name FROM users WHERE id = @id;\n"+
		"-- name: PostFindTwo :one\nSELECT * FROM posts WHERE id = @id AND title = @title;\n"+
		"-- name: PostByPositional :one\nSELECT * FROM posts WHERE id = $1;\n"+
		"-- name: PostCopy :copyfrom\nINSERT INTO posts (id, title) VALUES (@id, @title);\n")}
	api, diags := openapi.Parse("api/openapi.yaml", []byte("openapi: 3.1.0\ninfo: {title: shop, version: \"1\"}\npaths:\n  /posts/{id}:\n    get:\n      operationId: GetPost\n      parameters:\n        - {name: id, in: path, required: true, schema: {type: string}}\n      responses:\n        \"200\": {description: ok}\n"))
	if !diagnostic.Generable(diags) {
		t.Fatalf("openapi: %v", diags)
	}
	apis := map[string]*openapi.Document{"api/openapi.yaml": api}
	claims := map[string]manifest.Claim{"UserID": {Key: "user_id", Type: "string"}}
	tables := map[string][]schema.Table{"main": ddl}
	checkStepFindings(t, "every source", tgmov010KindMismatch(newInput(set, queries, tables, apis, claims)), traced)
	checkStepFindings(t, "no OpenAPI or claims", tgmov010KindMismatch(newInput(set, queries, tables, nil, nil)), untraced)
}
