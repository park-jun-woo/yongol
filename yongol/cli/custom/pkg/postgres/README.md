# pkg/postgres

## 변경이력

- 2026-12-04: 초기 작성 (레거시 `pkg/parser/ddl` 대체)
- 2026-12-04: 진단 코드 접두사 `DDL-` → `PG-`
- 2026-12-04: sqlc 쿼리 파서 추가 (레거시 `pkg/parser/sqlc` 대체)
- 2026-12-04: 문법서 `GRAMMAR_DDL.md`·`GRAMMAR_MODELS.md`(`GrammarDDL`, `GrammarModels`) 추가. 진단 코드 목록은 `pkg/schema/codes.yaml`
- 2026-12-04: 진단 코드를 `PGP-`/`PGV-`/`MOP-`/`MOV-` 번호형으로. 쿼리 파일의 읽기·문법 오류와 데이터베이스 한정 이름은 `MOP-` (대응표는 `pkg/schema/README.md`)
- 2026-12-04: 진단을 공용 `pkg/diagnostic`(지금은 tangstd `go/pkg/diagnostic`)의 `Diagnostic`으로(진입점 시그니처 변경, Level은 코드 글자로 check, Phase는 P→parse·V→validate). 정렬은 `diagnostic.Compare` 뒤 메시지. pg_query 오류의 Context·발생 함수(파일:줄)는 `Basis`에. 쿼리 파일 문법 오류의 커서는 sqlc 표기를 덮어쓴 본문(읽힌 본문) 기준으로 바이트로 바꾼다(한글이 든 sqlc 호출 뒤 열이 틀리던 것 바로잡음)
- 2026-12-05: DB 배치를 `yongol/dbs/<DB 이름>/`로: DDL은 그 폴더 바로 아래 `*.sql`(`ParseDir(dbs/<DB>)`), 쿼리는 `dbs/<DB>/models/<featureId>/*.sql`(`ParseQueryDir(dbs/<DB>/models)`). 이 패키지의 진입점은 그대로이고 DB 폴더를 도는 일은 `pkg/yongol`(`ParseAll`)이 한다
- 2026-12-11: 레거시 규칙 이식. DDL: 열 NULL 여부(`PGV-009`, D-2·D-15), INSERT는 `@sentinel`(`PGV-007`, D-9)이고 `ON CONFLICT DO NOTHING`(`PGV-008`, D-10), `DEFAULT 0` 외래키의 0번 행(`PGV-010`, D-3), `@data_migration` 파일(`PGV-011`, MIG-003, `ParseDir`만), 민감한 이름(`PGL-001` lint, XDD-61). 쿼리: WHERE 없는 UPDATE·DELETE(`MOV-002`, Q-05·Q-06), 이름 PascalCase(`MOV-003`, Q-03), `:exec`의 반환(`MOV-004`, Q-09), `:many` LIMIT(`MOL-001` lint, S-63·Q-04, 면제 `-- +no-pagination`). Level은 코드 글자로(L → lint, 나머지 check), Phase는 V·L → validate
- 2026-12-12: 쿼리가 현재 시각을 글자로 캐스트해 열에 써 넣으면 `MOV-005`(gozhip `users.totp_verified_at`이 `NOW()::TEXT`로 TEXT 열에 들어가던 것)
- 2026-12-12: 위치 매개변수 `$N`을 쓰면 `MOV-006`(레거시 D-7: 생성기가 TANGDOWN do 인자 이름을 sqlc 매개변수 이름과 맞대는데 `$N`은 이름이 없다). `@name`·`sqlc.arg(name)`만
- 2026-12-04: Models 배치를 `models/<featureId>/*.sql`로 고정. `ParseQueryDir`는 models 폴더를 받아 feature 폴더 한 단계만 읽고, 바로 아래 `.sql`(MOP-010)·feature 폴더 안 폴더(MOP-011)·`.sql`·`.md`가 아닌 파일(MOP-012)을 진단한다. 쿼리에 출처 feature 폴더 이름(`schema.Query.Feature`)을 남긴다. 옛 `db/queries` 배치 설명을 걷어 냄

## 역할

PostgreSQL DDL(`*.sql`)을 DB 중립 모델 `pkg/schema`의 `[]schema.Table`로, sqlc 쿼리 파일(Models, `dbs/<DB>/models/<featureId>/*.sql`)을 `[]schema.Query`로 바꾸는 **변환기**다. DB 하나의 dialect 경계이므로 DDL과 쿼리를 둘 다 맡는다(별도 sqlc 패키지 없음).
SQL을 직접 읽지 않는다.

