## tangdown:주제

- 이 문서는 `project` 의 `Audit` 이다

## tangdown:참조

- `engine` 는 `consumer/pkg/cli` 에서 참조한다

## tangdown:업무

- `Audit` 를 한다면
  1. {args: 맥락["request"]["paths"], command: "yongl audit"} 로 `engine`.`InspectGeneration` 해서 {project: 맥락["project"], checks: 맥락["checks"], lints: 맥락["lints"]} 에 쓴다
  2. `check failed` 면 {checks: 맥락["checks"], lints: 맥락["lints"], command: "yongl audit"} 로 `engine`.`RefuseGeneration` 한다
  3. `lint failed` 면 {checks: 맥락["checks"], lints: 맥락["lints"], command: "yongl audit"} 로 `engine`.`RefuseGeneration` 한다
  4. {project: 맥락["project"], args: 맥락["request"]["paths"], out: 맥락["query"]["out"]} 로 `engine`.`Audit` 한다
