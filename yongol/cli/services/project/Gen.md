## tangdown:주제

- 이 문서는 `project` 의 `Gen` 이다

## tangdown:참조

- `engine` 는 `consumer/pkg/cli` 에서 참조한다
- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `output path present` 는 {value: 맥락["query"]["out"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다

## tangdown:사안

- `manual requested` 의 경우에
  1. `output path present` 는 일반 규칙이다

## tangdown:업무

- `Gen` 를 한다면
  1. {args: 맥락["request"]["paths"]} 로 `engine`.`InspectGeneration` 해서 {project: 맥락["project"], checks: 맥락["checks"], lints: 맥락["lints"]} 에 쓴다
  2. `check failed` 면 {checks: 맥락["checks"], lints: 맥락["lints"]} 로 `engine`.`RefuseGeneration` 한다
  3. `lint failed` 면 {checks: 맥락["checks"], lints: 맥락["lints"]} 로 `engine`.`RefuseGeneration` 한다
  4. {project: 맥락["project"], args: 맥락["request"]["paths"]} 로 `engine`.`Generate` 한다
  5. `manual requested` 면 {args: 맥락["request"]["paths"], out: 맥락["query"]["out"]} 로 `engine`.`ExportManual` 한다