```
dbs/<DB>/*.sql ─ pg_query.Scan (토큰·주석 위치) ─┐
         └ pg_query.Parse (AST) ───────────┴→ 조각(fragment) → 병합 → []schema.Table
```

- 구조(테이블·열·타입·제약·인덱스·INSERT)는 `pg_query_go/v6` `Parse` AST에서만 얻는다.
- 원문 조각(DEFAULT 식, CHECK 식, 인덱스 키·WHERE, INSERT 문)과 주석 표시 위치는 `Scan` 토큰의 바이트 구간에서 얻는다. 구간의 시작은 언제나 AST 위치이고, 끝은 괄호 깊이 0의 `,` `)` `;` 또는 다음 AST 위치다.
- 정규식은 쓰지 않는다. 주석 본문의 `@tag key=value` 해석도 공백 나누기와 `=` 자르기뿐이다.
- pg_query 타입(cgo)은 패키지 밖으로 나가지 않는다.

## 진입점

| 함수 | 시그니처 | 설명 |
|---|---|---|
| `ParseDir` | `(dir string) ([]schema.Table, []diagnostic.Diagnostic)` | DB 하나의 디렉터리. 바로 아래 `*.sql`(숨김 파일 제외, 하위 디렉터리 제외)을 파일 이름 순으로 읽어 합친다 |
| `ParseFile` | `(path string, src []byte) ([]schema.Table, []diagnostic.Diagnostic)` | 파일 하나 (`path`는 위치 표기용) |
| `ParseQueryDir` | `(dir string) ([]schema.Query, []diagnostic.Diagnostic)` | Models 폴더 하나(`yongol/dbs/<DB>/models`). `dir/<featureId>/*.sql`만 feature 폴더 이름 순 → 파일 이름 순으로 읽고 배치 위반은 진단(아래 "배치") |
| `ParseQueryFile` | `(path string, src []byte) ([]schema.Query, []diagnostic.Diagnostic)` | 쿼리 파일 하나(배치는 보지 않고 `Feature`는 `""`) |
| `GrammarDDL` | `string` | DDL 문법서(`GRAMMAR_DDL.md` embed). `yongl ddl grammar`가 출력. 바른 예(`sql ok` 블록)는 `TestGrammarDDL`이 `ParseDir`로 진단 0을 확인 |
| `GrammarModels` | `string` | Models(sqlc 쿼리) 문법서(`GRAMMAR_MODELS.md` embed). `yongl models grammar`가 출력. 바른 예는 `TestGrammarModels`가 `ParseQueryDir`로 진단 0을 확인 |

결과는 결정적이다: 테이블은 `(Schema, Name)` 순, 테이블 안 목록은 원문 순(파일 이름 순 → 파일 안 순서), 진단은 파일·줄·열·코드(`diagnostic.Compare`)·메시지 순.

## 지원 문장

| 문장 | 처리 |
|---|---|
| `CREATE TABLE [IF NOT EXISTS] [schema.]t (...)` | 새 테이블. 열, 열 제약(NULL/NOT NULL/DEFAULT/IDENTITY/PRIMARY KEY/UNIQUE/REFERENCES/CHECK), 테이블 제약(PRIMARY KEY/UNIQUE/FOREIGN KEY/CHECK) |
| `ALTER TABLE t ADD [COLUMN] ...`, `ALTER TABLE t ADD [CONSTRAINT n] ...` | 대상 테이블에 덧붙인다(다른 파일의 CREATE TABLE이어도 된다) |
| `CREATE [UNIQUE] INDEX [n] ON t [USING m] (키, ...) [WHERE ...]` | `Table.Indexes`에 덧붙인다. 키는 열 이름 또는 식 원문 |
| `INSERT INTO t ...` | `Table.Inserts`에 원문 그대로. `-- @sentinel` 여부, `ON CONFLICT DO NOTHING` 여부 |

생략한 schema는 `public`(PostgreSQL 기본 search_path)으로 본다. 테이블 식별은 `(Schema, Name)`.

## DDL 진단 (I1: 못 읽은 입력을 조용히 버리지 않는다)

