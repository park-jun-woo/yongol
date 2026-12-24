# Models 문법서 (sqlc 쿼리, PostgreSQL)

yongol의 Models SSOT를 처음부터 바르게 쓰기 위한 문법서다. Models는 모델이 하는 DB 접근, 곧 이름 붙은 sqlc 쿼리와 그 결과 개수를 정한다. 파서는 `pkg/postgres`(`ParseQueryDir`, `ParseQueryFile`)이고 결과는 `pkg/schema`의 `[]schema.Query`다. 진단 코드는 `MOP-`(파싱)·`MOV-`(검증)가 check(오류), `MOL-`이 lint(경고)다. 코드 목록과 설명은 `yongl models codes`, `yongl explain <CODE>`가 보여 준다.

검사: `yongl models check <models 폴더(dbs/<DB 이름>/models), 명세 폴더(manifest.yaml이 있는 곳: 모든 DB의 models/) 또는 .sql 파일>`.

## 1. 파일 위치

배치는 하나로 고정이다: **`<specs>/dbs/<DB 이름>/models/<featureId>/<모델>.sql`**. 쿼리는 자기가 놓인 DB 폴더(`dbs/<DB 이름>/`)의 DB에 붙는다. models 폴더 안의 단계는 features의 feature id 하나뿐이다. 아래 표의 `models/`는 DB 폴더의 `models/`다.

```
yongol/
├── manifest.yaml
└── dbs/
    └── main/                  ← DB "main"(DDL은 바로 아래 *.sql)
        └── models/
            ├── post/
            │   ├── posts.sql      ← Post 모델의 쿼리(feature post)
            │   └── comments.sql   ← Comment
            └── user/
                └── users.sql      ← User
```

| 놓인 자리 | 처리 |
|---|---|
| `models/<featureId>/*.sql` | 읽는다. 쿼리마다 폴더 이름(feature id)이 붙는다 |
| `models/*.sql` (feature 폴더 없이 바로 아래) | 읽지 않고 MOP-010 |
| `models/<featureId>/<폴더>/` (그 아래 `.sql` 전부 포함) | 읽지 않고 MOP-011 |
| `.sql`·`.md`가 아닌 파일(`.SQL`, `.txt`, `sqlc.yaml` …), 어느 단계든 | 읽지 않고 MOP-012 |
| `.md` 파일(메모, README), 이름이 `.`으로 시작하는 파일·폴더(`.gitkeep`) | 무시 |

- **파일 하나 = 모델 하나**다. 파일 이름이 모델 이름이 된다: `models/post/posts.sql` → `Post`, `models/order/order_items.sql` → `OrderItem`(복수 이름을 단수 PascalCase로).
- 폴더 이름은 그 쿼리를 쓰는 feature의 id(features 카탈로그의 `id`, snake_case)로 쓴다. 카탈로그에 실제로 있는지는 아직 검사하지 않는다(교차 검사 후보).
- 쿼리 이름은 feature 폴더도 DB도 가리지 않고 모든 DB의 models 폴더를 통틀어 한 번만 쓴다(MOV-001). 쿼리 이름이 그대로 TANGDOWN Model 이름(`yongol/model`.`<쿼리 이름>`)이고 DB 별칭이 붙지 않기 때문이다. 경로 순(DB 폴더 이름 → feature 폴더 이름 → 파일 이름)으로 처음 것만 남는다.
- 같은 파일 이름(같은 모델)을 두 feature 폴더에 두는 것(`models/post/posts.sql`, `models/chat/posts.sql`)은 아직 정하지 않았다. 지금은 둘 다 읽고 따로 진단하지 않는다.
- 쿼리가 읽는 테이블은 그 DB 폴더의 DDL에 있어야 한다. 다른 DB에만 있는 테이블은 `yongl check`가 아직 잡지 않고 `yongl gen`의 sqlc가 거부한다.
- 레거시 배치 `db/queries/*.sql`·`models/<featureId>/*.sql`(specs 바로 아래)은 이 배치가 아니다. 파일 문법은 같으므로 파일 하나씩은 `yongl models check <파일>`로 검사할 수 있다.
- 테이블 정의(DDL)는 여기 두지 않는다. DDL은 DB 폴더 바로 아래 `*.sql`이다(`yongl ddl grammar`).

## 2. 전체 구조

쿼리 파일은 **name 주석 + 문장 하나 + `;`**의 반복이다.

