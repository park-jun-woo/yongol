# pkg/schema

## 변경이력

- 2026-12-04: 초기 작성
- 2026-12-04: 진단 코드 접두사 `DDL-` → `PG-`, sqlc 쿼리 모델(`Query` 외) 추가
- 2026-12-04: 진단 코드를 `<SSOT 두 글자><P|V|L>-<세 자리>` 규격으로(DDL `PGP-`/`PGV-`, 쿼리 `MOP-`/`MOV-`). 쿼리 파일의 읽기·문법 오류와 데이터베이스 한정 이름을 DDL 코드에서 떼어 `MOP-`로
- 2026-12-04: 진단·위치를 공용 `pkg/diagnostic`(지금은 tangstd `go/pkg/diagnostic`)의 `Diagnostic`·`Pos`로 통일. 모델의 `Pos` 필드는 `diagnostic.Pos`, 파서는 `[]diagnostic.Diagnostic`(Level·Phase 채움)을 낸다. 옛 `schema.Diagnostic`·`schema.Pos`는 쓰지 않는다
- 2026-12-05: DB 배치 `yongol/dbs/<DB 이름>/`(DDL 바로 아래, 쿼리 `models/<featureId>/`). `PGV-006`(dbs/ 아래 DB가 둘 이상: `yongl gen`만 낸다, 생성은 아직 DB 하나) 추가. `PGP-001`(dbs/ 바로 아래 파일 포함)·`MOP-001`·`MOV-001`(모든 DB를 통틀어 유일) 문구를 새 배치에 맞춤
- 2026-12-11: 레거시 규칙 이식으로 코드 추가. 린트(L) 코드가 생겼다. DDL `PGV-007`~`PGV-011`·`PGL-001`, sqlc.yaml(`yongl gen`만) `PGV-012`·`PGL-002`·`PGL-003`, 쿼리 `MOV-002`~`MOV-004`·`MOL-001`. 옛 오류는 V, 옛 경고는 L로. 기존 예시 good에 `NOT NULL`·`ON CONFLICT DO NOTHING`을 더함(새 규칙에 진단 0)
- 2026-12-12: 쿼리 `MOV-005`(현재 시각을 글자로 캐스트해 열에 써 넣음) 추가. 쿼리 코드는 MOV-001~005·MOL-001, 모두 41개
- 2026-12-12: 쿼리 `MOV-006`(위치 매개변수 `$N`, 레거시 D-7) 추가. 쿼리 코드는 MOV-001~006·MOL-001
- 2026-12-04: `Query.Feature`(쿼리 파일이 놓인 feature 폴더 이름, `models/<featureId>/x.sql`) 추가. Models 배치 진단 `MOP-010`(models 바로 아래 `.sql`)·`MOP-011`(feature 폴더 안 폴더)·`MOP-012`(`.sql`·`.md` 아닌 파일) 추가. `MOP-001`·`MOP-009`·`MOV-001` 문구를 새 배치에 맞춤

## 역할

DDL과 sqlc 쿼리의 파싱 결과를 담는 **DB 중립 모델**. 검증 규칙과 생성기는 이 타입만 본다.
pg_query도, Postgres 전용 개념도 여기 두지 않는다. DB마다 파서가 따로 있고(`pkg/postgres`, 나중에 `pkg/mysql` …), 모두 같은 꼴을 낸다:

```go
func ParseDir(dir string) ([]schema.Table, []diagnostic.Diagnostic)
func ParseQueryDir(dir string) ([]schema.Query, []diagnostic.Diagnostic)
```

어느 DB의 결과인지는 이 슬라이스를 담는 `yongol.Database.Dialect`가 정한다(테이블마다 두지 않는다).

## 경계

| 여기(schema) | 각 dialect 파서 |
|---|---|
| 모델 타입, 중립 타입 분류(`TypeKind`), FK 동작·identity 이름, 진단 코드(진단 타입은 tangstd `go/pkg/diagnostic`) | 문법 해석, 원문 위치, 타입 이름 정규화(`RawType`)와 분류 매핑, 기본 schema 이름, 주석 표시 읽기·붙이기, 여러 문장 합치기 |

DB별 세부는 중립 필드로 나타낸다: identity → `Column.Identity`, partial index → `Index.Where`, 인덱스 방법 → `Index.Method`, `ON CONFLICT DO NOTHING` → `Insert.IgnoreConflicts`, schema → `Table.Schema`.
중립 필드로 나타내지 못하는 타입 세부(시각 정밀도, `jsonb`와 `json`의 차이, `serial` 여부 등)는 `Column.RawType`(dialect 정규 철자)에 남는다. 따로 확장 자리는 두지 않았다.

## 타입