코드는 `pkg/schema/codes.yaml`(상수는 생성물 `codes_gen.go`)에 있다(모든 dialect 공용). 요약·옛 코드·설명·예시는 거기 있고 `yongl ddl codes`, `yongl models codes`, `yongl explain <CODE>`가 보여 준다. `codes.yaml`의 예시(bad/good)는 `TestParseFileCodeExamples`가 이 파서로 확인한다.

| 코드 | 언제 |
|---|---|
| `PGP-001` | 디렉터리·파일을 읽을 수 없음 |
| `PGP-002` | pg_query Scan/Parse 오류. 메시지는 pg_query 원문 그대로, Context와 발생 함수(파일:줄)는 `Basis`. 위치는 pg_query 커서(문자 단위)를 바이트 열로 바꾼 것. 그 파일은 통째로 건너뛴다 |
| `PGP-003` | 위 네 문장 밖의 문장(CREATE TYPE/EXTENSION/FUNCTION/VIEW, COMMENT ON, DROP, SET, ALTER VIEW …) |
| `PGP-004` | 지원 문장 안의 미지원 절: `INHERITS`, `PARTITION BY/OF`, `OF type`, `WITH (...)`, `ON COMMIT`, `TABLESPACE`, `USING`(테이블 접근 방법), `TEMPORARY/UNLOGGED`, `LIKE`, `COLLATE`, `COMPRESSION`, `STORAGE`, `SETOF`, `%TYPE`, 정수가 아닌 타입 수정자, identity 시퀀스 옵션, `DEFERRABLE`, `INITIALLY DEFERRED`, `NOT VALID`, `NO INHERIT`, `NULLS NOT DISTINCT`, `INCLUDE`, `USING INDEX [TABLESPACE]`, `ON DELETE SET NULL (열)`, `MATCH FULL`, 제약 `EXCLUDE`/`GENERATED ... STORED`/`DEFERRABLE` 노드, `ALTER TABLE`의 `ADD` 밖 하위 명령, 데이터베이스 한정 이름 |
| `PGV-001` | ALTER/INDEX/INSERT 대상 테이블을 어느 파일도 만들지 않음 |
| `PGV-002` | PRIMARY KEY·FOREIGN KEY·인덱스 키·enum CHECK가 없는 열을 가리킴 |
| `PGV-003` / `PGV-004` / `PGV-005` | 같은 테이블 두 번, 같은 열 두 번, PRIMARY KEY 두 번 |
| `PGP-005` | `@`로 시작하는 주석의 태그가 아래 어휘에 없음 |
| `PGP-006` | `key=value`가 아닌 낱말, 받지 않는 인자, 빠진 필수 인자, `@rename to=`가 붙은 이름과 다름 |
| `PGP-007` | 태그가 그 대상에 붙을 수 없음(예: 열에 `@sentinel`, 테이블 제약에 `@sensitive`) |
| `PGP-008` | 붙을 대상이 없음(예: `)` 바로 위, 파일 끝) |
| `PGV-007` | `-- @sentinel`이 없는 INSERT(DDL의 INSERT는 기준 행뿐) |
| `PGV-008` | `ON CONFLICT DO NOTHING`이 없는 `@sentinel` INSERT |
| `PGV-009` | `NOT NULL`(기본키·identity·serial 포함)도 `-- @nullable`도 아닌 열(외래키 열은 메시지에 참조 테이블) |
| `PGV-010` | `DEFAULT 0`인 한 열 외래키의 참조 테이블에 그 열 값 0을 넣는 INSERT가 없음(참조 열은 REFERENCES의 열, 없으면 한 열 기본키; 열 목록 없는 INSERT는 테이블 열 순서; 정수 0·문자열 '0'·캐스트를 0으로 본다; 함께 읽은 테이블 밖의 참조는 보지 않음) |
| `PGV-011` | `@data_migration file=`이 보통 파일이 아님(상대 경로는 DB 폴더 기준). `ParseDir`만 본다(`ParseFile`·`ParseSources`는 폴더를 모른다) |
| `PGL-001` | 이름의 `_` 낱말에 민감한 낱말(password, token, ssn …, 복수 s 허용)이 있는데 `@sensitive`·`@nosensitive`가 없는 열. lint |

## 타입 정규화: Postgres 원문 → 정규 이름(`Column.RawType`) → 중립 분류(`Column.Type`)