```sql ok dbs/main/models/user/users.sql
-- name: UserCreate :one
INSERT INTO users (email, nickname)
VALUES (@email, @nickname)
RETURNING *;

-- name: UserFindByID :one
SELECT * FROM users WHERE id = @id;

-- name: UserList :many
-- +no-pagination
SELECT id, email, nickname FROM users ORDER BY id;

-- name: UserCount :one
SELECT COUNT(*) FROM users;

-- name: UserUpdateNickname :one
UPDATE users SET nickname = @nickname WHERE id = @id
RETURNING *;

-- name: UserDelete :execrows
DELETE FROM users WHERE id = @id;
```

- name 주석은 문장 바로 위(앞 문장의 `;` 뒤부터 이 문장 끝 사이)에 둔다. 사이에 설명 주석이 있어도 된다.
- 이름 하나는 문장 하나만 덮는다. name 주석 없는 문장은 sqlc가 조용히 건너뛰므로 MOP-003이다.
- 모든 문장은, 마지막 문장도, `;`로 끝낸다(MOP-008).
- 쿼리 이름은 models 폴더 전체(모든 feature 폴더)에서 한 번만 쓴다(MOV-001). 이름은 PascalCase다: A-Z로 시작하고 `_`가 없다(어기면 MOV-003). 관례는 모델 이름을 앞에 붙인 꼴(`UserFindByID`; 메서드 이름은 모델 접두사를 뗀 `FindByID`).

## 3. name 주석

```
-- name: <Name> :<kind>
/* name: <Name> :<kind> */
```

- 줄 첫머리에서 시작하고, `--` 뒤 홑 공백, `name:`, 홑 공백, 이름, 홑 공백, 결과 종류. 공백이 둘이거나 `--name:`처럼 붙으면 MOP-004.
- `<Name>`은 Go 식별자(글자·`_`로 시작, 글자·숫자·`_`). `get-user`는 MOP-004.
- `-- Name:`처럼 대문자로 쓰면 name 주석이 아니라 설명 주석이 되어 그 문장은 이름이 없다(MOP-003).
- 문장 하나에 name 주석 둘, 뒤에 문장 없는 name 주석, 줄 중간의 name 주석은 MOP-004.

결과 종류(그 밖은 MOP-005):

| 종류 | 뜻 |
|---|---|
| `:one` | 행 하나 |
| `:many` | 행 여러 개 |
| `:exec` | 결과 없음(DB 오류만 돌려준다. 0행을 바꿔도 성공) |
| `:execrows` | 바뀐 행 수 |
| `:execresult` | 드라이버 결과 |
| `:execlastid` | 마지막 삽입 id |
| `:copyfrom` | 대량 삽입(COPY) |
| `:batchexec`, `:batchmany`, `:batchone` | 일괄 실행 |

name 주석 밖의 주석은 쿼리의 `Comments`로 남는다. `-- +no-pagination`, `-- +allow-sensitive` 같은 면제 표시는 이렇게 name 주석 아래에 둔다(해석은 검증 몫).

결과 종류와 문장이 맞아야 한다.

- `:many`인 SELECT는 `LIMIT`(또는 `FETCH FIRST`)을 둔다. 일부러 전부 돌려주는 목록(정해진 작은 집합, 부모 하나의 자식들)은 name 주석 아래에 `-- +no-pagination`을 단다. 둘 다 없으면 MOL-001(lint). `RETURNING`이 있는 INSERT·UPDATE·DELETE는 LIMIT을 둘 수 없으므로 보지 않는다.
- `:exec`는 행을 돌려주지 않는다. 주 문장이 SELECT이거나 `RETURNING`이 있으면 MOV-004다(`:one`·`:many`로 받는다). `INSERT ... SELECT`는 된다.
- 시각은 시각 열(`TIMESTAMPTZ`, 날짜만이면 `DATE`)에 시각 값 그대로 넣는다. 열에 써 넣는 값(INSERT의 VALUES·SELECT 목록·`ON CONFLICT DO UPDATE SET`, UPDATE의 SET, WITH 멤버 포함)이 현재 시각(`NOW()`, `CLOCK_TIMESTAMP()`, `STATEMENT_TIMESTAMP()`, `TRANSACTION_TIMESTAMP()`, `CURRENT_TIMESTAMP`, `CURRENT_DATE`, `CURRENT_TIME`, `LOCALTIMESTAMP`, `LOCALTIME`, 시각 타입 캐스트를 거친 것 포함)을 글자 타입(`text`, `varchar`, `char`)으로 캐스트하면 MOV-005다. 값이 없음은 `''`가 아니라 `NULL`로 쓴다(열에 `-- @nullable`). WHERE·SELECT 결과·RETURNING의 캐스트는 써 넣지 않으므로 보지 않는다.
- TANGDOWN Model do(`` `모델`.`<Name>` ``)는 `:exec` 쿼리를 불러도 된다(TGMOV-008 은퇴, 2026-12-11): `:exec`는 DB 오류만 돌려줘 0행을 바꾼 UPDATE·DELETE도 성공이다. 0행을 거절해야 하면 `:one`+`RETURNING`(바뀐 행, 없으면 nil) 또는 `:execrows`(바뀐 행 수)로 쓰고, 흐름 문서는 그 결과를 받아(TGMOV-007) do 뒤에서 비었으면 거절한다(TGMOV-009, `pkg/tangdown/GRAMMAR.md` §4).