| 타입 | 설명 |
|---|---|
| `Table` | `(Schema, Name)`으로 식별. 열(정의 순), PK, FK, 인덱스(UNIQUE 제약 포함), CHECK, 최상위 INSERT, 테이블 주석 표시 |
| `Column` | 이름, 중립 `Type`, `RawType`, `NotNull`(제약 노드·PK·identity·serial로만), `Identity`, `HasDefault`/`Default`(원문), 열 주석 표시 |
| `Type` / `TypeKind` | 중립 분류: integer(Bits), decimal(Precision, Scale), float(Bits), boolean, string(Length), bytes(Length), bit(Length), date, time(TimeZone), timestamp(TimeZone), interval, json, uuid, other. `ArrayDims` |
| `ForeignKey` | 이름, 열, 참조 schema·테이블·열(비면 참조 테이블 PK), `OnDelete`/`OnUpdate` |
| `Index`, `IndexPart` | 이름, Unique, Method, 키(열 이름 또는 식 원문), Where |
| `Check` | 이름, 식 원문, `col IN (리터럴…)` 꼴이면 Column·Values |
| `Insert` | 원문, `Sentinel`, `IgnoreConflicts` |
| `Dialect` | `DialectPostgres` |
| `Query` | sqlc 쿼리 하나: 이름, `QueryCmd`, 위치, 출처 feature 폴더 `Feature`, 원문 `SQL`, `Comments`, `Params`, `Tables`, `With`(`CTE`), 주 문장 `Stmt` |
| `QueryStmt` | SELECT/INSERT/UPDATE/DELETE 하나: `StatementKind`, 대상 `TableRef`, FROM 테이블, 집합 연산, VALUES·WHERE·LIMIT 여부, 결과 열 |
| `QueryParam`, `ParamStyle` | 매개변수 출현: 표기(`$N`, `@x`, `sqlc.arg/narg/slice`), 쓴 그대로의 이름, 따옴표 여부, 번호, 원문, 위치 |
| `TableRef`, `ResultColumn`, `CTE`, `Comment` | 쓴 그대로의 테이블 참조, SELECT·RETURNING 항목(식 원문·별칭·`*`·embed), WITH 멤버, 원문 주석 |

모델의 위치 필드(`Pos`)는 공용 `diagnostic.Pos`(파일, 1부터 세는 줄·바이트 열)다. 진단은 `diagnostic.Diagnostic`이고 코드는 아래 "진단 코드"다.

쿼리 모델은 파싱 결과만 담는다. 모델 이름·메서드 이름·Go 필드 이름·테이블 열과의 대조 같은 파생값은 소비자가 계산한다(`pkg/postgres/README.md`).

접근자: `(*Table).Column(name) *Column`.

| 함수 | 시그니처 | 설명 |
|---|---|---|
| `CodeInfos` | `() []diagnostic.CodeInfo` | `codes.yaml`의 PG·MO 코드 전부(코드 순: PGP, PGV, PGL, MOP, MOV, MOL). `yongl ddl codes`, `yongl models codes`, `yongl explain <CODE>`가 읽는다 |

## 진단 코드

형식은 `<SSOT 두 글자><P|V|L>-<세 자리>`다. DDL은 `PG`, sqlc 쿼리 파일(Models)은 `MO`. P는 파싱(읽기·문법 오류, 파서가 거부·무시한 입력, 모델이 지원하지 않는 구문), V는 검증(참조·중복 같은 의미 규칙), L은 린트(고칠 것을 권하는 규칙)다. Level은 L 코드가 lint, P·V 코드가 check(`diagnostic.CodeLevel`). Phase는 P 코드가 `parse`, V·L 코드가 `validate`. 각 코드가 언제 나는지는 `pkg/postgres/README.md`.

DB 하나는 `yongol/dbs/<DB 이름>/` 폴더 하나이고(DDL은 바로 아래 `*.sql`), Models 배치는 그 아래 `models/<featureId>/*.sql`로 고정이며 어긋난 배치는 `MOP-010`~`MOP-012`다. `Feature`는 폴더 이름을 쓴 그대로 담을 뿐이다. 교차 규칙 후보(구현하지 않음, 코드 없음): `Query.Feature`가 features 카탈로그의 feature id인가. 같은 파일 이름(모델)이 여러 feature 폴더에 나오는 것은 아직 정하지 않았다(`pkg/postgres/README.md` "배치"). 쿼리의 DB는 놓인 폴더가 정하고 쿼리 이름은 모든 DB를 통틀어 유일하다(MOV-001, DB 사이는 `pkg/yongol`이 낸다). `PGV-006`과 DB 폴더 `sqlc.yaml` 검사 `PGV-012`(sql_package pgx/v5)·`PGL-002`(schema에 `.`)·`PGL-003`(queries가 models/<featureId> 폴더를 덮음)은 `pkg/generate`의 `Check`가 `yongl gen`에서만 낸다.

코드 목록의 원천은 `codes.yaml`이다: 코드마다 상수 이름(`name`), 한 줄 요약, 옛 코드(`legacy`), 설명, 예시(bad/good), 고치는 법. 상수 파일 `codes_gen.go`는 `diagnostic.GenerateCodes`로 만들고 손으로 고치지 않는다. 시험이 생성물 최신 여부, 번호 연속, 상수 사용(`pkg/postgres`·`pkg/yongol`·`pkg/generate`까지, `diagnostic.CheckCodeUse`)을 확인하고, `pkg/postgres`의 `TestParseFileCodeExamples`가 예시 bad는 그 코드를, good은 진단 0을 내는지 확인한다.