정규 이름은 PostgreSQL 카탈로그 이름(`pg_type.typname`)이다. 문법이 키워드 철자(BIGINT, DOUBLE PRECISION, TIMESTAMP WITH TIME ZONE …)를 이미 카탈로그 이름으로 바꾸므로, 변환기는 `pg_catalog.` 접두어를 떼고 serial 별칭만 바꾼다. `RawType` = 정규 이름 + `(수정자,…)` + 배열 차원마다 `[]`.

| Postgres 원문 | 정규 이름 | Kind | 그 밖 필드 |
|---|---|---|---|
| `SMALLINT`, `INT2` | `int2` | integer | Bits 16 |
| `INTEGER`, `INT`, `INT4` | `int4` | integer | Bits 32 |
| `BIGINT`, `INT8` | `int8` | integer | Bits 64 |
| `SMALLSERIAL`, `SERIAL2` | `serial2` | integer | Bits 16, NotNull |
| `SERIAL`, `SERIAL4` | `serial4` | integer | Bits 32, NotNull |
| `BIGSERIAL`, `SERIAL8` | `serial8` | integer | Bits 64, NotNull |
| `NUMERIC(p,s)`, `DECIMAL(p,s)` | `numeric` | decimal | Precision p, Scale s (생략 시 0) |
| `REAL`, `FLOAT4`, `FLOAT(1..24)` | `float4` | float | Bits 32 |
| `DOUBLE PRECISION`, `FLOAT8`, `FLOAT`, `FLOAT(25..53)` | `float8` | float | Bits 64 |
| `BOOLEAN`, `BOOL` | `bool` | boolean | |
| `TEXT` | `text` | string | Length 0 |
| `VARCHAR(n)`, `CHARACTER VARYING(n)` | `varchar` | string | Length n (생략 시 0) |
| `CHAR(n)`, `CHARACTER(n)`, `BPCHAR` | `bpchar` | string | Length n |
| `CITEXT` | `citext` | string | |
| `BYTEA` | `bytea` | bytes | |
| `BIT(n)` / `BIT VARYING(n)`, `VARBIT` | `bit` / `varbit` | bit | Length n |
| `DATE` | `date` | date | |
| `TIME`, `TIME WITHOUT TIME ZONE` | `time` | time | |
| `TIMETZ`, `TIME WITH TIME ZONE` | `timetz` | time | TimeZone |
| `TIMESTAMP`, `TIMESTAMP WITHOUT TIME ZONE` | `timestamp` | timestamp | |
| `TIMESTAMPTZ`, `TIMESTAMP WITH TIME ZONE` | `timestamptz` | timestamp | TimeZone |
| `INTERVAL` | `interval` | interval | |
| `JSON` / `JSONB` | `json` / `jsonb` | json | |
| `UUID` | `uuid` | uuid | |
| 그 밖(`inet`, 사용자 타입, `audit.mood` …) | 원문 이름(schema 한정 유지) | other | |
| `T[]`, `T[3]`, `T ARRAY` | `T` + `[]` | T의 분류 | ArrayDims 차원 수 |

시각 정밀도(`timestamp(3)`)와 interval 필드는 `RawType`에만 남는다(`timestamptz(3)`).

## 주석 표시 (`-- @tag key=value …`)

`@`로 시작하는 주석(`--`·`/* */` 모두)만 표시로 읽고, 나머지 주석은 설명으로 둔다. 한 주석에 여러 태그를 공백으로 이어 쓸 수 있다(`-- @sensitive @archived`).

붙는 곳:
- **줄 끝 주석**: 같은 줄 앞쪽 코드가 속한 가장 안쪽 요소(줄 끝 `,` `;`는 건너 본다). 여러 줄 열 정의의 중간 줄도 그 열이다.
- **자기 줄 주석**: 바로 다음 토큰에서 **시작하는** 가장 안쪽 요소(빈 줄·설명 주석은 사이에 있어도 된다).

| 태그 | 대상 | 인자 | 결과 필드 |
|---|---|---|---|
| `@nullable` | 열 | | `Column.Nullable` |
| `@sensitive` | 열 | | `Column.Sensitive` |
| `@nosensitive` | 열 | | `Column.NoSensitive` |
| `@archived` | 열·테이블 | | `Column.Archived`, `Table.Archived` |
| `@func-managed` | 테이블 | | `Table.FuncManaged` |
| `@rename` | 열·테이블 | `from=`(필수), `to=`(선택, 붙은 이름과 같아야) | `RenameFrom` |
| `@cast` | 열 | `using=`(필수) | `Column.CastUsing` |
| `@backfill` | 열 | `default=`(필수) | `Column.Backfill` |
| `@data_migration` | 테이블 | `file=`(필수) | `Table.DataMigration` |
| `@allow_destructive` | 테이블 | | `Table.AllowDestructive` |
| `@sentinel` | INSERT | | `Insert.Sentinel` |