## 4. 매개변수

| 표기 | 예 | 비고 |
|---|---|---|
| `@name` | `WHERE id = @id` | 가장 흔한 꼴. `=@id`처럼 붙여도 된다 |
| `sqlc.arg(name)` | `sqlc.arg(email)`, `sqlc.arg('limit')` | 예약어 이름은 문자열로 |
| `sqlc.narg(name)` | `sqlc.narg('nick')` | NULL 가능 매개변수 |
| `sqlc.slice(name)` | `id = ANY(sqlc.slice(ids))`, `IN (sqlc.slice(ids))` | 목록 |
| `$N` | `VALUES ($1, $2)` | 위치 매개변수. 쓰면 MOV-006(이름이 없어 TANGDOWN 호출 인자와 이름으로 맞출 수 없다). 값 자리는 `@name`, `LIMIT`·`OFFSET`은 `sqlc.arg(name)`으로 쓴다 |
| `sqlc.embed(t)` | `SELECT sqlc.embed(u), sqlc.embed(p) FROM ...` | SELECT·RETURNING 목록 항목으로만 |

- `sqlc.<함수>`는 위 넷뿐이고(대소문자 무관) 인자는 정확히 하나: 이름, `a.b`, `'문자열'`, `"따옴표 식별자"`. 어기면 MOP-007.
- 캐스트를 붙여도 된다: `@id::bigint`, `sqlc.arg(org_id)::bigint`.
- 주석·문자열 안의 `@x`는 매개변수가 아니다.
- TANGDOWN Model do가 넘기는 인자 값은 매개변수 형에 맞아야 한다(tg-mo TGMOV-010). 매개변수 형은 sqlc가 DDL에서 끌어낸 것이다: 비교·대입하는 열(`id = @id`, `SET title = @title`), INSERT 열, 캐스트(`@id::bigint`), `LIMIT`·`OFFSET`(정수), `sqlc.slice`(목록). 정수 열에 OpenAPI 문자열 필드를 넘기거나, `맥락["request"]` 같은 예약 뿌리를 통째로 넘기면(jsonb 열 포함) 오류다. 함수 인자(`lower(@email)`)·`ANY`·`BETWEEN`·`NULLIF`처럼 열에 바로 닿지 않는 자리, `WITH`·FROM 하위 쿼리가 있는 쿼리의 한정자 없는 열은 형을 끌어내지 않아 보지 않는다.

```sql ok dbs/main/models/post/posts.sql
-- name: PostFindWithAuthor :one
SELECT sqlc.embed(p), sqlc.embed(u)
FROM posts p
JOIN users u ON u.id = p.user_id
WHERE p.id = @id;

-- name: PostListByAuthors :many
SELECT * FROM posts
WHERE user_id = ANY(sqlc.slice(user_ids)::bigint[])
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
ORDER BY id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: PostUpsert :one
INSERT INTO posts (id, user_id, title) VALUES (@id, @user_id, @title)
ON CONFLICT (id) DO UPDATE SET title = EXCLUDED.title
RETURNING *;

-- name: PostCreateMany :copyfrom
INSERT INTO posts (user_id, title) VALUES (@user_id, @title);

/* name: PostStats :one */
WITH published AS (
    SELECT * FROM posts WHERE status = 'published'
)
SELECT COUNT(*) AS total FROM published;

-- name: PostDeleteByOrg :execrows
DELETE FROM posts p USING users u
WHERE p.user_id = u.id AND u.org_id = @org_id;
```

