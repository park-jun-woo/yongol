# Create a workflow

Legacy `service/workflow/CreateWorkflow.ssac`. Admins only (`워크플로`.`생성 권한`). That case is a direct do condition, so this document has no cases.

## tangdown:Subject
- this document is `CreateWorkflow` of `workflow`

## tangdown:See
- see `모델` from `yongol/model`
- see `error` from `tangstd/errors`
- see `워크플로` from `..`

## tangdown:Provides
- provides `CreateWorkflow`
  1. do `error`.`Response` with {code: 403, message: "Forbidden"} unless `워크플로`.`생성 권한`
  2. do `모델`.`WorkflowCreate` with {org-id: ctx["current-claim"]["org-id"], title: ctx["request"]["title"], trigger-event: ctx["request"]["trigger-event"]} into {result: ctx["workflows"]}