어휘는 레거시 `pkg/parser/ddl`(`@archived`·`@func-managed`·`@sentinel`·열 `@archived/@sensitive/@nullable`), `pkg/validate/ddl`(`@nosensitive`), `pkg/generate/migration`(`@rename/@cast/@backfill/@data_migration/@allow_destructive`)에서 전수로 모았다. 인자 값에는 공백을 쓸 수 없다(레거시와 같음).

## sqlc 쿼리 (`ParseQueryDir`, `ParseQueryFile`)

### 배치

DB 하나는 명세 폴더의 `dbs/<DB 이름>/` 하나다. Models는 그 DB 폴더의 `models/` 아래, feature 하나에 폴더 하나다. 깊이는 고정이다. 아래 표의 `models/`는 DB 폴더의 `models/`다.

```
yongol/dbs/
└── main/
    ├── users.sql …            ← DDL: ParseDir(yongol/dbs/main)
    └── models/                ← ParseQueryDir(yongol/dbs/main/models)
        ├── post/posts.sql …   ← 모델 Post, Query.Feature = "post"
        └── user/users.sql …
```

| 항목 | 처리 |
|---|---|
| `models/<featureId>/*.sql` | 읽는다. 쿼리마다 `Feature`에 폴더 이름 |
| `models/*.sql` | MOP-010, 읽지 않음 |
| `models/<featureId>/<폴더>/` | MOP-011(폴더 자리에 하나), 그 아래는 읽지 않음 |
| `.sql`·`.md`가 아닌 파일(두 단계 모두, `.SQL` 포함) | MOP-012, 읽지 않음 |
| `.md`, 이름이 `.`으로 시작하는 파일·폴더 | 무시 |
| 읽지 못한 models 폴더·feature 폴더·파일 | MOP-001 |

- `.md`만 무시하고 그 밖의 파일을 진단하는 것은 features 폴더(FTP-012)와 같은 원칙이다. 숨김 항목 무시는 예전 동작(도구 산출물, `.gitkeep`)을 이었다.
- 쿼리 이름은 models 폴더 전체에서 유일하다(MOV-001, 경로 순으로 첫 쿼리를 남긴다). 여러 DB를 통틀어 유일한 것은 DB 폴더를 도는 `pkg/yongol`이 같은 코드로 본다. 같은 파일 이름(같은 모델)이 두 feature 폴더에 있어도 둘 다 읽고 따로 진단하지 않는다. 합칠지 금지할지는 아직 정하지 않았고, `Query.Feature`·`Pos.File`로 나중에 어느 쪽으로든 판정할 수 있다.
- 쿼리는 자기가 놓인 DB 폴더의 DB 것이다. 쿼리 이름에 DB 별칭은 없다(models 안 첫 단계 폴더는 feature id다). 이 패키지는 받은 models 폴더 하나를 한 묶음으로 읽는다.
- 이 패키지는 sqlc.yaml을 읽지 않는다. 쿼리 파싱은 테이블이 필요 없어(쿼리↔테이블 대조는 이 패키지 범위가 아니다) DDL과 진입점이 따로다. 결과는 `yongol.Database{Tables, Queries}`에 함께 담긴다.
- 교차 규칙 후보(구현하지 않음): feature 폴더 이름이 features 카탈로그의 feature id인가. 폴더 이름 꼴(snake_case, FTV-006과 같은 꼴)만 단독으로 보는 검사도 없다.

### 방식: pg_query Scan → sqlc 표기 덮어쓰기 → Parse

sqlc 공식 Go 코드는 쓰지 않는다. 쿼리 주석 해석(`internal/metadata`), sqlc 표기 전처리(`internal/sql/preprocess`), 컴파일러(`internal/compiler`)가 모두 `internal/` 아래라 다른 모듈에서 import할 수 없다(Go internal 규칙). 공개 패키지는 CLI 진입점 `pkg/cli.Run(args) int` 하나뿐이다. 대신 그 동작을 아래처럼 옮겼다(정규식 없음).