## 5. 허용 문장

- `SELECT`(집합 연산 `UNION`/`INTERSECT`/`EXCEPT` 포함), `INSERT`(`ON CONFLICT`, `RETURNING`), `UPDATE`(`FROM`, `RETURNING`), `DELETE`(`USING`, `RETURNING`), 그리고 이들의 `WITH` 머리.
- WITH 멤버도 이 넷만 된다. 그 밖의 문장(`CREATE TABLE`, `SET`, `MERGE`, `CALL` …)과 그런 WITH 멤버는 MOP-006.
- 테이블 이름은 `t` 또는 `schema.t`. 데이터베이스까지 한정(`db.public.t`)하면 MOP-009.
- PostgreSQL 문법 오류는 MOP-002이고 그 파일은 통째로 건너뛴다.
- 주 문장이 UPDATE·DELETE면 `WHERE`가 있어야 한다. 없으면 테이블 전체를 바꾸거나 지우므로 MOV-002다.
- 쿼리의 테이블·열이 DDL에 있는지는 여기서 대조하지 않는다(교차 검사 몫). 그래도 DDL과 맞게 쓴다.

## 6. 자주 틀리는 것

| 틀린 꼴 | 바른 꼴 |
|---|---|
| `--name: UserGet :one`, `-- name:  UserGet :one` (MOP-004) | `-- name: UserGet :one` |
| `-- name: UserGet` (MOP-004) | `-- name: UserGet :one` |
| `-- name: UserGet :first` (MOP-005) | `:one` |
| `-- name: user-get :one` (MOP-004) | `-- name: UserGet :one` |
| name 하나 아래 문장 둘 (MOP-003) | 문장마다 name 주석 |
| 마지막 문장 `;` 빠뜨림 (MOP-008) | `;`로 끝낸다 |
| `SELECT 1; -- name: Next :one` (MOP-004) | name 주석은 줄 첫머리에 |
| `sqlc.param(id)`, `sqlc.arg(a, b)`, `sqlc.arg(1)` (MOP-007) | `sqlc.arg(id)` |
| `WHERE id IN (sqlc.embed(t))` (MOP-007) | `sqlc.embed`는 결과 목록에만, 목록 매개변수는 `sqlc.slice` |
| 쿼리 파일에 `CREATE TABLE` (MOP-006) | DDL은 DB 폴더 `dbs/<DB 이름>/` 바로 아래에 |
| 같은 이름을 다른 파일·다른 DB에 또 씀 (MOV-001) | 모든 DB의 models 폴더를 통틀어 이름 하나 |
| `DELETE FROM sessions;` (MOV-002) | `DELETE FROM sessions WHERE user_id = @user_id;` |
| `-- name: user_get :one`, `-- name: userGet :one` (MOV-003) | `-- name: UserGet :one` |
| `:exec`에 `INSERT ... RETURNING id` (MOV-004) | `:one` |
| `SET verified_at = NOW()::TEXT`, 끌 때 `= ''` (MOV-005) | 열을 `TIMESTAMPTZ -- @nullable`로, `= NOW()`, 끌 때 `= NULL` |
| `WHERE email = $1` (MOV-006) | `WHERE email = @email` |
| `id BIGINT` 열의 `WHERE id = @id`에 OpenAPI `type: string` 필드를 넘김 (TGMOV-010) | 필드를 `type: integer`로, 또는 `@id::text`로 캐스트 |
| `SET data = @data`(jsonb)에 `{data: 맥락["request"]}` (TGMOV-010) | 필드 하나(`맥락["request"]["data"]`) |
| `:many`에 `SELECT * FROM users;` (MOL-001) | `... LIMIT @lim` 또는 `-- +no-pagination` |
| `models/users.sql` (MOP-010) | `models/user/users.sql` |
| `models/post/admin/posts.sql` (MOP-011) | `models/post/posts.sql` |
| `models/post/posts.SQL`, `models/post/posts.txt` (MOP-012) | `models/post/posts.sql` |

틀린 예:

```sql
-- name: UserFindByID :one
SELECT * FROM users WHERE id = @id;
SELECT * FROM users WHERE email = @email
```