1. `pg_query.Scan`으로 토큰을 얻는다. 주석·문자열은 토큰 하나라 그 안의 `@x`나 `sqlc.arg`는 읽지 않는다.
2. 토큰에서 sqlc 표기를 찾는다: `$N`(PARAM 토큰), `@name`(`@`로 끝나는 연산자 토큰에 바로 붙은 낱말, sqlc처럼 `=@id`도), `sqlc.arg|narg|slice|embed(인자)`(대소문자 무관, 인자는 이름·`a.b`·`'문자열'`·`"따옴표 식별자"` 하나).
3. 같은 바이트 길이로 덮어쓴다: 매개변수 → `$1` + 공백, `sqlc.embed(t)` → `t.*` + 공백(줄바꿈은 둔다). 바이트 위치가 그대로라 AST 위치가 곧 원문 위치다. `@a + 1`처럼 `@`를 연산자로 읽으면 생기는 우선순위 문제(sqlc v1.30.0에서 `+id` 매개변수가 생기는 버그)도 없다.
4. `pg_query.Parse`로 문장을 얻고, 문장마다 sqlc처럼 name 주석을 찾는다: 앞 문장의 `;` 바로 뒤부터 문장 끝까지의 주석 가운데 `--`/`/*` 다음이 `name`으로 시작하고 `:`가 있는 것. 꼴 검사는 sqlc `metadata.ParseQueryNameAndType`과 같다(`-- name: ` 정확히, 홑 공백으로 4조각, 결과 종류 10개, 이름은 Go 식별자).

### 모델 (`schema.Query`)

파싱 결과만 담는다.

| 필드 | 내용 |
|---|---|
| `Name`, `Cmd`, `Pos` | name 주석의 이름, 결과 종류(`one` `many` `exec` `execrows` `execresult` `execlastid` `copyfrom` `batchexec` `batchmany` `batchone`), 주석 위치 |
| `Feature` | 쿼리 파일이 놓인 feature 폴더 이름(`dbs/<DB>/models/<Feature>/x.sql`), 쓴 그대로. `ParseQueryFile`이면 `""` |
| `SQL` | 문장 원문(첫 토큰~마지막 토큰, `;` 제외, sqlc 표기·안쪽 주석 그대로) |
| `Comments` | name 주석 밖의 주석(앞 `;` 뒤~문장 끝), 표시(`--`, `/* */`) 포함. `-- +no-pagination` 같은 면제 표시는 여기서 읽는다(어휘 해석은 검증 몫) |
| `Params` | 매개변수 출현 전부(원문 순, 하위 질의·WITH 안 포함): `Style`(`positional`/`at`/`arg`/`narg`/`slice`), `Name`(쓴 그대로: 대소문자 유지, 따옴표 벗김), `Quoted`, `Number`(`$N`의 N), `Text`, `Pos` |
| `Tables` | 테이블 참조 전부(원문 순, FROM·JOIN·DML 대상·하위 질의·WITH 안). schema는 쓴 그대로(생략 시 `""`), WITH 이름도 들어간다 |
| `With` | WITH 멤버: 이름, 위치, `QueryStmt` |
| `Stmt` | 주 문장 `QueryStmt` |

`QueryStmt`: `Kind`(select/insert/update/delete), `Pos`, `Target`(DML 대상과 별칭), `From`(FROM·JOIN·`UPDATE … FROM`·`DELETE … USING`의 테이블, 하위 질의 제외), `SetOp`(union/intersect/except), `Values`, `Where`, `Limit`(LIMIT/FETCH), `Columns`(SELECT 목록 또는 RETURNING 목록). 집합 연산이면 From·Where·Values·Columns는 맨 왼쪽 SELECT(결과 열 이름을 정하는 쪽), Limit은 전체.

`ResultColumn`: `Expr`(식 원문, 별칭 제외; embed는 `sqlc.embed(t)`), `Alias`, `Star`(`*`, `t.*`, embed), `Embed`, `Table`(`t.*`·`t.col`의 한정자, embed 테이블), `Column`(식이 `col`/`t.col`일 때만), `Pos`. 테이블·열·별칭 이름은 PostgreSQL이 접은 꼴(따옴표 없으면 소문자)이다.

### 넣지 않은 파생값 (소비자가 계산)

| 레거시 `QuerySpec` 필드 | 새 모델에서 얻는 법 |
|---|---|
| `Model`(파일 이름 단수화+PascalCase), `Method`(모델 접두사 떼기) | `Pos.File`, `Name` |
| `RowType`(`<Name>Row`) | `Name`, `Cmd` |
| `Params`(sqlc Go 필드 이름, 정렬·중복 제거) | `Params[].Name`/`Quoted`. sqlc 판마다 접기가 다르다(v1.30.0은 따옴표 없는 이름을 소문자로, 최신 main은 `@x`를 그대로) |
| `SelectStar`, `SelectCols` | `Stmt.Columns[].Star`, `Alias`/`Column`. 함수 호출의 출력 이름(`count(*)` → `count`)은 PostgreSQL 이름 규칙이라 넣지 않았다 |
| `Body`, `Line` | `SQL`·`Comments`, `Pos.Line` |
| `$N` 번호 매기기, 매개변수의 캐스트·비교 열·LIMIT 위치, Go 타입 | `Params`, `SQL`. 테이블 열과의 대조는 이 패키지 밖 |

### 쿼리 진단

읽기·문법 오류는 DDL과 같은 경우에 나지만 코드는 쿼리 쪽 `MOP-001`, `MOP-002`다(그 파일은 통째로 건너뛴다).

| 코드 | 언제 |
|---|---|
| `MOP-003` | name 주석 없는 문장(sqlc는 조용히 건너뛴다). 바로 앞이 쿼리면 "한 name 아래 문장 여러 개"로 알린다 |
| `MOP-004` | sqlc가 거부하는 꼴(`--name:`, `-- name: X` 결과 종류 없음, 조각 수 틀림, Go 식별자 아닌 이름), sqlc가 못 보는 name 주석(줄 첫머리가 아님), 한 문장에 둘째 name 주석, 뒤에 문장이 없는 name 주석 |
| `MOP-005` | 모르는 결과 종류(`:bogus`) |
| `MOV-001` | 같은 이름 두 번(models 폴더 전체, 경로 순으로 첫 쿼리를 남긴다. DB 사이는 `pkg/yongol`) |
| `MOP-010` | `models/` 바로 아래의 `.sql` |
| `MOP-011` | feature 폴더 안의 폴더 |
| `MOP-012` | models 폴더·feature 폴더 안의, `.sql`도 `.md`도 아닌 파일 |
| `MOP-006` | SELECT/INSERT/UPDATE/DELETE 밖의 문장(쿼리 파일 안 DDL, SET, MERGE …)과 그런 WITH 멤버 |
| `MOP-007` | 모르는 `sqlc.<함수>`, 인자 수가 1이 아님, 이름·문자열·따옴표 식별자가 아닌 인자, SELECT/RETURNING 목록 밖의 `sqlc.embed` |
| `MOP-008` | 마지막 문장 뒤에 `;` 없음(sqlc가 거부) |
| `MOP-009` | 데이터베이스 한정 테이블 이름(`db.s.t`) |
| `MOV-002` | 주 문장이 WHERE 없는 UPDATE·DELETE |
| `MOV-003` | 이름이 PascalCase가 아님(A-Z로 시작하지 않거나 `_`가 있음) |
| `MOV-004` | `:exec`인데 주 문장이 SELECT이거나 RETURNING이 있음(`INSERT ... SELECT`는 된다) |
| `MOV-005` | 열에 써 넣는 값(INSERT VALUES·SELECT 목록·ON CONFLICT SET, UPDATE SET, WITH 멤버 포함)이 현재 시각(`NOW()`, `CURRENT_TIMESTAMP` 등)을 글자 타입으로 캐스트함. 캐스트 위치. 쿼리를 바꿀 때(`convertQuery`) 본다 |
| `MOV-006` | 위치 매개변수 `$N`(이름 없는 매개변수). 매개변수마다, 그 위치 |
| `MOL-001` | `:many`인 SELECT에 LIMIT(FETCH FIRST)도 `-- +no-pagination` 주석도 없음. RETURNING DML은 보지 않는다. lint |

MOV-002~004·MOV-006과 MOL-001은 `ParseQuerySources`(그래서 `ParseQueryFile`·`ParseQueryDir`도)가 중복을 거른 뒤 쿼리마다 본다.

name 주석 아닌 주석은 설명으로 보고 `Comments`에 담는다. 마지막 `;` 뒤의 설명 주석은 어느 쿼리에도 속하지 않는다(sqlc와 같다).
